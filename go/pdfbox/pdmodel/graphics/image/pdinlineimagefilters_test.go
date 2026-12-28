package image

import (
	"reflect"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
)

// TestInlineImageFiltersPassOverAnIndirectName is not in PDInlineImageTest.
// Java's getFilters answers `((COSArray) filters).toCOSNameStringList()` for an
// array, which since PDFBOX-6321 (a034ce948) keeps the entries that are COSName
// as they are stored: `objects.stream().filter(COSName.class::isInstance)`. An
// indirect reference to a name is a COSObject there, so it is passed over,
// where the port followed the reference and kept the name. The expected value
// is what that stream pipeline answers for this array: AHx and Fl.
func TestInlineImageFiltersPassOverAnIndirectName(t *testing.T) {
	filters := cos.NewArray()
	filters.Add(cos.GetPDFName("AHx"))
	filters.Add(cos.NewObject(cos.GetPDFName("DCT")))
	filters.Add(cos.GetPDFName("Fl"))
	filters.Add(cos.NewStringObj("LZW"))
	parameters := cos.NewDictionary()
	parameters.SetItem(cos.Filter, filters)

	got := (&PDInlineImage{parameters: parameters}).Filters()
	want := []string{"AHx", "Fl"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Filters() = %q, want %q", got, want)
	}
}
