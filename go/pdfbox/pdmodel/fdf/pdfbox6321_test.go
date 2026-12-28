package fdf_test

// PDFBOX-6321 (a034ce948): COSArray.toCOSStringStringList passes over an entry
// that is not a string, where it threw ClassCastException. FDFField.getValue
// calls it for an array value.

import (
	"slices"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/fdf"
)

// TestFieldValueOfAnArraySkipsWhatIsNotAString reads `[/x (A) 3 (B)]`.
func TestFieldValueOfAnArraySkipsWhatIsNotAString(t *testing.T) {
	values := cos.NewArray()
	values.Add(cos.GetPDFName("x"))
	values.Add(cos.NewStringObj("A"))
	values.Add(cos.IntegerThree)
	values.Add(cos.NewStringObj("B"))

	field := fdf.NewFDFField()
	field.SetCOSValue(values)

	value, err := field.Value()
	if err != nil {
		t.Fatalf("Value: %v", err)
	}
	got, isList := value.([]string)
	if !isList {
		t.Fatalf("Value() = %#v, want a []string", value)
	}
	if want := []string{"A", "B"}; !slices.Equal(got, want) {
		t.Errorf("Value() = %q, want %q", got, want)
	}
}
