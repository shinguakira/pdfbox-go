package function

// PDFBOX-6385 (Apache 96315044b) rewrote how PDFunctionType0 reads its sample
// table, and the arithmetic of the index of a sample, calcSampleIndex, which
// the same change calls through getSample, is Java's: int and float, not Go's
// int. It is private to Rinterpol, so these are written inside the package.
//
// The expected values are the results of the arithmetic of the Java method, run
// line by line over the same sizes and coordinates with the current JDK:
//
//	int index = 0;
//	int sizeProduct = 1;
//	for (int i = dimension - 2; i >= 0; --i) { sizeProduct *= sizeValues[i]; }
//	for (int i = dimension - 1; i >= 0; --i)
//	{
//	    index += sizeProduct * vector[i];
//	    if (i - 1 >= 0) { sizeProduct /= sizeValues[i - 1]; }
//	}
//
// `sizeProduct *= sizeValues[i]` is (int) (sizeProduct * sizeValues[i]) with the
// product a float: it truncates, holds the result to the int range and turns NaN
// into 0. `index +=` wraps.

import (
	"math"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
)

func TestCalcSampleIndexIsJavaArithmetic(t *testing.T) {
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))

	for _, test := range []struct {
		name   string
		sizes  []float32
		vector []int
		want   int
	}{
		{"one dimension", []float32{4}, []int{3}, 3},
		{"two dimensions", []float32{2, 3}, []int{1, 2}, 5},
		{"three dimensions", []float32{3, 4, 5}, []int{2, 3, 4}, 59},
		{"real sizes, first row", []float32{2.9, 3.9}, []int{1, 0}, 0},
		{"real sizes, last row", []float32{2.9, 3.9}, []int{1, 2}, 4},
		{"size of zero first", []float32{0, 3}, []int{-1, -1}, 0},
		{"size of zero first, coordinates", []float32{0, 3}, []int{5, 7}, 0},
		{"size of zero last", []float32{3, 0}, []int{1, 1}, 4},
		{"negative size", []float32{-4, 2}, []int{1, 1}, -3},
		{"size NaN", []float32{nan, 2}, []int{1, 1}, 0},
		{"size infinite", []float32{inf, 2, 2}, []int{1, 1, 1}, -1073741825},
		{"product past an int is held to the largest int", []float32{100000, 100000, 3},
			[]int{1, 99999, 2}, 2147378524},
		{"index past an int wraps", []float32{65536, 65536, 3}, []int{0, 0, 2}, -2},
		{"index past an int wraps, further", []float32{65536, 65536, 3}, []int{7, 9, 1},
			-2147188737},
	} {
		t.Run(test.name, func(t *testing.T) {
			dictionary := cos.NewDictionary()
			dictionary.SetItem(cos.Size, cos.ArrayOfFloats(test.sizes))
			f := NewPDFunctionType0(dictionary)
			r := newRinterpol(f, make([]float32, len(test.vector)), nil, nil)

			if got := r.calcSampleIndex(test.vector); got != test.want {
				t.Errorf("calcSampleIndex(%v) over the sizes %v = %d, want %d",
					test.vector, test.sizes, got, test.want)
			}
		})
	}
}

// TestSampleOutOfTheTableIsAllZeros: getSample answers a sample of zeros, as many
// as there are outputs, for an index that is negative or past the table, and the
// sample itself for one inside it.
func TestSampleOutOfTheTableIsAllZeros(t *testing.T) {
	dictionary := cos.NewDictionary()
	dictionary.SetItem(cos.Domain, cos.ArrayOfFloats([]float32{0, 1}))
	dictionary.SetItem(cos.Range, cos.ArrayOfFloats([]float32{0, 1, 0, 1}))
	f := NewPDFunctionType0(dictionary)
	f.samples = [][]int{{7, 8}}
	r := newRinterpol(f, []float32{0}, nil, nil)

	for _, index := range []int{-1, 1, 2, 1 << 30} {
		got := r.getSample(index)
		if len(got) != 2 || got[0] != 0 || got[1] != 0 {
			t.Errorf("getSample(%d) = %v, want [0 0]", index, got)
		}
	}
	if got := r.getSample(0); len(got) != 2 || got[0] != 7 || got[1] != 8 {
		t.Errorf("getSample(0) = %v, want [7 8]", got)
	}
}
