package common

import (
	"fmt"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
)

// PDRange is a one dimensional interval, a minimum and a maximum, held as two
// adjacent entries of a COS array.
//
// Port of org.apache.pdfbox.pdmodel.common.PDRange. The array may hold several
// ranges end to end, which is what the starting index picks between.
type PDRange struct {
	rangeArray    *cos.Array
	startingIndex int
}

var _ COSObjectable = (*PDRange)(nil)

// NewPDRange returns the range 0 to 1.
func NewPDRange() *PDRange {
	rangeArray := cos.NewArray()
	rangeArray.Add(cos.FloatZero)
	rangeArray.Add(cos.FloatOne)
	return &PDRange{rangeArray: rangeArray}
}

// NewPDRangeOf returns the first range of the given array.
func NewPDRangeOf(rangeArray *cos.Array) *PDRange {
	return &PDRange{rangeArray: rangeArray}
}

// NewPDRangeOfIndex returns the range at the given index of the given array.
func NewPDRangeOfIndex(rangeArray *cos.Array, index int) *PDRange {
	return &PDRange{rangeArray: rangeArray, startingIndex: index}
}

// COSObject returns the array below this range.
func (r *PDRange) COSObject() cos.Base { return r.rangeArray }

// COSArray returns the array below this range.
func (r *PDRange) COSArray() *cos.Array { return r.rangeArray }

// Min returns the lower bound, or 0 where the entry is not a number.
//
// Java cast the entry to COSNumber without a check until PDFBOX-5660, so a
// range whose array held something else threw ClassCastException. An index
// that is past the end of the array is still an IndexOutOfBoundsException, which
// the port panics with too.
func (r *PDRange) Min() float32 {
	if min, ok := r.rangeArray.GetObject(r.startingIndex * 2).(cos.Number); ok {
		return min.FloatValue()
	}
	return 0
}

// SetMin sets the lower bound.
func (r *PDRange) SetMin(min float32) {
	r.rangeArray.Set(r.startingIndex*2, cos.NewFloat(min))
}

// Max returns the upper bound, or 0 where the entry is not a number, as Min
// does.
func (r *PDRange) Max() float32 {
	if max, ok := r.rangeArray.GetObject(r.startingIndex*2 + 1).(cos.Number); ok {
		return max.FloatValue()
	}
	return 0
}

// SetMax sets the upper bound.
func (r *PDRange) SetMax(max float32) {
	r.rangeArray.Set(r.startingIndex*2+1, cos.NewFloat(max))
}

// String is Java's toString.
func (r *PDRange) String() string {
	return fmt.Sprintf("PDRange{%v, %v}", r.Min(), r.Max())
}
