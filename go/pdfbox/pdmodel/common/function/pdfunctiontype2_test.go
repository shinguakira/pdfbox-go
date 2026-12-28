package function_test

// Java has no test of PDFunctionType2. The values below follow from the code of
// its constructor and eval:
//
//	exponent = getCOSObject().getFloat(COSName.N);
//	float xToN = (float) Math.pow(input[0], exponent);
//	result[j] = c0j + xToN * (c1j - c0j);
//
// getFloat(COSName) is getFloat(key, -1), so a function without /N has the
// exponent -1. The current PDFBox, over a function with /C0 [0], /C1 [1], no
// /Range and no /N, printed N: -1.0 and answered [2.0] for 0.5, [4.0] for 0.25
// and [Infinity] for 0.

import (
	"math"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common/function"
)

func newType2(exponent *float32) *function.PDFunctionType2 {
	dictionary := cos.NewDictionary()
	dictionary.SetInt(cos.FunctionType, 2)
	dictionary.SetItem(cos.Domain, cos.ArrayOfFloats([]float32{0, 1}))
	dictionary.SetItem(cos.C0, cos.ArrayOfFloats([]float32{0}))
	dictionary.SetItem(cos.C1, cos.ArrayOfFloats([]float32{1}))
	if exponent != nil {
		dictionary.SetFloat(cos.N, *exponent)
	}
	return function.NewPDFunctionType2(dictionary)
}

func TestExponentOfAFunctionWithoutNIsMinusOne(t *testing.T) {
	f := newType2(nil)

	if got := f.N(); got != -1 {
		t.Errorf("N() = %v, want -1", got)
	}
	for _, test := range []struct {
		input float32
		want  float32
	}{
		{0.5, 2},
		{0.25, 4},
		{0, float32(math.Inf(1))},
	} {
		result, err := f.Eval([]float32{test.input})
		if err != nil {
			t.Fatalf("Eval(%v): %v", test.input, err)
		}
		if len(result) != 1 || result[0] != test.want {
			t.Errorf("Eval(%v) = %v, want [%v]", test.input, result, test.want)
		}
	}
}

// TestExponentOfAFunctionWithNIsN: with /N the exponent is what it says, which
// the default does not change.
func TestExponentOfAFunctionWithNIsN(t *testing.T) {
	two := float32(2)
	f := newType2(&two)

	if got := f.N(); got != 2 {
		t.Errorf("N() = %v, want 2", got)
	}
	result, err := f.Eval([]float32{0.5})
	if err != nil {
		t.Fatalf("Eval: %v", err)
	}
	if len(result) != 1 || result[0] != 0.25 {
		t.Errorf("Eval(0.5) = %v, want [0.25]", result)
	}
}

// TestExponentOfZeroIsKept: a /N of 0 is a value and not a missing one, so it is
// not replaced by the default; the result is 1 whatever the input, as x to the
// power 0 is.
func TestExponentOfZeroIsKept(t *testing.T) {
	zero := float32(0)
	f := newType2(&zero)

	if got := f.N(); got != 0 {
		t.Errorf("N() = %v, want 0", got)
	}
	result, err := f.Eval([]float32{0.5})
	if err != nil {
		t.Fatalf("Eval: %v", err)
	}
	if len(result) != 1 || result[0] != 1 {
		t.Errorf("Eval(0.5) = %v, want [1]", result)
	}
}
