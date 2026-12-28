package fdf_test

// JAVA-BUGS 45: `FDFDictionary.getPages` reads each entry of `/Pages` with
// `COSArray.get`, which hands back an indirect reference as it stands, where
// every other list accessor of the class uses `getObject` and dereferences it.
// PDFBOX-6321 made the same change to `getEmbeddedFDFs`.

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/filter"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/fdf"
)

// TestPagesResolvesAnIndirectPage is the defect.
//
// The expected behaviour is `getFields`', three methods above: read the entry
// with `getObject`, so a page written as an indirect object is the dictionary
// it refers to. Nothing in the FDF specification says the entries of `/Pages`
// must be direct, and PDFBox's own writer makes them indirect, so Java throws
// ClassCastException on files it wrote itself.
func TestPagesResolvesAnIndirectPage(t *testing.T) {
	page := cos.NewDictionary()
	page.SetString(cos.T, "page one")

	dictionary := cos.NewDictionary()
	dictionary.SetItem(cos.Pages, cos.NewArrayOf([]cos.Base{cos.NewObject(page)}))

	pages := fdf.NewFDFDictionaryOf(dictionary).Pages()
	if pages == nil {
		t.Fatal("Pages() answered nothing for a /Pages of one entry")
	}
	if got := pages.Size(); got != 1 {
		t.Fatalf("Pages() has %d entries, want 1", got)
	}
}

// TestPagesStillReadsADirectPage keeps the entry that needs no dereferencing,
// which is the only shape the Java could read.
func TestPagesStillReadsADirectPage(t *testing.T) {
	page := cos.NewDictionary()

	dictionary := cos.NewDictionary()
	dictionary.SetItem(cos.Pages, cos.NewArrayOf([]cos.Base{page}))

	pages := fdf.NewFDFDictionaryOf(dictionary).Pages()
	if pages == nil || pages.Size() != 1 {
		t.Fatalf("Pages() = %v, want one page", pages)
	}
}

// TestEmbeddedFDFsResolvesAnIndirectEntry is the second site of the same
// change: an entry of `/EmbeddedFDFs` written as an indirect object is the file
// specification it refers to, which `getObject` gives and `get` did not.
func TestEmbeddedFDFsResolvesAnIndirectEntry(t *testing.T) {
	dictionary := cos.NewDictionary()
	dictionary.SetItem(cos.EmbeddedFDFs, cos.NewArrayOf([]cos.Base{
		cos.NewObject(cos.NewStringObj("embedded.fdf")),
	}))

	embedded, err := fdf.NewFDFDictionaryOf(dictionary).EmbeddedFDFs()
	if err != nil {
		t.Fatalf("EmbeddedFDFs() failed: %v", err)
	}
	if embedded == nil || embedded.Size() != 1 {
		t.Fatalf("EmbeddedFDFs() = %v, want one file specification", embedded)
	}
}

// TestListsAcceptTheEntriesTheJavaCastAccepts is the cast that getFields,
// getPages and getAnnotations all write, `(COSDictionary) array.getObject(i)`,
// and that FDFField.getKids, FDFPage.getTemplates and FDFTemplate.getFields
// write as well.
// getObject answers null for the null object, and the cast lets null through; a
// COSStream is a COSDictionary, so the cast lets that through too. The Java
// builds a wrapper over each entry, so every list holds as many entries as its
// array does (the annotation list holds null for each, which is what
// FDFAnnotation.create answers for a null and for a dictionary with no
// subtype).
func TestListsAcceptTheEntriesTheJavaCastAccepts(t *testing.T) {
	entries := func() *cos.Array {
		return cos.NewArrayOf([]cos.Base{cos.NullObject, cos.NewStream(filter.Provider{})})
	}
	dictionary := cos.NewDictionary()
	dictionary.SetItem(cos.Pages, entries())
	dictionary.SetItem(cos.Fields, entries())
	dictionary.SetItem(cos.Annots, entries())
	fdfDictionary := fdf.NewFDFDictionaryOf(dictionary)

	check := func(name string, size func() int) {
		t.Helper()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("%s panicked: %v", name, r)
			}
		}()
		if got := size(); got != 2 {
			t.Errorf("%s holds %d entries, want 2", name, got)
		}
	}
	check("Pages()", func() int { return fdfDictionary.Pages().Size() })
	check("Fields()", func() int { return fdfDictionary.Fields().Size() })
	check("Annotations()", func() int {
		annotations, err := fdfDictionary.Annotations()
		if err != nil {
			t.Fatalf("Annotations() failed: %v", err)
		}
		return annotations.Size()
	})

	// the same cast in the three classes beside it
	withKids := cos.NewDictionary()
	withKids.SetItem(cos.Kids, entries())
	check("FDFField.Kids()", func() int { return fdf.NewFDFFieldOf(withKids).Kids().Size() })
	withTemplates := cos.NewDictionary()
	withTemplates.SetItem(cos.Templates, entries())
	check("FDFPage.Templates()", func() int {
		return fdf.NewFDFPageOf(withTemplates).Templates().Size()
	})
	withFields := cos.NewDictionary()
	withFields.SetItem(cos.Fields, entries())
	check("FDFTemplate.Fields()", func() int {
		return fdf.NewFDFTemplateOf(withFields).Fields().Size()
	})
}
