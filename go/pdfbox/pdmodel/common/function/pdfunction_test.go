package function_test

// Tests of what PDFunction does for every type of function.
//
// Java has none of them. The behaviour is that of the current PDFunction.java,
// of PDFBOX-5660 (Apache 004efeff4, 6f47d2463, fbfe36022) and PDFBOX-6280
// (f215ccbd4, e9f7809a5, 8f1bffbac), and each expected value below follows from
// that code. Where a value is a result and not an echo of the code, it was
// checked by running the current PDFBox over the same function; that is said
// at the test.

import (
	"strings"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common/function"
)

// newExponentialDictionary is a type 2 function over the domain 0 to 1, with
// /Domain and /Range left out where the arrays are nil.
func newExponentialDictionary(domain, rangeValues *cos.Array) *cos.Dictionary {
	dictionary := cos.NewDictionary()
	dictionary.SetInt(cos.FunctionType, 2)
	dictionary.SetItem(cos.C0, cos.ArrayOfFloats([]float32{0}))
	dictionary.SetItem(cos.C1, cos.ArrayOfFloats([]float32{1}))
	dictionary.SetFloat(cos.N, 1)
	if domain != nil {
		dictionary.SetItem(cos.Domain, domain)
	}
	if rangeValues != nil {
		dictionary.SetItem(cos.Range, rangeValues)
	}
	return dictionary
}

// TestCOSObjectOfAFunctionOverAStreamIsTheStream: getCOSObject returns the
// COSStream of a function that was made from one, which is a COSDictionary
// because COSStream extends it. A *cos.Stream is not a *cos.Dictionary, and the
// port answered the dictionary the stream embeds, so what the callers stored
// with SetItem had lost the stream's data.
func TestCOSObjectOfAFunctionOverAStreamIsTheStream(t *testing.T) {
	stream := newFunctionStream(t, 4, "{ add }", []float32{-1, 1, -1, 1}, []float32{-1, 1})
	f, err := function.NewPDFunction(stream)
	if err != nil {
		t.Fatalf("NewPDFunction: %v", err)
	}

	got, isStream := f.COSObject().(*cos.Stream)
	if !isStream {
		t.Fatalf("COSObject() is a %T, want the *cos.Stream the function was made from",
			f.COSObject())
	}
	if got != stream {
		t.Error("COSObject() is another stream than the one the function was made from")
	}
	if f.COSDictionary() != &stream.Dictionary {
		t.Error("COSDictionary() is not the dictionary of that stream")
	}
}

func TestCOSObjectOfAFunctionOverADictionaryIsTheDictionary(t *testing.T) {
	dictionary := newExponentialDictionary(cos.ArrayOfFloats([]float32{0, 1}), nil)
	f, err := function.NewPDFunction(dictionary)
	if err != nil {
		t.Fatalf("NewPDFunction: %v", err)
	}

	if got, _ := f.COSObject().(*cos.Dictionary); got != dictionary {
		t.Errorf("COSObject() = %v, want the dictionary the function was made from", f.COSObject())
	}
}

// TestFunctionWithoutDomainTakesNoInputParameters: the current PDFBox answered
// 0 for getNumberOfInputParameters, and a PDRange over [0 0] for any input to
// getDomainForInput, of a type 2 function with no /Domain.
func TestFunctionWithoutDomainTakesNoInputParameters(t *testing.T) {
	f, err := function.NewPDFunction(newExponentialDictionary(nil, nil))
	if err != nil {
		t.Fatalf("NewPDFunction: %v", err)
	}

	if got := f.NumberOfInputParameters(); got != 0 {
		t.Errorf("NumberOfInputParameters() = %d, want 0", got)
	}
	domain := f.DomainForInput(2)
	if domain == nil {
		t.Fatal("DomainForInput(2) = nil, want the range 0 to 0")
	}
	if domain.Min() != 0 || domain.Max() != 0 {
		t.Errorf("DomainForInput(2) = %v to %v, want 0 to 0", domain.Min(), domain.Max())
	}
}

// TestFunctionWithoutRangeHasNoOutputParameters is the same for /Range.
func TestFunctionWithoutRangeHasNoOutputParameters(t *testing.T) {
	f, err := function.NewPDFunction(newExponentialDictionary(nil, nil))
	if err != nil {
		t.Fatalf("NewPDFunction: %v", err)
	}

	if got := f.NumberOfOutputParameters(); got != 0 {
		t.Errorf("NumberOfOutputParameters() = %d, want 0", got)
	}
	output := f.RangeForOutput(5)
	if output == nil {
		t.Fatal("RangeForOutput(5) = nil, want the range 0 to 0")
	}
	if output.Min() != 0 || output.Max() != 0 {
		t.Errorf("RangeForOutput(5) = %v to %v, want 0 to 0", output.Min(), output.Max())
	}
}

// TestFunctionWithDomainAndRangeTakesThemFromTheArrays: where the arrays are
// there, the range is the one at the index.
func TestFunctionWithDomainAndRangeTakesThemFromTheArrays(t *testing.T) {
	f, err := function.NewPDFunction(newExponentialDictionary(
		cos.ArrayOfFloats([]float32{0, 1, 2, 3}), cos.ArrayOfFloats([]float32{4, 5, 6, 7})))
	if err != nil {
		t.Fatalf("NewPDFunction: %v", err)
	}

	if got := f.NumberOfInputParameters(); got != 2 {
		t.Errorf("NumberOfInputParameters() = %d, want 2", got)
	}
	if got := f.NumberOfOutputParameters(); got != 2 {
		t.Errorf("NumberOfOutputParameters() = %d, want 2", got)
	}
	if d := f.DomainForInput(1); d.Min() != 2 || d.Max() != 3 {
		t.Errorf("DomainForInput(1) = %v to %v, want 2 to 3", d.Min(), d.Max())
	}
	if r := f.RangeForOutput(1); r.Min() != 6 || r.Max() != 7 {
		t.Errorf("RangeForOutput(1) = %v to %v, want 6 to 7", r.Min(), r.Max())
	}
}

// TestType4WithoutDomainClipsItsInputToZero: with no /Domain the domain of every
// input is [0 0], where the function threw NullPointerException before
// PDFBOX-5660. The current PDFBox answered [1.0] for { 1 add } over the input
// 0.7 with a /Range of [0 5], that is 0 + 1.
func TestType4WithoutDomainClipsItsInputToZero(t *testing.T) {
	stream := newFunctionStream(t, 4, "{ 1 add }", []float32{0, 1}, []float32{0, 5})
	stream.RemoveItem(cos.Domain)
	f, err := function.NewPDFunction(stream)
	if err != nil {
		t.Fatalf("NewPDFunction: %v", err)
	}

	result, err := f.Eval([]float32{0.7})
	if err != nil {
		t.Fatalf("Eval: %v", err)
	}
	if len(result) != 1 || result[0] != 1 {
		t.Errorf("Eval(0.7) = %v, want [1]", result)
	}
}

// TestStringOfAFunctionOverAStreamListsTheFields: PDFunction.toString lists the
// fields since PDFBOX-6280, where it was "FunctionType" and the type. The
// PDStream has no toString of its own, so Java prints its class name and
// identity hash code, which the port can only match in the class name; the
// rest is the field values as they stand. Run over { 1 add }, the current
// PDFBox printed, before and after one eval:
//
//	PDFunction{functionStream=org.apache.pdfbox.pdmodel.common.PDStream@5b1d2887, functionDictionary=null, domain=null, range=null, numberOfInputValues=-1, numberOfOutputValues=-1}
//	PDFunction{functionStream=org.apache.pdfbox.pdmodel.common.PDStream@5b1d2887, functionDictionary=null, domain=COSArray{[COSFloat{0.0}, COSFloat{1.0}]}, range=COSArray{[COSFloat{0.0}, COSFloat{5.0}]}, numberOfInputValues=-1, numberOfOutputValues=1}
func TestStringOfAFunctionOverAStreamListsTheFields(t *testing.T) {
	stream := newFunctionStream(t, 4, "{ 1 add }", []float32{0, 1}, []float32{0, 5})
	f, err := function.NewPDFunction(stream)
	if err != nil {
		t.Fatalf("NewPDFunction: %v", err)
	}
	stringer, isStringer := f.(interface{ String() string })
	if !isStringer {
		t.Fatalf("%T has no String method", f)
	}

	const head = "PDFunction{functionStream=org.apache.pdfbox.pdmodel.common.PDStream@"
	const fresh = ", functionDictionary=null, domain=null, range=null, " +
		"numberOfInputValues=-1, numberOfOutputValues=-1}"
	if got := stringer.String(); !strings.HasPrefix(got, head) || !strings.HasSuffix(got, fresh) {
		t.Errorf("String() = %q, want it to start with %q and end with %q", got, head, fresh)
	}

	if _, err := f.Eval([]float32{0.5}); err != nil {
		t.Fatalf("Eval: %v", err)
	}
	got := stringer.String()
	if strings.Contains(got, "domain=null") || strings.Contains(got, "range=null") {
		t.Errorf("String() after Eval = %q, want the domain and the range it read", got)
	}
	if want := "numberOfInputValues=-1, numberOfOutputValues=1}"; !strings.HasSuffix(got, want) {
		t.Errorf("String() after Eval = %q, want it to end with %q", got, want)
	}
}

// TestStringOfAFunctionOverADictionaryNamesTheDictionary: the dictionary is
// listed where the function has no stream, and the stream is null.
func TestStringOfAFunctionOverADictionaryNamesTheDictionary(t *testing.T) {
	stitching := cos.NewDictionary()
	stitching.SetInt(cos.FunctionType, 3)
	stitching.SetItem(cos.Domain, cos.ArrayOfFloats([]float32{0, 1}))
	stitching.SetItem(cos.Functions, cos.NewArrayOf([]cos.Base{
		newExponentialDictionary(cos.ArrayOfFloats([]float32{0, 1}), nil)}))
	stitching.SetItem(cos.Bounds, cos.NewArray())
	stitching.SetItem(cos.Encode, cos.ArrayOfFloats([]float32{0, 1}))
	f, err := function.NewPDFunction(stitching)
	if err != nil {
		t.Fatalf("NewPDFunction: %v", err)
	}
	stringer, isStringer := f.(interface{ String() string })
	if !isStringer {
		t.Fatalf("%T has no String method", f)
	}

	got := stringer.String()
	if want := "PDFunction{functionStream=null, functionDictionary="; !strings.HasPrefix(got, want) {
		t.Errorf("String() = %q, want it to start with %q", got, want)
	}
	if want := ", domain=null, range=null, numberOfInputValues=-1, numberOfOutputValues=-1}"; !strings.HasSuffix(got, want) {
		t.Errorf("String() = %q, want it to end with %q", got, want)
	}
}
