package common_test

// PDFBOX-6321 (a034ce948): COSArray.toCOSNameStringList passes over an entry
// that is not a name, where it threw ClassCastException. PDStream.getFileFilters
// calls it for an /FFilter array. The same commit's other half, for the strings
// of PDSeedValue, FDFField and the form fields, is pinned beside those classes.

import (
	"slices"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common"
)

// TestFileFiltersSkipsWhatIsNotAName reads `[(x) /FlateDecode]`.
func TestFileFiltersSkipsWhatIsNotAName(t *testing.T) {
	stream := cos.NewStream(nil)
	filters := cos.NewArray()
	filters.Add(cos.NewStringObj("x"))
	filters.Add(cos.GetPDFName("FlateDecode"))
	stream.SetItem(cos.FFilter, filters)

	want := []string{"FlateDecode"}
	if got := common.NewPDStream(stream).FileFilters(); !slices.Equal(got, want) {
		t.Errorf("FileFilters() = %q, want %q", got, want)
	}
}
