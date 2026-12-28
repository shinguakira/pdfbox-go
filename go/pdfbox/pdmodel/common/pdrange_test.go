package common_test

// PDFBOX-5660, Apache e9079f6c8: getMin and getMax answer 0 where the entry is
// not a COSNumber, where they cast it without a check and threw
// ClassCastException before.
//
//	COSBase base = rangeArray.getObject(startingIndex * 2);
//	if (base instanceof COSNumber)
//	{
//	    return ((COSNumber) base).floatValue();
//	}
//	return 0;
//
// Java has no test of PDRange. The values below follow from that code and from
// COSArray.getObject, which follows a reference and answers null for the null
// object. An index past the end of the array is not looked at by the new code,
// so it still throws IndexOutOfBoundsException.

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common"
)

func TestMinAndMaxOfAnEntryThatIsNotANumberAreZero(t *testing.T) {
	array := cos.NewArray()
	array.Add(cos.GetPDFName("Min"))
	array.Add(cos.GetInteger(5))
	array.Add(cos.GetInteger(7))
	array.Add(cos.NullObject)
	array.Add(cos.NewObject(cos.GetPDFName("Indirect")))
	array.Add(cos.NewObject(cos.NewFloat(2.5)))

	for _, test := range []struct {
		index    int
		min, max float32
	}{
		{0, 0, 5},   // a name, then an integer
		{1, 7, 0},   // an integer, then the null object
		{2, 0, 2.5}, // a reference to a name, then a reference to a float
	} {
		r := common.NewPDRangeOfIndex(array, test.index)
		if got := r.Min(); got != test.min {
			t.Errorf("range %d: Min() = %v, want %v", test.index, got, test.min)
		}
		if got := r.Max(); got != test.max {
			t.Errorf("range %d: Max() = %v, want %v", test.index, got, test.max)
		}
	}
}

func TestMinAndMaxOfARangeBeyondTheArrayStillPanic(t *testing.T) {
	array := cos.ArrayOfFloats([]float32{0, 1})
	r := common.NewPDRangeOfIndex(array, 1)

	for name, get := range map[string]func() float32{"Min": r.Min, "Max": r.Max} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s() returned, want a panic for Java's IndexOutOfBoundsException", name)
				}
			}()
			get()
		}()
	}
}
