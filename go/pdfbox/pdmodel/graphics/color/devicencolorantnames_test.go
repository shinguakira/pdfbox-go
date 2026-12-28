package color

import (
	"reflect"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
)

// TestDeviceNColorantNamesPassOverAnIndirectName is not in PDDeviceNTest.
// Java's getColorantNames answers `((COSArray) base).toCOSNameStringList()`,
// which since PDFBOX-6321 (a034ce948) keeps the entries that are COSName as
// they are stored: `objects.stream().filter(COSName.class::isInstance)`. An
// indirect reference to a name is a COSObject there, so it is passed over,
// where the port followed the reference and kept the name. The expected value
// is what that stream pipeline answers for this array: A and C.
func TestDeviceNColorantNamesPassOverAnIndirectName(t *testing.T) {
	names := cos.NewArray()
	names.Add(cos.GetPDFName("A"))
	names.Add(cos.NewObject(cos.GetPDFName("B")))
	names.Add(cos.GetPDFName("C"))
	names.Add(cos.NewStringObj("D"))

	deviceN := NewPDDeviceN()
	deviceN.array.Set(deviceNColorantNames, names)

	got := deviceN.ColorantNames()
	want := []string{"A", "C"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ColorantNames() = %q, want %q", got, want)
	}
}
