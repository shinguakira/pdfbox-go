package multipdf

// The half of Splitter that carries the structure tree, the annotations and
// the destinations across.
//
// Slice 7 ported the rest and left these seven methods and the KCloner inner
// class out, because "each of them works on pdmodel/interactive and
// pdmodel/documentinterchange/logicalstructure ... and slice 8 brings that
// whole subtree". Slice 8 and slice 9 are merged, so the deferral has stopped
// being true; `PDFMergerUtilityTest` has eight cases that split a tagged
// document and check what came with it, and none of them can be ported without
// this. See migration/STATUS.md.

import (
	"fmt"
	"log/slog"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/documentinterchange/logicalstructure"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/graphics/form"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/graphics/image"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/interactive/annotation"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/interactive/documentnavigation/destination"
)

// fixNameDestinations is PDFBOX-6283: it fixes the destinations in
// /Root/Names/Dests by creating clones only for the destinations that are in
// the destination documents.
func (s *Splitter) fixNameDestinations() error {
	srcNames := s.sourceDocument.DocumentCatalog().Names()
	if srcNames == nil {
		return nil
	}
	srcDests := srcNames.Dests()
	if srcDests == nil {
		return nil
	}

	dstTreeAsMapList := make([]map[string]destination.PageDestination, len(s.destinationDocuments))
	for i := range dstTreeAsMapList {
		dstTreeAsMapList[i] = map[string]destination.PageDestination{}
	}

	// map all named destinations to the pages in the new documents
	srcTreeAsMap, err := srcDests.TreeAsMap()
	if err != nil {
		return err
	}
	for key, value := range srcTreeAsMap {
		if value == nil {
			// happens with file 000671.pdf, entry "Raff1"
			continue
		}
		pageDict, docIndex, inSplit := s.destinationDocumentOf(value)
		if !inSplit {
			// wasn't part of the split
			continue
		}
		dstPageDict := s.pageDictMaps[docIndex][pageDict]
		dstDestination, err := clonePageDestination(value)
		if err != nil {
			return err
		}
		dstDestination.SetPage(pdmodel.NewPDPageOf(dstPageDict))

		// add to the treeMap of the appropriate destination document
		dstTreeAsMapList[docIndex][key] = dstDestination
	}

	// Assign all non empty treemaps to the new documents
	for i, dstTreeAsMap := range dstTreeAsMapList {
		if len(dstTreeAsMap) == 0 {
			continue
		}
		destinationDocument := s.destinationDocuments[i]
		dstDocumentCatalog := destinationDocument.DocumentCatalog()
		dstDocumentNameDictionary := pdmodel.NewPDDocumentNameDictionary(dstDocumentCatalog)
		dstDests := pdmodel.NewPDDestinationNameTreeNode()
		dstDocumentNameDictionary.SetDests(dstDests)
		dstDocumentCatalog.SetNames(dstDocumentNameDictionary)
		dstDests.SetNames(dstTreeAsMap)
	}
	return nil
}

// fixNameDestinations2 is PDFBOX-6283: it fixes the destinations in /Root/Dests
// by creating clones only for the destinations that are in the destination
// documents. "Can be tested on file 503088.pdf."
func (s *Splitter) fixNameDestinations2() error {
	nameDestinationDictionary := s.sourceDocument.DocumentCatalog().Dests()
	if nameDestinationDictionary == nil || nameDestinationDictionary.Dictionary().Size() == 0 {
		return nil
	}

	dstDests := make([]*cos.Dictionary, len(s.destinationDocuments))
	for i := range dstDests {
		dstDests[i] = cos.NewDictionary()
	}

	// map all named destinations to the pages in the new documents
	for _, key := range nameDestinationDictionary.Dictionary().KeySet() {
		dest, err := nameDestinationDictionary.Destination(key.Name())
		if err != nil {
			return err
		}
		if pageDest, isPageDestination := dest.(destination.PageDestination); isPageDestination {
			pageDict, docIndex, inSplit := s.destinationDocumentOf(pageDest)
			if !inSplit {
				// wasn't part of the split
				continue
			}
			dstPageDict := s.pageDictMaps[docIndex][pageDict]
			dstDestination, err := clonePageDestination(pageDest)
			if err != nil {
				return err
			}
			dstDestination.SetPage(pdmodel.NewPDPageOf(dstPageDict))

			// add to the dictionary of the appropriate destination document
			dstDests[docIndex].SetItem(key, dstDestination.COSObject())
		} else if dest != nil {
			// add it everywhere, it doesn't reference a specific page
			for _, dict := range dstDests {
				dict.SetItem(key, dest.COSObject())
			}
		}
	}

	// Assign all non empty dictionaries to the new documents
	for i, dstDict := range dstDests {
		if dstDict.Size() == 0 {
			continue
		}
		dstDocumentCatalog := s.destinationDocuments[i].DocumentCatalog()
		// catalog.setDests() doesn't exist, maybe because it feels obsolete
		dstDocumentCatalog.Dictionary().SetItem(cos.Dests,
			pdmodel.NewPDDocumentNameDestinationDictionary(dstDict).COSObject())
	}
	return nil
}

// destinationDocumentOf finds the page a destination names, and in which
// destination document that page ended up. It is what the two fixNameDestinations
// do with `pageToDocNumMap.get(pageInTreeDest)`, which answers null for a
// destination that names no page as well as for a page that was not split.
func (s *Splitter) destinationDocumentOf(value destination.PageDestination) (
	pageDict *cos.Dictionary, docIndex int, inSplit bool) {
	pageInTreeDest := value.Page()
	if pageInTreeDest == nil {
		return nil, 0, false
	}
	pageDict, isDictionary := pageInTreeDest.COSObject().(*cos.Dictionary)
	if !isDictionary {
		return nil, 0, false
	}
	docIndex, inSplit = s.pageToDocNumMap[pageDict]
	return pageDict, docIndex, inSplit
}

// fixDestinations replaces the source page in the link destinations of the
// given destination document by the corresponding page of that document, or
// removes the page if it is not part of that document.
//
// "This must be called after all pages (and their annotations) have been
// processed."
func (s *Splitter) fixDestinations(docIndex int) {
	for _, pageDestination := range s.destToFixLists[docIndex] {
		srcPage, isPage := pageDestination.Page().(*pdmodel.PDPage)
		if !isPage {
			continue
		}
		dstPageDict := s.pageDictMap[srcPage.Dictionary()]
		// destination page is inside or outside this document
		if dstPageDict != nil {
			pageDestination.SetPage(pdmodel.NewPDPageOf(dstPageDict))
		} else {
			pageDestination.SetPage(nil)
		}
	}
}

// cloneStructureTree clones the structure tree from the source to the given
// destination document.
//
// "This must be called after all pages are processed."
func (s *Splitter) cloneStructureTree(destinationDocument *pdmodel.PDDocument) error {
	srcStructureTreeRoot := s.sourceDocument.DocumentCatalog().StructureTreeRoot()
	if srcStructureTreeRoot == nil {
		return nil
	}
	s.structDictMap = map[*cos.Dictionary]*cos.Dictionary{}
	dstStructureTreeRoot := logicalstructure.NewPDStructureTreeRoot()
	dstPageTree := destinationDocument.Pages()

	// clone /K, also fills structDictMap
	k1 := srcStructureTreeRoot.K()
	cloner := newKCloner(s)
	k2 := cloner.createClone(k1, dstStructureTreeRoot.COSObject(), nil)
	dstStructureTreeRoot.SetK(k2)

	// transfer ParentTree using the map because the dictionaries are all found
	// in the /K structure.
	dstNumberTreeAsMap := map[int]common.COSObjectable{}
	for p := 0; p < dstPageTree.Count(); p++ {
		page := dstPageTree.Get(p)
		if sp1 := page.StructParents(); sp1 != -1 {
			s.cloneTreeElement(dstNumberTreeAsMap, sp1)
		}
		for ann := range page.Annotations().All {
			if sp2 := structParentOf(ann); sp2 != -1 {
				s.cloneTreeElement(dstNumberTreeAsMap, sp2)
			}
			if normal := normalAppearanceStreamOf(ann); normal != nil {
				if err := s.processResources(resourcesOfAppearance(normal),
					dstNumberTreeAsMap, map[*cos.Dictionary]bool{}); err != nil {
					return err
				}
			}
		}
		if err := s.processResources(page.Resources(), dstNumberTreeAsMap,
			map[*cos.Dictionary]bool{}); err != nil {
			return err
		}
	}
	dstNumberTreeNode := common.NewPDNumberTreeNode(logicalstructure.ParentTreeValueConverter)
	dstNumberTreeNode.SetNumbers(dstNumberTreeAsMap)
	dstStructureTreeRoot.SetParentTree(dstNumberTreeNode)
	if upperLimit := dstNumberTreeNode.UpperLimit(); upperLimit != nil {
		dstStructureTreeRoot.SetParentTreeNextKey(*upperLimit + 1)
	}
	dstStructureTreeRoot.SetClassMap(srcStructureTreeRoot.ClassMap())
	s.cloneRoleMap(srcStructureTreeRoot, dstStructureTreeRoot)
	s.cloneIDTree(dstStructureTreeRoot)

	destinationDocument.DocumentCatalog().SetStructureTreeRoot(dstStructureTreeRoot)
	return nil
}

// clonePageDestination clones a page destination, by copying its array.
func clonePageDestination(value destination.PageDestination) (destination.PageDestination, error) {
	// PDPageDestination.getCOSObject() is declared to return COSArray in Java, so
	// no cast stands behind this; the port's COSObject answers cos.Base, and a
	// destination that holds anything else is a defect of the port, which the
	// panic names.
	valueBase := value.COSObject()
	valueArray, isArray := valueBase.(*cos.Array)
	if !isArray {
		panic(fmt.Sprintf("multipdf: a page destination holds a %T, not an array", valueBase))
	}
	clonedDestinationArray := cos.NewArrayOf(valueArray.ToList())
	cloned, err := destination.Create(clonedDestinationArray)
	if err != nil {
		return nil, err
	}
	// Java casts without checking, so a clone that is not a page destination
	// throws ClassCastException; the panic is that cast.
	pageDestination, isPageDestination := cloned.(destination.PageDestination)
	if !isPageDestination {
		panic(fmt.Sprintf("multipdf: the clone of a page destination is a %T, not a page destination",
			cloned))
	}
	return pageDestination, nil
}

// getSrcParentTreeAsMap flattens the source document's /ParentTree, once for the
// whole split.
func (s *Splitter) getSrcParentTreeAsMap() (map[int]common.COSObjectable, error) {
	srcStructureTreeRoot := s.sourceDocument.DocumentCatalog().StructureTreeRoot()
	if srcStructureTreeRoot == nil {
		return map[int]common.COSObjectable{}, nil
	}
	srcParentTree := srcStructureTreeRoot.ParentTree()
	if srcParentTree == nil {
		return map[int]common.COSObjectable{}, nil
	}
	return srcParentTree.TreeAsMap()
}

// getSrcIDTreeAsMap flattens the source document's /IDTree, once for the whole
// split.
func (s *Splitter) getSrcIDTreeAsMap() (map[string]*logicalstructure.PDStructureElement, error) {
	srcStructureTreeRoot := s.sourceDocument.DocumentCatalog().StructureTreeRoot()
	if srcStructureTreeRoot == nil {
		return map[string]*logicalstructure.PDStructureElement{}, nil
	}
	srcIDTree := srcStructureTreeRoot.IDTree()
	if srcIDTree == nil {
		return map[string]*logicalstructure.PDStructureElement{}, nil
	}
	return srcIDTree.TreeAsMap()
}

// cloneIDTree carries over the /IDTree entries whose structure elements were
// cloned.
func (s *Splitter) cloneIDTree(destStructTree *logicalstructure.PDStructureTreeRoot) {
	destNames := map[string]*logicalstructure.PDStructureElement{}
	for key, val := range s.srcIDTreeAsMap {
		if !s.idSet[key] || val == nil {
			continue
		}
		if dstDict := s.structDictMap[val.NodeDictionary()]; dstDict != nil {
			destNames[key] = logicalstructure.NewPDStructureElementOf(dstDict)
		}
	}
	if len(destNames) == 0 {
		return
	}
	destIDTree := pdmodel.NewPDStructureElementNameTreeNode()
	destIDTree.SetNames(destNames)
	destStructTree.SetIDTree(destIDTree)
	// See comment at the end of PDFMergerUtility.mergeIDTree()
}

// cloneRoleMap carries over the /RoleMap entries whose structure types were
// used.
//
// "needed because getRoleMap() and setRoleMap() have different map types?!"
func (s *Splitter) cloneRoleMap(srcStructTree, destStructTree *logicalstructure.PDStructureTreeRoot) {
	srcDict := srcStructTree.NodeDictionary().GetCOSDictionary(cos.RoleMap)
	if srcDict == nil {
		return
	}
	dstDict := cos.NewDictionary()
	for _, key := range srcDict.KeySet() {
		if s.roleSet[key] {
			dstDict.SetItem(key, srcDict.GetItem(key))
		}
	}
	destStructTree.NodeDictionary().SetItem(cos.RoleMap, dstDict)
}

// cloneTreeElement clones a /ParentTree element using the map, so that
// structure elements are replaced.
func (s *Splitter) cloneTreeElement(dstNumberTreeAsMap map[int]common.COSObjectable, sp int) {
	srcObj := s.srcParentTreeAsMap[sp] // this is a PDParentTreeValue class
	if srcObj == nil {
		return
	}
	var dstObj cos.Base
	switch actualSrcObj := srcObj.COSObject().(type) {
	case *cos.Array:
		// structure element or array: create a clone of the array
		dstArray := cos.NewArray()
		for i := 0; i < actualSrcObj.Size(); i++ {
			srcElement, isDictionary := actualSrcObj.GetObject(i).(*cos.Dictionary)
			if !isDictionary {
				dstArray.Add(nil)
				continue
			}
			// may be null
			if cloned := s.structDictMap[srcElement]; cloned != nil {
				dstArray.Add(cloned)
			} else {
				dstArray.Add(nil)
			}
		}
		dstObj = dstArray
	case *cos.Dictionary:
		// get the clone from the map
		if cloned := s.structDictMap[actualSrcObj]; cloned != nil {
			dstObj = cloned
		} else {
			// 164421.pdf, structure tree is weird.
			// also 250052.pdf, 250198.pdf, 257012.pdf, 271459.pdf (multiple),
			// 670045.pdf (multiple)
			// In 271459.pdf annotations on page 1 have StructParent numbers
			// that point to structure elements in the /ParentTree that point to
			// a different page.
			slog.Warn("multipdf: ParentTree index dictionary not found in /K", "index", sp)
		}
	default:
		slog.Warn("multipdf: tree element neither dictionary nor array",
			"type", typeNameOf(srcObj.COSObject()))
	}
	if dstObj != nil {
		converted, err := logicalstructure.ParentTreeValueConverter(dstObj)
		if err != nil {
			slog.Warn("multipdf: ParentTree element could not be converted", "index", sp)
			return
		}
		dstNumberTreeAsMap[sp] = converted
	}
}

// processResources looks for /StructParent and /StructParents and adds them to
// the destination tree.
func (s *Splitter) processResources(res *pdmodel.PDResources,
	dstNumberTreeAsMap map[int]common.COSObjectable,
	visited map[*cos.Dictionary]bool) error {
	if res == nil {
		return nil
	}
	if visited[res.Dictionary()] {
		// avoid endless recursion, e.g. with 002874.pdf
		return nil
	}
	visited[res.Dictionary()] = true

	for _, name := range res.XObjectNames() {
		xObject, err := res.GetXObject(name)
		if err != nil {
			return err
		}
		sp2 := -1
		switch object := xObject.(type) {
		case *form.PDFormXObject:
			sp2 = object.StructParents()
			if err := s.processResources(resourcesOfForm(object),
				dstNumberTreeAsMap, visited); err != nil {
				return err
			}
		case *image.PDImageXObject:
			sp2 = object.StructParent()
		}
		if sp2 != -1 {
			s.cloneTreeElement(dstNumberTreeAsMap, sp2)
		}
	}
	return nil
}

// resourcesOfForm narrows a form's resources, which the port declares as an
// interface so that graphics/form does not import pdmodel.
func resourcesOfForm(object *form.PDFormXObject) *pdmodel.PDResources {
	resources, isResources := object.Resources().(*pdmodel.PDResources)
	if !isResources {
		return nil
	}
	return resources
}

// structParentOf is `ann.getStructParent()`, which PDAnnotationBase has and the
// port's PDAnnotation interface does not.
func structParentOf(ann annotation.PDAnnotation) int {
	return ann.AnnotationDictionary().GetIntDefault(cos.StructParent, -1)
}

// normalAppearanceStreamOf is `ann.getNormalAppearanceStream()`.
func normalAppearanceStreamOf(ann annotation.PDAnnotation) *annotation.PDAppearanceStream {
	return ann.NormalAppearanceStream()
}

// typeNameOf is getClass().getSimpleName() for a log line.
func typeNameOf(base cos.Base) string {
	if base == nil {
		return "(null)"
	}
	return simpleName(base)
}

// resourcesOfAppearance narrows an appearance stream's resources, the way
// resourcesOfForm narrows a form's.
func resourcesOfAppearance(stream *annotation.PDAppearanceStream) *pdmodel.PDResources {
	resources, isResources := stream.Resources().(*pdmodel.PDResources)
	if !isResources {
		return nil
	}
	return resources
}
