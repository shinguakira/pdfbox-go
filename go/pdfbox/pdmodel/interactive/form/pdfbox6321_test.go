package form_test

// PDFBOX-6321 (a034ce948): COSArray.toCOSStringStringList passes over an entry
// that is not a string, where it threw ClassCastException. PDChoice.getValue,
// PDButton.getExportValues and PDField.importFDF call it.

import (
	"slices"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/fdf"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/font"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/interactive/form"
)

// stringsAmongOthers is `[/x (A) 3 (B)]`.
func stringsAmongOthers() *cos.Array {
	a := cos.NewArray()
	a.Add(cos.GetPDFName("x"))
	a.Add(cos.NewStringObj("A"))
	a.Add(cos.IntegerThree)
	a.Add(cos.NewStringObj("B"))
	return a
}

// TestChoiceValueSkipsWhatIsNotAString reads the /V and the /DV of a choice.
func TestChoiceValueSkipsWhatIsNotAString(t *testing.T) {
	document := pdmodel.NewPDDocument()
	defer document.Close()
	choice := form.NewPDListBox(form.NewPDAcroForm(document))
	choice.FieldDictionary().SetItem(cos.V, stringsAmongOthers())
	choice.FieldDictionary().SetItem(cos.DV, stringsAmongOthers())

	want := []string{"A", "B"}
	if got := choice.Value(); !slices.Equal(got, want) {
		t.Errorf("Value() = %q, want %q", got, want)
	}
	if got := choice.DefaultValue(); !slices.Equal(got, want) {
		t.Errorf("DefaultValue() = %q, want %q", got, want)
	}
}

// TestButtonExportValuesSkipsWhatIsNotAString reads the /Opt of a check box.
func TestButtonExportValuesSkipsWhatIsNotAString(t *testing.T) {
	document := pdmodel.NewPDDocument()
	defer document.Close()
	checkBox := form.NewPDCheckBox(form.NewPDAcroForm(document))
	checkBox.FieldDictionary().SetItem(cos.Opt, stringsAmongOthers())

	want := []string{"A", "B"}
	if got := checkBox.ExportValues(); !slices.Equal(got, want) {
		t.Errorf("ExportValues() = %q, want %q", got, want)
	}
}

// TestImportFDFOfAnArraySkipsWhatIsNotAString imports `[/x (A) 3 (B)]` into a
// list box that allows more than one selection and offers A and B. Setting its
// value draws it, so it has the page, the rectangle and the default appearance
// of PDListBoxTest's list box.
func TestImportFDFOfAnArraySkipsWhatIsNotAString(t *testing.T) {
	document := pdmodel.NewPDDocument()
	defer document.Close()
	page := pdmodel.NewPDPageOfSize(common.A4)
	document.AddPage(page)
	acroForm := form.NewPDAcroForm(document)
	helvetica, err := font.NewPDType1FontStandard14(font.Helvetica)
	if err != nil {
		t.Fatal(err)
	}
	resources := pdmodel.NewPDResources()
	resources.PutFont(cos.Helv, helvetica)
	acroForm.SetDefaultResources(resources)
	acroForm.SetDefaultAppearance("/Helv 0 Tf 0 g")

	listBox := form.NewPDListBox(acroForm)
	listBox.SetDefaultAppearance("/Helv 12 Tf 0g")
	widget := listBox.Widgets()[0]
	widget.SetRectangle(common.NewPDRectangleOf(50, 750, 200, 50))
	widget.SetPage(page)
	listBox.SetMultiSelect(true)
	listBox.SetOptions([]string{"A", "B"})

	fdfField := fdf.NewFDFField()
	fdfField.SetCOSValue(stringsAmongOthers())
	if err := form.ImportFDF(listBox, fdfField); err != nil {
		t.Fatalf("ImportFDF: %v", err)
	}

	want := []string{"A", "B"}
	if got := listBox.Value(); !slices.Equal(got, want) {
		t.Errorf("Value() = %q, want %q", got, want)
	}
}
