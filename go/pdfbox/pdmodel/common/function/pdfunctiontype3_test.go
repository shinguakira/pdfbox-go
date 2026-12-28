package function_test

// Java has no test of PDFunctionType3. PDFBOX-6332 (Apache b559b9b26) made eval
// refuse a /Bounds that is not shorter than /Functions, and PDFBOX-6333
// (2fa008e82) made it refuse a function whose /Encode has no range for the
// partition it picked; before them the first was an index out of range that no
// caller expects, and the second a NullPointerException. The messages and the
// order of the checks are those of the code:
//
//	if (encRange == null) throw new IOException("Encoding range is missing for index 0");
//
//	if (boundsSize >= functionsArray.length)
//	    throw new IOException("Type 3 function has " + boundsSize + " bounds for " + functionsArray.length + " functions");
//
//	if (encRange == null) throw new IOException("Encoding range is missing for index " + i);
//
// and the results are those the current PDFBox printed over the same functions:
// every function stitched below is a type 2 function over [0 1] from 0 to 1,
// which is the identity there, so the result is the encoded input.

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common/function"
)

// newStitching is a type 3 function over the domain 0 to 1 that stitches count
// copies of the identity on 0 to 1. /Bounds and /Encode are left out unless
// withBounds and withEncode say they are there, which is not the same as being
// empty.
func newStitching(count int, bounds, encode []float32, withBounds, withEncode bool) *function.PDFunctionType3 {
	identity := cos.NewDictionary()
	identity.SetInt(cos.FunctionType, 2)
	identity.SetItem(cos.Domain, cos.ArrayOfFloats([]float32{0, 1}))
	identity.SetItem(cos.C0, cos.ArrayOfFloats([]float32{0}))
	identity.SetItem(cos.C1, cos.ArrayOfFloats([]float32{1}))
	identity.SetFloat(cos.N, 1)

	functions := cos.NewArray()
	for i := 0; i < count; i++ {
		functions.Add(identity)
	}
	dictionary := cos.NewDictionary()
	dictionary.SetInt(cos.FunctionType, 3)
	dictionary.SetItem(cos.Domain, cos.ArrayOfFloats([]float32{0, 1}))
	dictionary.SetItem(cos.Functions, functions)
	if withBounds {
		dictionary.SetItem(cos.Bounds, cos.ArrayOfFloats(bounds))
	}
	if withEncode {
		dictionary.SetItem(cos.Encode, cos.ArrayOfFloats(encode))
	}
	return function.NewPDFunctionType3(dictionary)
}

func evalStitching(t *testing.T, f *function.PDFunctionType3, x float32) ([]float32, string) {
	t.Helper()
	result, err := f.Eval([]float32{x})
	if err != nil {
		return nil, err.Error()
	}
	return result, ""
}

func TestStitchingWithAsManyBoundsAsFunctionsIsRefused(t *testing.T) {
	for _, test := range []struct {
		name      string
		functions int
		bounds    []float32
		want      string
	}{
		{"two bounds for two functions", 2, []float32{0.3, 0.6},
			"Type 3 function has 2 bounds for 2 functions"},
		{"two equal bounds for two functions", 2, []float32{0.5, 0.5},
			"Type 3 function has 2 bounds for 2 functions"},
		{"three bounds for three functions", 3, []float32{0.3, 0.6, 0.9},
			"Type 3 function has 3 bounds for 3 functions"},
		{"more bounds than functions", 2, []float32{0.2, 0.4, 0.6},
			"Type 3 function has 3 bounds for 2 functions"},
		{"no function and no bound", 0, nil,
			"Type 3 function has 0 bounds for 0 functions"},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := newStitching(test.functions, test.bounds, []float32{0, 1, 0, 1, 0, 1}, true, true)

			result, message := evalStitching(t, f, 0.25)
			if message != test.want {
				t.Errorf("Eval(0.25) = %v, error %q, want the error %q", result, message, test.want)
			}
		})
	}
}

func TestStitchingWithOneBoundFewerThanFunctionsWorks(t *testing.T) {
	f := newStitching(2, []float32{0.5}, []float32{0, 1, 0, 1}, true, true)

	for _, test := range []struct{ input, want float32 }{
		{0.25, 0.5},   // the first half, encoded from 0 to 0.5 onto 0 to 1
		{0.75, 0.5},   // the second half, from 0.5 to 1 onto 0 to 1
		{0.5, 0},      // the bound itself belongs to the second partition
		{1, 1},        // and the end of the domain to the last
		{0, 0},        // the start of the domain to the first
		{0.125, 0.25}, // one eighth is a quarter of the way through the first half
	} {
		result, message := evalStitching(t, f, test.input)
		if message != "" {
			t.Errorf("Eval(%v): %v", test.input, message)
		} else if len(result) != 1 || result[0] != test.want {
			t.Errorf("Eval(%v) = %v, want [%v]", test.input, result, test.want)
		}
	}
}

func TestStitchingOfOneFunctionNeedsAnEncodeRange(t *testing.T) {
	const want = "Encoding range is missing for index 0"

	for _, test := range []struct {
		name       string
		encode     []float32
		withEncode bool
	}{
		{"no /Encode", nil, false},
		{"/Encode of one entry", []float32{0}, true},
		{"/Encode with no entry", nil, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := newStitching(1, nil, test.encode, false, test.withEncode)

			result, message := evalStitching(t, f, 0.25)
			if message != want {
				t.Errorf("Eval(0.25) = %v, error %q, want the error %q", result, message, want)
			}
		})
	}
}

func TestStitchingOfOneFunctionWithAnEncodeRangeWorks(t *testing.T) {
	f := newStitching(1, nil, []float32{0, 1}, false, true)

	result, message := evalStitching(t, f, 0.25)
	if message != "" {
		t.Fatalf("Eval(0.25): %v", message)
	}
	if len(result) != 1 || result[0] != 0.25 {
		t.Errorf("Eval(0.25) = %v, want [0.25]", result)
	}
}

// TestStitchingNeedsAnEncodeRangeForThePartitionItPicks: an /Encode that is
// missing, or too short, fails only where the input falls into a partition
// without a range, and the message says which one.
func TestStitchingNeedsAnEncodeRangeForThePartitionItPicks(t *testing.T) {
	for _, test := range []struct {
		name       string
		encode     []float32
		withEncode bool
		input      float32
		want       string // the error, or "" for a result of [0.5]
	}{
		{"no /Encode, first partition", nil, false, 0.25, "Encoding range is missing for index 0"},
		{"no /Encode, second partition", nil, false, 0.75, "Encoding range is missing for index 1"},
		{"/Encode of three, first partition", []float32{0, 1, 0}, true, 0.25, ""},
		{"/Encode of three, second partition", []float32{0, 1, 0}, true, 0.75,
			"Encoding range is missing for index 1"},
		{"/Encode of four, second partition", []float32{0, 1, 0, 1}, true, 0.75, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := newStitching(2, []float32{0.5}, test.encode, true, test.withEncode)

			result, message := evalStitching(t, f, test.input)
			if message != test.want {
				t.Fatalf("Eval(%v) = %v, error %q, want the error %q",
					test.input, result, message, test.want)
			}
			if test.want == "" && (len(result) != 1 || result[0] != 0.5) {
				t.Errorf("Eval(%v) = %v, want [0.5]", test.input, result)
			}
		})
	}
}

// TestStitchingWithoutDomainClipsItsInputToZero: with no /Domain the domain of
// the input is [0 0] and the encoding of it is the start of the encode range;
// the current PDFBox answered [0.0] for one function and the /Encode [0 1] over
// the input 0.5.
func TestStitchingWithoutDomainClipsItsInputToZero(t *testing.T) {
	f := newStitching(1, nil, []float32{0, 1}, false, true)
	f.COSDictionary().RemoveItem(cos.Domain)

	result, message := evalStitching(t, f, 0.5)
	if message != "" {
		t.Fatalf("Eval(0.5): %v", message)
	}
	if len(result) != 1 || result[0] != 0 {
		t.Errorf("Eval(0.5) = %v, want [0]", result)
	}
}
