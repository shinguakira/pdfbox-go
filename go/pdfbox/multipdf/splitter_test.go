package multipdf_test

// Ported from
// pdfbox/src/test/java/org/apache/pdfbox/multipdf/SplitterTest.java, the cases
// testIllegalSplitting, testSplitCopiesNamedDestinations,
// testSplitCopiesNamedDestinations2, testSplitFixesLinkDestinationsPerDocument,
// testSplitStartPageBeyondLastPage, testSplitterCanBeReused and
// testSplitWithSharedStructureElements. testSplitClosesCreatedDocumentsOnFailure
// is in splitter_internal_test.go, because it needs a field the package keeps
// to itself. The other cases of SplitterTest are in splitwithstructure_test.go
// and mergerdownloaded_test.go.

import (
	"runtime"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/multipdf"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/documentinterchange/logicalstructure"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/interactive/annotation"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/interactive/documentnavigation/destination"
)

// thrown returns what f panics with, or nil if f returns. Where Java throws an
// unchecked IllegalArgumentException the port panics with its message.
func thrown(f func()) (value any) {
	defer func() { value = recover() }()
	f()
	return nil
}

// assertThrows is assertThrows(IllegalArgumentException.class, ...) followed by
// the assertEquals on the exception's message.
func assertThrows(t *testing.T, message string, f func()) {
	t.Helper()
	if got := thrown(f); got != message {
		t.Errorf("panicked with %v, want %q", got, message)
	}
}

// TestIllegalSplitting is testIllegalSplitting.
func TestIllegalSplitting(t *testing.T) {
	splitter := multipdf.NewSplitter()
	assertThrows(t, "Number of pages is smaller than one", func() { splitter.SetSplitAtPage(0) })
	assertThrows(t, "Start page is smaller than one", func() { splitter.SetStartPage(0) })
	assertThrows(t, "End page is smaller than one", func() { splitter.SetEndPage(0) })
	if got := thrown(func() { splitter.SetStartPage(2) }); got != nil {
		t.Fatalf("SetStartPage(2) panicked with %v", got)
	}
	if got := thrown(func() { splitter.SetEndPage(1) }); got != nil {
		t.Fatalf("SetEndPage(1) panicked with %v; Java refuses the pair in split(), not in a setter", got)
	}
	document := pdmodel.NewPDDocument()
	defer document.Close()
	assertThrows(t, "End page is smaller than startPage", func() { _, _ = splitter.Split(document) })
}

// TestEndPageSmallerThanStartPageInEitherOrder is the same refusal with the
// end page set first. The Java test sets the start page first. PDFBOX-6283
// (2af7c30bf) moved the check from setEndPage into split(), which compares the
// two fields whichever was set last.
func TestEndPageSmallerThanStartPageInEitherOrder(t *testing.T) {
	splitter := multipdf.NewSplitter()
	splitter.SetEndPage(1)
	splitter.SetStartPage(2)
	document := pdmodel.NewPDDocument()
	defer document.Close()
	assertThrows(t, "End page is smaller than startPage", func() { _, _ = splitter.Split(document) })
}

// namedDestinationDocument is the document both testSplitCopiesNamedDestinations
// cases build: three pages, and for each a fit destination that points at it.
func namedDestinationDocument() (*pdmodel.PDDocument, []*destination.PDPageFitDestination) {
	document := pdmodel.NewPDDocument()
	destinations := make([]*destination.PDPageFitDestination, 3)
	for i := range destinations {
		page := pdmodel.NewPDPage()
		document.AddPage(page)
		destinations[i] = destination.NewPDPageFitDestination()
		destinations[i].SetPage(page)
	}
	return document, destinations
}

// TestSplitCopiesNamedDestinations is testSplitCopiesNamedDestinations, which
// is PDFBOX-6283: "Verifies that named destinations (/Names /Dests) pointing to
// a page are copied to the split document that contains that page, remapped to
// the imported page, and that destinations pointing to other pages are not
// carried over."
func TestSplitCopiesNamedDestinations(t *testing.T) {
	document, destinations := namedDestinationDocument()
	defer document.Close()

	destNames := map[string]destination.PageDestination{}
	for i, dest := range destinations {
		name := "dest" + string(rune('0'+i))
		link := annotation.NewPDAnnotationLink()
		link.SetDestination(destination.NewPDNamedDestinationOf(name))
		link.SetRectangle(common.NewPDRectangleOf(10, 600, 100, 100))
		document.Page(i).SetAnnotations([]annotation.PDAnnotation{link})
		destNames[name] = dest
	}

	names := pdmodel.NewPDDocumentNameDictionary(document.DocumentCatalog())
	dests := pdmodel.NewPDDestinationNameTreeNode()
	dests.SetNames(destNames)
	names.SetDests(dests)
	document.DocumentCatalog().SetNames(names)

	result, err := multipdf.NewSplitter().Split(document)
	if err != nil {
		t.Fatalf("Split: %v", err)
	}
	defer closeAll(result)
	if len(result) != 3 {
		t.Fatalf("the document split into %d, want 3", len(result))
	}

	for i, splitDocument := range result {
		splitNames := splitDocument.DocumentCatalog().Names()
		if splitNames == nil {
			t.Fatalf("split document %d should have a name dictionary", i)
		}
		splitDests := splitNames.Dests()
		if splitDests == nil {
			t.Fatalf("split document %d should have a dests node", i)
		}
		copiedNames, err := splitDests.Names()
		if err != nil {
			t.Fatalf("split document %d: Names: %v", i, err)
		}
		if copiedNames == nil {
			t.Fatalf("split document %d has no names", i)
		}
		// only the destination pointing to this page should be present
		if len(copiedNames) != 1 {
			t.Errorf("split document %d has %d names, want 1", i, len(copiedNames))
		}

		expectedName := "dest" + string(rune('0'+i))
		copied, isFit := copiedNames[expectedName].(*destination.PDPageFitDestination)
		if !isFit {
			t.Fatalf("split document %d has %T for %q, want a fit destination",
				i, copiedNames[expectedName], expectedName)
		}
		// the destination must point to the imported page of the split document
		importedPage, isPage := copied.Page().(*pdmodel.PDPage)
		if !isPage {
			t.Fatalf("split document %d: the destination names %T, want a page", i, copied.Page())
		}
		if splitDocument.Page(0).Dictionary() != importedPage.Dictionary() {
			t.Errorf("split document %d: the destination does not point to its own page", i)
		}
		linkAnnotations := importedPage.Annotations().ToSlice()
		if len(linkAnnotations) == 0 {
			t.Fatalf("split document %d: the page has no annotation", i)
		}
		annLink, isLink := linkAnnotations[0].(*annotation.PDAnnotationLink)
		if !isLink {
			t.Fatalf("split document %d: the annotation is %T, want a link", i, linkAnnotations[0])
		}
		linkDestination, err := annLink.Destination()
		if err != nil {
			t.Fatalf("split document %d: getDestination: %v", i, err)
		}
		namedDestination, isNamed := linkDestination.(*destination.PDNamedDestination)
		if !isNamed {
			t.Fatalf("split document %d: the link's destination is %T, want a named one", i, linkDestination)
		}
		if got := namedDestination.NamedDestination(); got != expectedName {
			t.Errorf("split document %d: the link's destination is %q, want %q", i, got, expectedName)
		}
	}
}

// TestSplitCopiesNamedDestinations2 is testSplitCopiesNamedDestinations2, which
// is PDFBOX-6283: "Verifies that named destinations in Root/Dests pointing to a
// page are copied to the split document that contains that page, remapped to
// the imported page, and that destinations pointing to other pages are not
// carried over."
func TestSplitCopiesNamedDestinations2(t *testing.T) {
	document, destinations := namedDestinationDocument()
	defer document.Close()

	destDict := cos.NewDictionary()
	for i, dest := range destinations {
		destDict.SetItem(cos.GetPDFName("dest"+string(rune('0'+i))), dest.COSObject())
	}
	document.DocumentCatalog().Dictionary().SetItem(cos.Dests,
		pdmodel.NewPDDocumentNameDestinationDictionary(destDict).COSObject())

	result, err := multipdf.NewSplitter().Split(document)
	if err != nil {
		t.Fatalf("Split: %v", err)
	}
	defer closeAll(result)
	if len(result) != 3 {
		t.Fatalf("the document split into %d, want 3", len(result))
	}

	for i, splitDocument := range result {
		nameDestinationDictionary := splitDocument.DocumentCatalog().Dests()
		if nameDestinationDictionary == nil {
			t.Fatalf("split document %d should have a dests dictionary", i)
		}
		// only the destination pointing to this page should be present
		if got := nameDestinationDictionary.Dictionary().Size(); got != 1 {
			t.Errorf("split document %d has %d destinations, want 1", i, got)
		}

		expectedName := "dest" + string(rune('0'+i))
		found, err := nameDestinationDictionary.Destination(expectedName)
		if err != nil {
			t.Fatalf("split document %d: getDestination: %v", i, err)
		}
		copied, isFit := found.(*destination.PDPageFitDestination)
		if !isFit {
			t.Fatalf("split document %d has %T for %q, want a fit destination", i, found, expectedName)
		}
		// the destination must point to the imported page of the split document
		importedPage, isPage := copied.Page().(*pdmodel.PDPage)
		if !isPage {
			t.Fatalf("split document %d: the destination names %T, want a page", i, copied.Page())
		}
		if splitDocument.Page(0).Dictionary() != importedPage.Dictionary() {
			t.Errorf("split document %d: the destination does not point to its own page", i)
		}
	}
}

// TestSplitStartPageBeyondLastPage is testSplitStartPageBeyondLastPage.
func TestSplitStartPageBeyondLastPage(t *testing.T) {
	document := pdmodel.NewPDDocument()
	defer document.Close()
	document.AddPage(pdmodel.NewPDPage())
	splitter := multipdf.NewSplitter()
	splitter.SetStartPage(5)
	result, err := splitter.Split(document)
	if err != nil {
		t.Fatalf("Split: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("the document split into %d, want none", len(result))
	}
}

// TestSplitterCanBeReused is testSplitterCanBeReused.
func TestSplitterCanBeReused(t *testing.T) {
	splitter := multipdf.NewSplitter()
	for _, pageCount := range []int{3, 2} {
		func() {
			source := pdmodel.NewPDDocument()
			defer source.Close()
			for i := 0; i < pageCount; i++ {
				source.AddPage(pdmodel.NewPDPage())
			}
			result, err := splitter.Split(source)
			if err != nil {
				t.Fatalf("Split: %v", err)
			}
			defer closeAll(result)
			if len(result) != pageCount {
				t.Fatalf("a document of %d pages split into %d, want %d", pageCount, len(result), pageCount)
			}
			for _, dstDoc := range result {
				if got := dstDoc.NumberOfPages(); got != 1 {
					t.Errorf("a split document has %d pages, want 1", got)
				}
			}
		}()
	}
}

// TestSplitFixesLinkDestinationsPerDocument is
// testSplitFixesLinkDestinationsPerDocument: "Links must be fixed per split
// document: a link to a page in the same split document points to the imported
// page, a link to a page of another split document has no page."
func TestSplitFixesLinkDestinationsPerDocument(t *testing.T) {
	document := pdmodel.NewPDDocument()
	defer document.Close()
	pages := make([]*pdmodel.PDPage, 4)
	for i := range pages {
		pages[i] = pdmodel.NewPDPage()
		document.AddPage(pages[i])
	}
	addLink(pages[0], pages[1]) // same split document
	addLink(pages[0], pages[2]) // other split document
	addLink(pages[2], pages[3]) // same split document

	splitter := multipdf.NewSplitter()
	splitter.SetSplitAtPage(2)
	result := split(t, splitter, document, 2)
	defer closeAll(result)

	annotations0 := result[0].Page(0).Annotations().ToSlice()
	if len(annotations0) != 2 {
		t.Fatalf("the first page of the first document has %d annotations, want 2", len(annotations0))
	}
	inside0 := linkPageDestination(t, annotations0[0])
	outside0 := linkPageDestination(t, annotations0[1])
	if got := result[0].Pages().IndexOf(pageOfDestination(t, inside0)); got != 1 {
		t.Errorf("the link inside the first document points at page index %d, want 1", got)
	}
	if outside0.Page() != nil {
		t.Errorf("the link out of the first document still names a page")
	}

	annotations1 := result[1].Page(0).Annotations().ToSlice()
	if len(annotations1) != 1 {
		t.Fatalf("the first page of the second document has %d annotations, want 1", len(annotations1))
	}
	inside1 := linkPageDestination(t, annotations1[0])
	if got := result[1].Pages().IndexOf(pageOfDestination(t, inside1)); got != 1 {
		t.Errorf("the link inside the second document points at page index %d, want 1", got)
	}
}

// linkPageDestination is `(PDPageDestination) ((PDAnnotationLink)
// annotation).getDestination()`.
func linkPageDestination(t *testing.T, ann annotation.PDAnnotation) destination.PageDestination {
	t.Helper()
	link, isLink := ann.(*annotation.PDAnnotationLink)
	if !isLink {
		t.Fatalf("the annotation is %T, want a link", ann)
	}
	linkDestination, err := link.Destination()
	if err != nil {
		t.Fatalf("getDestination: %v", err)
	}
	pageDestination, isPageDestination := linkDestination.(destination.PageDestination)
	if !isPageDestination {
		t.Fatalf("the link's destination is %T, want a page destination", linkDestination)
	}
	return pageDestination
}

// pageOfDestination is `destination.getPage()`, for a destination that names a
// page.
func pageOfDestination(t *testing.T, pageDestination destination.PageDestination) *pdmodel.PDPage {
	t.Helper()
	page, isPage := pageDestination.Page().(*pdmodel.PDPage)
	if !isPage {
		t.Fatalf("the destination names %T, want a page", pageDestination.Page())
	}
	return page
}

// addLink adds to the page `from` a link whose destination is the page `to`.
func addLink(from, to *pdmodel.PDPage) {
	fitDestination := destination.NewPDPageFitDestination()
	fitDestination.SetPage(to)
	link := annotation.NewPDAnnotationLink()
	link.SetDestination(fitDestination)
	link.SetRectangle(common.NewPDRectangleOf(10, 600, 100, 100))
	annotations := append(from.Annotations().ToSlice(), annotation.PDAnnotation(link))
	from.SetAnnotations(annotations)
}

// TestSplitWithSharedStructureElements is testSplitWithSharedStructureElements:
// "A structure tree with 18 levels of arrays, each containing the array of the
// next level twice, and 18 levels of structure elements, each with the structure
// element of the next level twice in its /K array. The structure elements belong
// to the second page only. Shared arrays and structure elements which aren't part
// of a split document must not be cloned again for each reference."
//
// Java reads the bytes its thread has allocated from a ThreadMXBean. Go counts
// the bytes the whole process has allocated, which no other test adds to here,
// as none of the package's tests runs in parallel.
func TestSplitWithSharedStructureElements(t *testing.T) {
	// load and initialize the classes first
	splitSharedStructure(t, 1)

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	splitSharedStructure(t, 18)
	runtime.ReadMemStats(&after)
	allocated := after.TotalAlloc - before.TotalAlloc
	if allocated >= 16*1024*1024 {
		t.Errorf("%d bytes allocated", allocated)
	}
}

func splitSharedStructure(t *testing.T, levels int) {
	t.Helper()
	doc := pdmodel.NewPDDocument()
	defer doc.Close()
	page1 := pdmodel.NewPDPage()
	page2 := pdmodel.NewPDPage()
	doc.AddPage(page1)
	doc.AddPage(page2)

	array := cos.NewArray()
	array.Add(createStructureElement(cos.P, page1, cos.IntegerZero))
	for i := 0; i < levels; i++ {
		parent := cos.NewArray()
		parent.Add(array)
		parent.Add(array)
		array = parent
	}

	element := createStructureElement(cos.P, page2, cos.IntegerZero)
	for i := 0; i < levels; i++ {
		kids := cos.NewArray()
		kids.Add(element)
		kids.Add(element)
		element = createStructureElement(cos.GetPDFName("Div"), nil, kids)
	}

	k := cos.NewArray()
	k.Add(array)
	k.Add(element)
	structureTreeRoot := logicalstructure.NewPDStructureTreeRoot()
	structureTreeRoot.SetK(k)
	doc.DocumentCatalog().SetStructureTreeRoot(structureTreeRoot)

	result := split(t, multipdf.NewSplitter(), doc, 2)
	closeAll(result)
}

func createStructureElement(kind *cos.Name, page *pdmodel.PDPage, kids cos.Base) *cos.Dictionary {
	element := cos.NewDictionary()
	element.SetItem(cos.Type, cos.GetPDFName("StructElem"))
	element.SetItem(cos.S, kind)
	if page != nil {
		element.SetItem(cos.Pg, page.COSObject())
	}
	element.SetItem(cos.K, kids)
	return element
}

// TestSplitKeepsAnEmptyStructureElementID is not in SplitterTest. Java collects
// the /ID of each structure element it clones with `if (id != null)
// idSet.add(id)`, which keeps an /ID that is the empty string, and cloneIDTree
// then carries the /IDTree entry named "" into the split document. The
// expected value follows from that code: the split document's /IDTree holds the
// name "" and it names a structure element.
func TestSplitKeepsAnEmptyStructureElementID(t *testing.T) {
	doc := pdmodel.NewPDDocument()
	defer doc.Close()
	page := pdmodel.NewPDPage()
	doc.AddPage(page)

	element := createStructureElement(cos.P, page, cos.IntegerZero)
	element.SetItem(cos.ID, cos.NewStringObj(""))
	k := cos.NewArray()
	k.Add(element)
	structureTreeRoot := logicalstructure.NewPDStructureTreeRoot()
	structureTreeRoot.SetK(k)
	idTree := pdmodel.NewPDStructureElementNameTreeNode()
	idTree.SetNames(map[string]*logicalstructure.PDStructureElement{
		"": logicalstructure.NewPDStructureElementOf(element),
	})
	structureTreeRoot.SetIDTree(idTree)
	doc.DocumentCatalog().SetStructureTreeRoot(structureTreeRoot)

	result := split(t, multipdf.NewSplitter(), doc, 1)
	defer closeAll(result)

	dstStructureTreeRoot := result[0].DocumentCatalog().StructureTreeRoot()
	if dstStructureTreeRoot == nil {
		t.Fatal("the split document has no structure tree")
	}
	dstIDTree := dstStructureTreeRoot.IDTree()
	if dstIDTree == nil {
		t.Fatal("the split document has no /IDTree")
	}
	names, err := dstIDTree.TreeAsMap()
	if err != nil {
		t.Fatalf("getTreeAsMap: %v", err)
	}
	if names[""] == nil {
		t.Errorf("the split document's /IDTree is %v, want an entry named \"\"", names)
	}
}
