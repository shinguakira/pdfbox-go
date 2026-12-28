package text_test

// The StructParent PDFBOX-6303 (8dea3513b) made PDFMarkedContentExtractor store
// on every marked content sequence it collects. The Java has no test of it of
// its own: PDFMergerUtilityTest.checkWithNumberTree reads it back from real
// documents. These build the documents in memory and say what each override of
// the commit does, read off its source:
//
//   - processPage sets the current StructParent to the page's /StructParents;
//   - showForm and showTransparencyGroup set it to the form's /StructParents
//     and put the earlier value back in a finally;
//   - processAnnotation sets it to the annotation's /StructParent, and puts
//     back -1 -- `int savedStructParent = -1`, not the value it replaced;
//   - processType3Stream sets it to -1 and puts the earlier value back.
//
// beginMarkedContentSequence stamps the current value on the sequence it opens.

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/filter"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/documentinterchange/markedcontent"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/font"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/interactive/annotation"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/text"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/util"
)

// markedStream returns a COS stream holding the given content.
func markedStream(t *testing.T, content string) *cos.Stream {
	t.Helper()
	stream := cos.NewStream(filter.Provider{})
	w, err := stream.CreateWriter()
	if err != nil {
		t.Fatalf("CreateWriter: %v", err)
	}
	if _, err := w.Write([]byte(content)); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	return stream
}

// boxArray is [0 0 100 100].
func boxArray() *cos.Array {
	box := cos.NewArray()
	for _, value := range []float32{0, 0, 100, 100} {
		box.Add(cos.NewFloat(value))
	}
	return box
}

// formOf returns a form XObject stream with the given content. structParents
// below zero leaves /StructParents out; group makes it a transparency group;
// resources may be nil.
func formOf(t *testing.T, content string, structParents int, group bool,
	resources *cos.Dictionary) *cos.Stream {
	t.Helper()
	form := markedStream(t, content)
	form.SetItem(cos.Type, cos.XObject)
	form.SetItem(cos.Subtype, cos.Form)
	form.SetItem(cos.BBox, boxArray())
	if structParents >= 0 {
		form.SetInt(cos.StructParents, structParents)
	}
	if group {
		transparency := cos.NewDictionary()
		transparency.SetItem(cos.S, cos.Transparency)
		form.SetItem(cos.Group, transparency)
	}
	if resources != nil {
		form.SetItem(cos.Resources, resources)
	}
	return form
}

// xobjectResources returns a resource dictionary holding the given XObjects.
func xobjectResources(forms map[string]*cos.Stream) *cos.Dictionary {
	xobjects := cos.NewDictionary()
	for name, form := range forms {
		xobjects.SetItem(cos.GetPDFName(name), form)
	}
	resources := cos.NewDictionary()
	resources.SetItem(cos.XObject, xobjects)
	return resources
}

// pageOf returns a page with the given content and XObjects. structParents
// below zero leaves /StructParents out.
func pageOf(t *testing.T, content string, structParents int,
	forms map[string]*cos.Stream) *pdmodel.PDPage {
	t.Helper()
	page := pdmodel.NewPDPageOfSize(common.NewPDRectangleOf(0, 0, 300, 400))
	page.Dictionary().SetItem(cos.Contents, markedStream(t, content))
	page.SetResources(pdmodel.NewPDResourcesOf(xobjectResources(forms)))
	if structParents >= 0 {
		page.SetStructParents(structParents)
	}
	return page
}

// extract runs the extractor over the page.
func extract(t *testing.T, page *pdmodel.PDPage) *text.PDFMarkedContentExtractor {
	t.Helper()
	extractor := text.NewPDFMarkedContentExtractor()
	if err := extractor.ProcessPage(page); err != nil {
		t.Fatalf("ProcessPage: %v", err)
	}
	return extractor
}

// structParentsByMCID answers the StructParent of each top-level sequence, by
// the sequence's MCID.
func structParentsByMCID(t *testing.T,
	extractor *text.PDFMarkedContentExtractor) map[int]int {
	t.Helper()
	structParents := map[int]int{}
	for _, content := range extractor.MarkedContents() {
		mcid := content.MCID()
		if _, seen := structParents[mcid]; seen {
			t.Fatalf("MCID %d is on two sequences, so this test cannot tell them apart", mcid)
		}
		structParents[mcid] = content.StructParent()
	}
	return structParents
}

func expectStructParents(t *testing.T, got, want map[int]int) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("found sequences with MCIDs %v, want %v", keysOf(got), keysOf(want))
	}
	for mcid, structParent := range want {
		if actual, found := got[mcid]; !found {
			t.Errorf("MCID %d was not found", mcid)
		} else if actual != structParent {
			t.Errorf("MCID %d has StructParent %d, want %d", mcid, actual, structParent)
		}
	}
}

func keysOf(m map[int]int) []int {
	keys := make([]int, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	return keys
}

// TestMarkedContentTakesThePageStructParents is processPage: what is drawn in
// the page's own content stream carries the page's /StructParents, before a
// form and after it.
func TestMarkedContentTakesThePageStructParents(t *testing.T) {
	form := formOf(t, "/P <</MCID 1>> BDC EMC", 7, false, nil)
	page := pageOf(t,
		"/P <</MCID 0>> BDC EMC /Fm0 Do /P <</MCID 2>> BDC EMC", 5,
		map[string]*cos.Stream{"Fm0": form})

	expectStructParents(t, structParentsByMCID(t, extract(t, page)),
		map[int]int{0: 5, 1: 7, 2: 5})
}

// TestMarkedContentOfAPageWithoutStructParents is the -1 getStructParents()
// answers for a page that has no /StructParents.
func TestMarkedContentOfAPageWithoutStructParents(t *testing.T) {
	page := pageOf(t, "/P <</MCID 0>> BDC EMC", -1, nil)

	expectStructParents(t, structParentsByMCID(t, extract(t, page)),
		map[int]int{0: -1})
}

// TestMarkedContentOfAFormWithoutStructParents is showForm for a form that has
// none: the current value becomes the -1 getStructParents() answers, not the
// page's, and the page's comes back after.
func TestMarkedContentOfAFormWithoutStructParents(t *testing.T) {
	form := formOf(t, "/P <</MCID 1>> BDC EMC", -1, false, nil)
	page := pageOf(t,
		"/P <</MCID 0>> BDC EMC /Fm0 Do /P <</MCID 2>> BDC EMC", 5,
		map[string]*cos.Stream{"Fm0": form})

	expectStructParents(t, structParentsByMCID(t, extract(t, page)),
		map[int]int{0: 5, 1: -1, 2: 5})
}

// TestMarkedContentOfNestedForms is the finally of showForm: a form drawn by a
// form hands back the outer form's value, not the page's.
func TestMarkedContentOfNestedForms(t *testing.T) {
	inner := formOf(t, "/P <</MCID 2>> BDC EMC", 8, false, nil)
	outer := formOf(t,
		"/P <</MCID 1>> BDC EMC /Fm1 Do /P <</MCID 3>> BDC EMC", 7, false,
		xobjectResources(map[string]*cos.Stream{"Fm1": inner}))
	page := pageOf(t, "/Fm0 Do /P <</MCID 4>> BDC EMC", 5,
		map[string]*cos.Stream{"Fm0": outer})

	expectStructParents(t, structParentsByMCID(t, extract(t, page)),
		map[int]int{1: 7, 2: 8, 3: 7, 4: 5})
}

// TestMarkedContentOfATransparencyGroup is showTransparencyGroup, which is the
// same override for the form that has a /Group.
func TestMarkedContentOfATransparencyGroup(t *testing.T) {
	group := formOf(t, "/P <</MCID 1>> BDC EMC", 9, true, nil)
	page := pageOf(t,
		"/P <</MCID 0>> BDC EMC /Fm0 Do /P <</MCID 2>> BDC EMC", 5,
		map[string]*cos.Stream{"Fm0": group})

	expectStructParents(t, structParentsByMCID(t, extract(t, page)),
		map[int]int{0: 5, 1: 9, 2: 5})
}

// TestMarkedContentOfAFormInsideASequence is the nesting case: the form is
// drawn between BDC and EMC, so its sequence is held by the sequence around the
// Do and carries the form's value where the one around it carries the page's.
func TestMarkedContentOfAFormInsideASequence(t *testing.T) {
	form := formOf(t, "/P <</MCID 1>> BDC EMC", 7, false, nil)
	page := pageOf(t, "/Span <</MCID 3>> BDC /Fm0 Do EMC", 5,
		map[string]*cos.Stream{"Fm0": form})

	extractor := extract(t, page)
	contents := extractor.MarkedContents()
	if len(contents) != 1 {
		t.Fatalf("%d sequences at the top level, want 1", len(contents))
	}
	if got := contents[0].StructParent(); got != 5 {
		t.Errorf("the outer sequence has StructParent %d, want 5", got)
	}
	var nested *markedcontent.PDMarkedContent
	for _, content := range contents[0].Contents() {
		if candidate, isMarkedContent := content.(*markedcontent.PDMarkedContent); isMarkedContent {
			nested = candidate
		}
	}
	if nested == nil {
		t.Fatal("the outer sequence holds no nested sequence")
	}
	if got := nested.StructParent(); got != 7 {
		t.Errorf("the nested sequence has StructParent %d, want 7", got)
	}
}

// annotationOf returns an annotation whose appearance draws one sequence with
// the given MCID, and whose /StructParent is the given one.
func annotationOf(t *testing.T, mcid string, structParent int) annotation.PDAnnotation {
	t.Helper()
	appearance := formOf(t, "/P <</MCID "+mcid+">> BDC EMC", -1, false, nil)
	appearanceDictionary := cos.NewDictionary()
	appearanceDictionary.SetItem(cos.GetPDFName("N"), appearance)

	dictionary := cos.NewDictionary()
	dictionary.SetItem(cos.Type, cos.Annot)
	dictionary.SetItem(cos.Subtype, cos.GetPDFName("Square"))
	dictionary.SetItem(cos.Rect, boxArray())
	dictionary.SetItem(cos.AP, appearanceDictionary)
	dictionary.SetInt(cos.StructParent, structParent)
	created, err := annotation.CreateAnnotation(dictionary)
	if err != nil {
		t.Fatalf("CreateAnnotation: %v", err)
	}
	return created
}

// TestMarkedContentOfAnAnnotationAppearance is processAnnotation: the
// appearance carries the annotation's /StructParent, and what the extractor
// stamps afterwards is the -1 the override puts back.
func TestMarkedContentOfAnAnnotationAppearance(t *testing.T) {
	page := pageOf(t, "/P <</MCID 0>> BDC EMC", 5, nil)
	extractor := extract(t, page)

	if err := extractor.ShowAnnotation(annotationOf(t, "6", 9)); err != nil {
		t.Fatalf("ShowAnnotation: %v", err)
	}
	expectStructParents(t, structParentsByMCID(t, extractor), map[int]int{0: 5, 6: 9})

	// "int savedStructParent = -1;" -- the Java does not remember the value it
	// replaced, so a stream processed after an annotation is stamped with -1
	// where the page's 5 was current before. That looks like a slip in Java,
	// where the other overrides save the current value; it is ported as it is.
	again := pageOf(t, "/P <</MCID 7>> BDC EMC", 5, nil)
	if err := extractor.ProcessChildStream(again, again); err != nil {
		t.Fatalf("ProcessChildStream: %v", err)
	}
	expectStructParents(t, structParentsByMCID(t, extractor),
		map[int]int{0: 5, 6: 9, 7: -1})
}

// type3FontOf returns a Type 3 font with one glyph, code 97, whose procedure
// draws one sequence with the given MCID.
func type3FontOf(t *testing.T, mcid string) *font.PDType3Font {
	t.Helper()
	fontDict := cos.NewDictionary()
	fontDict.SetItem(cos.Type, cos.Font)
	fontDict.SetItem(cos.Subtype, cos.Type3)

	matrix := cos.NewArray()
	for _, value := range []float32{0.001, 0, 0, 0.001, 0, 0} {
		matrix.Add(cos.NewFloat(value))
	}
	fontDict.SetItem(cos.FontMatrix, matrix)
	fontDict.SetItem(cos.FontBBox, boxArray())

	charProcs := cos.NewDictionary()
	charProcs.SetItem(cos.GetPDFName("a"),
		markedStream(t, "1000 0 d0 /P <</MCID "+mcid+">> BDC EMC"))
	fontDict.SetItem(cos.CharProcs, charProcs)

	differences := cos.NewArray()
	differences.Add(cos.GetInteger(97))
	differences.Add(cos.GetPDFName("a"))
	encoding := cos.NewDictionary()
	encoding.SetItem(cos.Type, cos.Encoding)
	encoding.SetItem(cos.Differences, differences)
	fontDict.SetItem(cos.Encoding, encoding)

	widths := cos.NewArray()
	widths.Add(cos.NewFloat(1000))
	fontDict.SetItem(cos.Widths, widths)
	fontDict.SetInt(cos.FirstChar, 97)
	fontDict.SetInt(cos.LastChar, 97)

	type3, err := font.NewPDType3Font(fontDict, nil)
	if err != nil {
		t.Fatalf("NewPDType3Font: %v", err)
	}
	return type3
}

// TestMarkedContentOfAType3Glyph is processType3Stream: "Type 3 glyphs streams
// report -1", and the value that was current comes back.
//
// PDFTextStripper's engine never reaches a glyph procedure through
// processPage, so the glyph is shown by calling the method the page's text
// operators would have; Java's is protected and the port's is not.
func TestMarkedContentOfAType3Glyph(t *testing.T) {
	page := pageOf(t, "/P <</MCID 0>> BDC EMC", 5, nil)
	extractor := extract(t, page)

	if err := extractor.ShowType3Glyph(util.NewMatrix(), type3FontOf(t, "8"), 97,
		util.NewVector(1, 0)); err != nil {
		t.Fatalf("ShowType3Glyph: %v", err)
	}
	expectStructParents(t, structParentsByMCID(t, extractor), map[int]int{0: 5, 8: -1})

	// and the finally: a stream processed after it is stamped with the page's 5
	again := pageOf(t, "/P <</MCID 9>> BDC EMC", 5, nil)
	if err := extractor.ProcessChildStream(again, again); err != nil {
		t.Fatalf("ProcessChildStream: %v", err)
	}
	expectStructParents(t, structParentsByMCID(t, extractor),
		map[int]int{0: 5, 8: -1, 9: 5})
}
