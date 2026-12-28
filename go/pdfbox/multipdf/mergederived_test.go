package multipdf_test

// What PDFMergerUtility does since the Java commits after the port base that no
// Java test pins down.
//
// PDFMergerUtilityTest reaches most of it only through the documents it
// downloads, and only through what they happen to contain: it has no tagged
// document with an image XObject, none whose pages have no /Annots, and none
// that says what the merge does to /MarkInfo, /Lang, /ViewerPreferences or the
// /Names of a document that has none. These build their documents in memory
// and assert what the Java source decides, naming the commit that decided it.

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/filter"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/multipdf"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/documentinterchange/logicalstructure"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/graphics/image"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/interactive/viewerpreferences"
)

// streamOf returns a COS stream holding the given data.
func streamOf(t *testing.T, data string) *cos.Stream {
	t.Helper()
	stream := cos.NewStream(filter.Provider{})
	writer, err := stream.CreateWriter()
	if err != nil {
		t.Fatalf("CreateWriter: %v", err)
	}
	if _, err := writer.Write([]byte(data)); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	return stream
}

// boxOf is the array [0 0 10 10].
func boxOf() *cos.Array {
	box := cos.NewArray()
	for _, value := range []int{0, 0, 10, 10} {
		box.Add(cos.GetInteger(int64(value)))
	}
	return box
}

// formStream returns a form XObject with the given /StructParents and
// resources; the resources may be nil.
func formStream(t *testing.T, structParents int, resources *cos.Dictionary) *cos.Stream {
	t.Helper()
	form := streamOf(t, "q Q")
	form.SetItem(cos.Type, cos.XObject)
	form.SetItem(cos.Subtype, cos.Form)
	form.SetItem(cos.BBox, boxOf())
	form.SetInt(cos.StructParents, structParents)
	if resources != nil {
		form.SetItem(cos.Resources, resources)
	}
	return form
}

// xobjectsOf returns a resource dictionary with the given XObjects, which are
// given as name, stream pairs.
func xobjectsOf(entries ...any) *cos.Dictionary {
	xobjects := cos.NewDictionary()
	for i := 0; i < len(entries); i += 2 {
		xobjects.SetItem(cos.GetPDFName(entries[i].(string)), entries[i+1].(*cos.Stream))
	}
	resources := cos.NewDictionary()
	resources.SetItem(cos.XObject, xobjects)
	return resources
}

// imageIn is `(PDImageXObject) resources.getXObject(COSName.getPDFName(name))`.
func imageIn(t *testing.T, resources *pdmodel.PDResources, name string) *image.PDImageXObject {
	t.Helper()
	xobject, err := resources.GetXObject(cos.GetPDFName(name))
	if err != nil {
		t.Fatalf("getXObject(%s): %v", name, err)
	}
	imageXObject, isImage := xobject.(*image.PDImageXObject)
	if !isImage {
		t.Fatalf("XObject %s is a %T, want an image", name, xobject)
	}
	return imageXObject
}

// structElementOf returns a /StructElem of the given type under the given
// parent, on the given page.
func structElementOf(structType string, parent, page *cos.Dictionary, kids cos.Base) *cos.Dictionary {
	element := cos.NewDictionary()
	element.SetItem(cos.Type, cos.StructElem)
	element.SetItem(cos.S, cos.GetPDFName(structType))
	element.SetItem(cos.P, parent)
	if page != nil {
		element.SetItem(cos.Pg, page)
	}
	if kids != nil {
		element.SetItem(cos.K, kids)
	}
	return element
}

// Keys of the /ParentTree of a tagged document.
const (
	keyPage1  = 0
	keyPage2  = 1
	keyImage  = 2
	keyForm   = 3
	keyNested = 4

	// taggedNextKey is the /ParentTreeNextKey it is written with.
	taggedNextKey = 5
)

// taggedDocument is a two page document with a structure tree, built in memory.
//
// Page 1 has /StructParents 0 and the XObjects /Im0, an image with /StructParent
// 2, and /Fm0, a form with /StructParents 3 that draws /Fm1, a form with
// /StructParents 4. Page 2 has /StructParents 1 and the same /Fm0, the very
// stream, which is what a producer does with a form used on more than one page.
// The /ParentTree has an entry for each of the five.
type taggedDocument struct {
	doc    *pdmodel.PDDocument
	root   *logicalstructure.PDStructureTreeRoot
	image  *cos.Stream
	form   *cos.Stream
	nested *cos.Stream
}

func newTaggedDocument(t *testing.T) *taggedDocument {
	t.Helper()
	tagged := &taggedDocument{doc: pdmodel.NewPDDocument()}

	tagged.image = streamOf(t, "\x00")
	tagged.image.SetItem(cos.Type, cos.XObject)
	tagged.image.SetItem(cos.Subtype, cos.Image)
	tagged.image.SetInt(cos.Width, 1)
	tagged.image.SetInt(cos.Height, 1)
	tagged.image.SetInt(cos.BitsPerComponent, 8)
	tagged.image.SetItem(cos.ColorSpace, cos.DeviceGray)
	tagged.image.SetInt(cos.StructParent, keyImage)
	tagged.nested = formStream(t, keyNested, nil)
	tagged.form = formStream(t, keyForm, xobjectsOf("Fm1", tagged.nested))

	page1 := pdmodel.NewPDPage()
	page1.SetResources(pdmodel.NewPDResourcesOf(
		xobjectsOf("Im0", tagged.image, "Fm0", tagged.form)))
	page1.SetStructParents(keyPage1)
	page2 := pdmodel.NewPDPage()
	page2.SetResources(pdmodel.NewPDResourcesOf(xobjectsOf("Fm0", tagged.form)))
	page2.SetStructParents(keyPage2)
	tagged.doc.AddPage(page1)
	tagged.doc.AddPage(page2)

	tagged.root = logicalstructure.NewPDStructureTreeRoot()
	rootDictionary := tagged.root.NodeDictionary()
	document := structElementOf("Document", rootDictionary, nil, nil)
	objectReference := cos.NewDictionary()
	objectReference.SetItem(cos.Type, cos.OBJR)
	objectReference.SetItem(cos.Obj, tagged.image)
	objectReference.SetItem(cos.Pg, page1.Dictionary())
	elements := map[int]*cos.Dictionary{
		keyPage1:  structElementOf("P", document, page1.Dictionary(), cos.GetInteger(0)),
		keyPage2:  structElementOf("P", document, page2.Dictionary(), cos.GetInteger(0)),
		keyImage:  structElementOf("Figure", document, page1.Dictionary(), objectReference),
		keyForm:   structElementOf("P", document, page1.Dictionary(), cos.GetInteger(0)),
		keyNested: structElementOf("P", document, page1.Dictionary(), cos.GetInteger(0)),
	}
	kids := cos.NewArray()
	nums := cos.NewArray()
	for key := keyPage1; key <= keyNested; key++ {
		kids.Add(elements[key])
		nums.Add(cos.GetInteger(int64(key)))
		if key == keyImage {
			// an image is a content item of its own, so the value is the
			// element itself and not, as for a content stream, an array of
			// the elements the marked content in it belongs to
			nums.Add(elements[key])
			continue
		}
		parents := cos.NewArray()
		parents.Add(elements[key])
		nums.Add(parents)
	}
	document.SetItem(cos.K, kids)
	tagged.root.SetK(document)
	parentTree := cos.NewDictionary()
	parentTree.SetItem(cos.Nums, nums)
	rootDictionary.SetItem(cos.ParentTree, parentTree)
	tagged.root.SetParentTreeNextKey(taggedNextKey)
	tagged.doc.DocumentCatalog().SetStructureTreeRoot(tagged.root)
	return tagged
}

// parentTreeKeys is the keys of the /ParentTree of a document.
func parentTreeKeys(t *testing.T, root *logicalstructure.PDStructureTreeRoot) map[int]common.COSObjectable {
	t.Helper()
	keys, err := root.ParentTree().TreeAsMap()
	if err != nil {
		t.Fatalf("getTreeAsMap: %v", err)
	}
	return keys
}

// TestMergeOffsetsTheStructParentsOfXObjects is PDFBOX-6301 on a document that
// has an image, a form, a form in a form and a form on two pages, which the
// octopdf sample of testMappingXObjects has none but the nested form of.
//
// What Java's updateStructParentEntries(PDPage, PDPage, ...) decides: the
// /StructParent of an image and the /StructParents of a form get the
// destination's /ParentTreeNextKey added, the forms the form draws too, and a
// form met a second time, through the second page, is left alone because the
// first visit has already added it to the stream both pages share.
func TestMergeOffsetsTheStructParentsOfXObjects(t *testing.T) {
	destination := newTaggedDocument(t)
	defer destination.doc.Close()
	source := newTaggedDocument(t)
	defer source.doc.Close()
	const offset = 10
	destination.root.SetParentTreeNextKey(offset)

	if err := multipdf.NewPDFMergerUtility().AppendDocument(destination.doc, source.doc); err != nil {
		t.Fatalf("appendDocument: %v", err)
	}
	if got := destination.doc.NumberOfPages(); got != 4 {
		t.Fatalf("the merged document has %d pages, want 4", got)
	}

	// what the source brought: every key moved up by the offset
	appended1, appended2 := destination.doc.Page(2), destination.doc.Page(3)
	assertKey(t, "the /StructParents of page 3", appended1.StructParents(), offset+keyPage1)
	assertKey(t, "the /StructParents of page 4", appended2.StructParents(), offset+keyPage2)
	assertKey(t, "the /StructParent of /Im0 on page 3",
		imageIn(t, appended1.Resources(), "Im0").StructParent(), offset+keyImage)
	form := formIn(t, appended1.Resources(), "Fm0")
	assertKey(t, "the /StructParents of /Fm0 on page 3", form.StructParents(), offset+keyForm)
	assertKey(t, "the /StructParents of /Fm1 in /Fm0",
		formIn(t, resourcesOfForm(t, form), "Fm1").StructParents(), offset+keyNested)
	// "if (oldXObject == null || !visited.add(oldXObject.getCOSObject()))": the
	// form of page 4 is the one of page 3, and was moved once
	assertKey(t, "the /StructParents of /Fm0 on page 4",
		formIn(t, appended2.Resources(), "Fm0").StructParents(), offset+keyForm)

	// what the destination had is where it was
	original1 := destination.doc.Page(0)
	assertKey(t, "the /StructParents of page 1", original1.StructParents(), keyPage1)
	assertKey(t, "the /StructParent of /Im0 on page 1",
		imageIn(t, original1.Resources(), "Im0").StructParent(), keyImage)
	assertKey(t, "the /StructParents of /Fm0 on page 1",
		formIn(t, original1.Resources(), "Fm0").StructParents(), keyForm)

	// and the source was not written to: only what was cloned was moved
	assertKey(t, "the /StructParents of the source page 1", source.doc.Page(0).StructParents(), keyPage1)
	assertKey(t, "the /StructParent of the source image",
		source.image.GetInt(cos.StructParent), keyImage)
	assertKey(t, "the /StructParents of the source form",
		source.form.GetInt(cos.StructParents), keyForm)
	assertKey(t, "the /StructParents of the source nested form",
		source.nested.GetInt(cos.StructParents), keyNested)

	// the parent tree has the keys the pages and XObjects now say
	keys := parentTreeKeys(t, structureTreeRootOf(t, destination.doc))
	if len(keys) != 2*taggedNextKey {
		t.Errorf("the /ParentTree has %d entries, want %d", len(keys), 2*taggedNextKey)
	}
	for key := offset; key < offset+taggedNextKey; key++ {
		if _, found := keys[key]; !found {
			t.Errorf("the key %d is not in the /ParentTree", key)
		}
	}
	if got := structureTreeRootOf(t, destination.doc).ParentTreeNextKey(); got != offset+taggedNextKey {
		t.Errorf("/ParentTreeNextKey is %d, want %d", got, offset+taggedNextKey)
	}

	// The entry of the image holds an /OBJR for the image, and it names the
	// image of the page it was moved to: the object the page's /XObject has
	// under /Im0, not the one of the source and not a copy.
	element, isDictionary := keys[offset+keyImage].COSObject().(*cos.Dictionary)
	if !isDictionary {
		t.Fatalf("the entry of the image is a %T, want a dictionary", keys[offset+keyImage].COSObject())
	}
	objectReference, isDictionary := element.GetDictionaryObject(cos.K).(*cos.Dictionary)
	if !isDictionary {
		t.Fatalf("the /K of the element of the image is a %T, want an /OBJR",
			element.GetDictionaryObject(cos.K))
	}
	if got := objectReference.GetDictionaryObject(cos.Obj); got != imageIn(t, appended1.Resources(), "Im0").COSObject() {
		t.Errorf("the /Obj of the /OBJR is not the /Im0 of the page it was moved to")
	}
	if got := objectReference.GetCOSDictionary(cos.Pg); got != appended1.Dictionary() {
		t.Errorf("the /Pg of the /OBJR is not the page it was moved to")
	}
}

// assertKey fails where a /StructParent(s) value is not the wanted one.
func assertKey(t *testing.T, what string, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("%s is %d, want %d", what, got, want)
	}
}

// TestMergeLeavesTheAnnotsArrayAsCloned is 201a413b9: updateStructParentEntries
// used to collect the annotations in a new list and put it back with
// setAnnotations, which writes /Annots whether there is one or not and drops
// what is not an annotation. It now adds the offset to the annotations of the
// new page and leaves the array alone.
func TestMergeLeavesTheAnnotsArrayAsCloned(t *testing.T) {
	destination := newTaggedDocument(t)
	defer destination.doc.Close()
	source := newTaggedDocument(t)
	defer source.doc.Close()

	annotation := cos.NewDictionary()
	annotation.SetItem(cos.Type, cos.Annot)
	annotation.SetItem(cos.Subtype, cos.Link)
	annotation.SetItem(cos.Rect, boxOf())
	annotation.SetInt(cos.StructParent, 9)
	annots := cos.NewArray()
	annots.Add(annotation)
	annots.Add(cos.NullObject)
	source.doc.Page(1).Dictionary().SetItem(cos.Annots, annots)

	if err := multipdf.NewPDFMergerUtility().AppendDocument(destination.doc, source.doc); err != nil {
		t.Fatalf("appendDocument: %v", err)
	}

	if destination.doc.Page(2).Dictionary().ContainsKey(cos.Annots) {
		t.Error("page 3 had no /Annots in the source and has one in the merged document")
	}
	merged := destination.doc.Page(3).Dictionary().GetCOSArray(cos.Annots)
	if merged == nil {
		t.Fatal("page 4 lost its /Annots")
	}
	if merged.Size() != 2 {
		t.Errorf("the /Annots of page 4 has %d entries, want the source's 2, null included",
			merged.Size())
	}
	// the one that is an annotation got the offset
	if first, isDictionary := merged.GetObject(0).(*cos.Dictionary); !isDictionary {
		t.Errorf("the first entry of /Annots is a %T, want a dictionary", merged.GetObject(0))
	} else if got := first.GetInt(cos.StructParent); got != 9+taggedNextKey {
		t.Errorf("its /StructParent is %d, want %d", got, 9+taggedNextKey)
	}
}

// TestMergeMarkInfo is be725b8c0, PDFBOX-6276. The merge of a tagged document
// ORs /Marked of the two like it ORs /Suspect and /UserProperties, and it
// returns without writing a /MarkInfo where neither document has one. It used
// to write /Marked true into a /MarkInfo it made.
func TestMergeMarkInfo(t *testing.T) {
	yes, no := true, false
	for _, c := range []struct {
		name        string
		destination *bool
		source      *bool
		want        *bool
	}{
		{"neither has a /MarkInfo", nil, nil, nil},
		{"neither is marked", &no, &no, &no},
		{"the destination is marked", &yes, nil, &yes},
		{"the source is marked", nil, &yes, &yes},
		{"only the source is marked", &no, &yes, &yes},
		{"only the destination is marked", &yes, &no, &yes},
		{"the source has none and the destination is not marked", &no, nil, &no},
	} {
		t.Run(c.name, func(t *testing.T) {
			destination := newTaggedDocument(t)
			defer destination.doc.Close()
			source := newTaggedDocument(t)
			defer source.doc.Close()
			for doc, marked := range map[*pdmodel.PDDocument]*bool{
				destination.doc: c.destination, source.doc: c.source} {
				if marked != nil {
					markInfo := logicalstructure.NewPDMarkInfo()
					markInfo.SetMarked(*marked)
					doc.DocumentCatalog().SetMarkInfo(markInfo)
				}
			}

			if err := multipdf.NewPDFMergerUtility().AppendDocument(destination.doc, source.doc); err != nil {
				t.Fatalf("appendDocument: %v", err)
			}

			got := destination.doc.DocumentCatalog().MarkInfo()
			switch {
			case c.want == nil && got != nil:
				t.Errorf("the merge wrote a /MarkInfo, which neither document had")
			case c.want != nil && got == nil:
				t.Errorf("the merged document has no /MarkInfo, want /Marked %v", *c.want)
			case c.want != nil && got.IsMarked() != *c.want:
				t.Errorf("/Marked is %v, want %v", got.IsMarked(), *c.want)
			}
		})
	}
}

// plainDocument is a one page document with nothing else in it.
func plainDocument() *pdmodel.PDDocument {
	doc := pdmodel.NewPDDocument()
	doc.AddPage(pdmodel.NewPDPage())
	return doc
}

// TestMergeTakesLanguageAndViewerPreferencesOfAnUntaggedSource is 44fae93df:
// mergeLanguage and mergeViewerPreferences are no longer inside the block that
// merges the structure tree, so the source of a document without one is not
// ignored by them.
func TestMergeTakesLanguageAndViewerPreferencesOfAnUntaggedSource(t *testing.T) {
	destination := plainDocument()
	defer destination.Close()
	source := plainDocument()
	defer source.Close()
	source.DocumentCatalog().SetLanguage("de-DE")
	preferences := viewerpreferences.NewPDViewerPreferences()
	preferences.SetHideToolbar(true)
	source.DocumentCatalog().SetViewerPreferences(preferences)

	if err := multipdf.NewPDFMergerUtility().AppendDocument(destination, source); err != nil {
		t.Fatalf("appendDocument: %v", err)
	}

	if got := destination.DocumentCatalog().Language(); got != "de-DE" {
		t.Errorf("the language is %q, want \"de-DE\"", got)
	}
	merged := destination.DocumentCatalog().ViewerPreferences()
	if merged == nil {
		t.Fatal("the merged document has no /ViewerPreferences")
	}
	if !merged.HideToolbar() {
		t.Error("/HideToolbar was not taken from the source")
	}
}

// TestMergeNamesDropsAnIDTreeThatCameWithTheSource is 57d924998, PDFBOX-6299.
// The /IDTree that "doesn't belong there" is removed from the /Names of the
// destination after the source's /Names has been merged in, and Java looks the
// destination's /Names up again for that. A destination without any had none
// to look at before the merge, so the /IDTree that came with the clone stayed.
func TestMergeNamesDropsAnIDTreeThatCameWithTheSource(t *testing.T) {
	destination := plainDocument()
	defer destination.Close()
	source := plainDocument()
	defer source.Close()
	idTree := cos.NewDictionary()
	idTree.SetItem(cos.Names, cos.NewArray())
	names := cos.NewDictionary()
	names.SetItem(cos.IDTree, idTree)
	source.DocumentCatalog().COSObject().(*cos.Dictionary).SetItem(cos.Names, names)

	if err := multipdf.NewPDFMergerUtility().AppendDocument(destination, source); err != nil {
		t.Fatalf("appendDocument: %v", err)
	}

	merged := destination.DocumentCatalog().Names()
	if merged == nil {
		t.Fatal("the merged document has no /Names")
	}
	if merged.COSObject().(*cos.Dictionary).ContainsKey(cos.IDTree) {
		t.Error("the /IDTree is still in the /Names of the merged document")
	}
}
