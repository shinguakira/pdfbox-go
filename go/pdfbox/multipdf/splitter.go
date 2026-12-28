package multipdf

import (
	"log/slog"
	"math"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/documentinterchange/logicalstructure"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/interactive/documentnavigation/destination"
	"github.com/shinguakira/pdfbox-go/go/pdfio"
)

// Splitter splits a PDF document into many.
//
// Port of org.apache.pdfbox.multipdf.Splitter.
//
// Java's protected createNewDocument() may be overridden by a subclass, and
// split() then calls the override. Go has no virtual dispatch, so the
// unexported field createNewDocument stands in for such an override: nil means
// CreateNewDocument. Only code in this package can set it, and the tests do.
//
// Java's get/setStreamCacheCreateFunction, and the function that
// createNewDocument hands to `new PDDocument(...)`, are not here: the port's
// PDDocument has no such parameter -- it is always memory-backed. The header of
// pdfmergerutility.go says the same of PDFMergerUtility.
type Splitter struct {
	sourceDocument             *pdmodel.PDDocument
	currentDestinationDocument *pdmodel.PDDocument

	splitLength          int
	startPage            int
	endPage              int
	destinationDocuments []*pdmodel.PDDocument
	// pageDictMap maps old page => new page for the current destination document
	pageDictMap map[*cos.Dictionary]*cos.Dictionary
	// pageDictMaps is the list of these maps for all destination documents
	pageDictMaps []map[*cos.Dictionary]*cos.Dictionary
	// pageToDocNumMap maps old page => index of destination document
	pageToDocNumMap map[*cos.Dictionary]int
	// annotDictMap maps old annotation => new annotation for the current destination document
	annotDictMap map[*cos.Dictionary]*cos.Dictionary
	// annotDictMaps is the list of these maps for all destination documents
	annotDictMaps []map[*cos.Dictionary]*cos.Dictionary
	// structDictMap maps a source structure element to its clone
	structDictMap map[*cos.Dictionary]*cos.Dictionary
	// destToFixLists is the list, per destination document, of the link
	// destinations whose page has still to be fixed
	destToFixLists [][]destination.PageDestination
	// srcParentTreeAsMap is the source document's /ParentTree as a map
	srcParentTreeAsMap map[int]common.COSObjectable
	// srcIDTreeAsMap is the source document's /IDTree as a map
	srcIDTreeAsMap map[string]*logicalstructure.PDStructureElement
	// idSet and roleSet are the /ID and /S values the cloned tree used
	idSet   map[string]bool
	roleSet map[*cos.Name]bool

	currentPageNumber int

	// createNewDocument is what createNewDocumentIfNecessary calls to make a
	// destination document; nil means (*Splitter).CreateNewDocument. Java calls
	// its protected createNewDocument(), which a subclass may override, and
	// SplitterTest.testSplitClosesCreatedDocumentsOnFailure does. Go has no
	// virtual dispatch, so a test in this package puts its own function here.
	createNewDocument func() (*pdmodel.PDDocument, error)
}

// NewSplitter returns a splitter that splits at every page, which is Java's
// field initialisers.
func NewSplitter() *Splitter {
	return &Splitter{
		splitLength: 1,
		startPage:   math.MinInt32,
		endPage:     math.MaxInt32,
	}
}

// Split splits the given document into many documents.
//
// This class is not thread-safe. Use one instance per thread, and do not access
// the source document from other threads while it is being split.
//
// Java throws IllegalArgumentException if the end page is smaller than the
// start page, which is unchecked, so the port panics. Java checks it here since
// PDFBOX-6283, and not in setEndPage as it did before, so that it does not
// depend on which of the two was set last.
//
// If splitting fails, the documents created so far are closed and none is
// returned. Java does that in a finally block, which also runs for an unchecked
// exception; the deferred function does the same for a panic. In that case you
// should take care to close the source as well.
func (s *Splitter) Split(document *pdmodel.PDDocument) ([]*pdmodel.PDDocument, error) {
	if s.endPage < s.startPage {
		panic("End page is smaller than startPage")
	}
	// reset the currentPageNumber for a case if the split method will be used several times
	s.currentPageNumber = 0
	s.currentDestinationDocument = nil
	s.destinationDocuments = nil
	s.sourceDocument = document
	s.pageDictMaps = nil
	s.pageToDocNumMap = map[*cos.Dictionary]int{}
	s.annotDictMaps = nil
	s.destToFixLists = nil
	success := false

	defer func() {
		created := s.destinationDocuments
		s.pageDictMaps = nil
		s.pageDictMap = nil
		s.pageToDocNumMap = nil
		s.structDictMap = nil
		s.annotDictMaps = nil
		s.annotDictMap = nil
		s.destToFixLists = nil
		s.srcParentTreeAsMap = nil
		s.srcIDTreeAsMap = nil
		s.currentDestinationDocument = nil
		s.destinationDocuments = nil
		if !success {
			// make sure to close even on uncaught exceptions
			for _, createdDocument := range created {
				pdfio.CloseQuietly(createdDocument)
			}
		}
	}()

	var err error
	if s.srcParentTreeAsMap, err = s.getSrcParentTreeAsMap(); err != nil {
		return nil, err
	}
	if s.srcIDTreeAsMap, err = s.getSrcIDTreeAsMap(); err != nil {
		return nil, err
	}
	// Java walks the page tree's iterator, not its /Count: the iterator hands out
	// a leaf only where its /Type is /Page, so a kid written without one is
	// skipped and a document whose /Count counts it splits into fewer parts, or
	// into none. Walking by index instead answered /Count many parts. See
	// splituntyped_test.go.
	for page := range s.sourceDocument.Pages().All {
		if s.currentPageNumber+1 >= s.startPage && s.currentPageNumber+1 <= s.endPage {
			if err := s.processPage(page); err != nil {
				return nil, err
			}
		} else if s.currentPageNumber >= s.endPage {
			break
		}
		s.currentPageNumber++
	}
	for i, destinationDocument := range s.destinationDocuments {
		s.idSet = map[string]bool{}
		s.roleSet = map[*cos.Name]bool{}
		s.pageDictMap = s.pageDictMaps[i]
		s.annotDictMap = s.annotDictMaps[i]
		if err := s.cloneStructureTree(destinationDocument); err != nil {
			return nil, err
		}
		s.fixDestinations(i)
	}
	if err := s.fixNameDestinations(); err != nil {
		return nil, err
	}
	if err := s.fixNameDestinations2(); err != nil {
		return nil, err
	}
	success = true
	return s.destinationDocuments, nil
}

// createNewDocumentIfNecessary is a helper method for creating new documents at
// the appropriate pages.
func (s *Splitter) createNewDocumentIfNecessary() error {
	if s.SplitAtPage(s.currentPageNumber) || s.currentDestinationDocument == nil {
		create := s.createNewDocument
		if create == nil {
			create = s.CreateNewDocument
		}
		document, err := create()
		if err != nil {
			return err
		}
		s.currentDestinationDocument = document
		s.destinationDocuments = append(s.destinationDocuments, s.currentDestinationDocument)
		s.pageDictMap = map[*cos.Dictionary]*cos.Dictionary{}
		s.pageDictMaps = append(s.pageDictMaps, s.pageDictMap)
		s.annotDictMap = map[*cos.Dictionary]*cos.Dictionary{}
		s.annotDictMaps = append(s.annotDictMaps, s.annotDictMap)
		s.destToFixLists = append(s.destToFixLists, nil)
	}
	return nil
}

// SplitAtPage checks if it is necessary to create a new document. By default a
// split occurs at every page.
//
// Java declares it protected so that a subclass can override it with more
// complex logic; Go has no subclassing, and the port exports it so that the
// same decision can be seen and, in a wrapper, replaced.
func (s *Splitter) SplitAtPage(pageNumber int) bool {
	return (pageNumber+1-max(1, s.startPage))%s.splitLength == 0
}

// CreateNewDocument creates a new document to write the split contents to.
func (s *Splitter) CreateNewDocument() (*pdmodel.PDDocument, error) {
	document := pdmodel.NewPDDocument()
	document.Document().SetVersion(s.SourceDocument().Version())
	sourceDocumentInformation := s.SourceDocument().DocumentInformation()
	if sourceDocumentInformation != nil {
		// PDFBOX-5317: Image Capture Plus files where /Root and /Info share the same dictionary
		// Only copy simple elements to avoid huge files
		sourceDocumentInformationDictionary := sourceDocumentInformation.Dictionary()
		destDocumentInformationDictionary := cos.NewDictionary()
		for _, key := range sourceDocumentInformationDictionary.KeySet() {
			value := sourceDocumentInformationDictionary.GetDictionaryObject(key)
			if _, isDictionary := asDictionary(value); isDictionary {
				slog.Warn("multipdf: Nested entry skipped in document information dictionary",
					"key", key.Name())
				if s.sourceDocument.DocumentCatalog().Dictionary() ==
					s.sourceDocument.DocumentInformation().Dictionary() {
					slog.Warn("multipdf: /Root and /Info share the same dictionary")
				}
				continue
			}
			if key == cos.Type {
				continue // there is no /Type in the document information dictionary
			}
			destDocumentInformationDictionary.SetItem(key, value)
		}
		document.SetDocumentInformation(
			pdmodel.NewPDDocumentInformation(destDocumentInformationDictionary))
	}
	destCatalog := document.DocumentCatalog()
	sourceCatalog := s.SourceDocument().DocumentCatalog()
	destCatalog.SetViewerPreferences(sourceCatalog.ViewerPreferences())
	destCatalog.SetLanguage(sourceCatalog.Language())
	destCatalog.SetMarkInfo(sourceCatalog.MarkInfo())
	destCatalog.SetMetadata(sourceCatalog.Metadata())
	// reset reused object keys to avoid gaps in the xref table
	destCatalog.Dictionary().ResetImportedObjectKeys()
	return document, nil
}

// processPage starts processing a new page.
func (s *Splitter) processPage(page *pdmodel.PDPage) error {
	if err := s.createNewDocumentIfNecessary(); err != nil {
		return err
	}

	imported, err := s.DestinationDocument().ImportPage(page)
	if err != nil {
		return err
	}
	if page.Resources() != nil && !page.Dictionary().ContainsKey(cos.Resources) {
		imported.SetResources(page.Resources())
		slog.Info("multipdf: Resources imported in Splitter") // follow-up to warning in importPage
	}
	if imported.Dictionary().ContainsKey(cos.B) {
		imported.Dictionary().RemoveItem(cos.B)
		slog.Warn("multipdf: /B entry (beads) removed by splitter")
	}
	// remove page links to avoid copying not needed resources
	if err := s.processAnnotations(imported); err != nil {
		return err
	}

	s.pageDictMap[page.Dictionary()] = imported.Dictionary()
	s.pageToDocNumMap[page.Dictionary()] = len(s.destinationDocuments) - 1
	return nil
}

// SetSplitAtPage tells the splitting algorithm where to split the pages. The
// default is 1, so every page will become a new document. If it was two then
// each document would contain 2 pages. If the source document had 5 pages it
// would split into 3 new documents, 2 documents containing 2 pages and 1
// document containing one page.
//
// Java throws IllegalArgumentException for a page smaller than one, which is
// unchecked, so the port panics.
func (s *Splitter) SetSplitAtPage(split int) {
	if split <= 0 {
		panic("Number of pages is smaller than one")
	}
	s.splitLength = split
}

// SetStartPage sets the 1-based start page.
//
// Java throws IllegalArgumentException for a start page smaller than one.
func (s *Splitter) SetStartPage(start int) {
	if start <= 0 {
		panic("Start page is smaller than one")
	}
	s.startPage = start
}

// SetEndPage sets the 1-based end page.
//
// Java throws IllegalArgumentException for an end page smaller than one. An end
// page smaller than the start page is refused by Split, not here.
func (s *Splitter) SetEndPage(end int) {
	if end <= 0 {
		panic("End page is smaller than one")
	}
	s.endPage = end
}

// SourceDocument returns the pdf to be split.
func (s *Splitter) SourceDocument() *pdmodel.PDDocument { return s.sourceDocument }

// DestinationDocument returns the current destination pdf.
func (s *Splitter) DestinationDocument() *pdmodel.PDDocument {
	return s.currentDestinationDocument
}
