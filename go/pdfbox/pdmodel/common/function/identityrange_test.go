package function_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common/function"
)

// The identity function passes null to PDFunction's constructor, so it holds
// neither a stream nor a dictionary.
//
// Until PDFBOX-5660 (Apache 6f47d2463 and fbfe36022) PDFunction.getCOSObject,
// which is final, answered null there, and getDomainForInput failed on it with
// a NullPointerException; getRangeForOutput asked getRangeValues, which the
// identity function overrides to answer null, and answered a PDRange over no
// array, whose getMin then threw NullPointerException.
//
// Now getCOSObject throws UnsupportedOperationException where there is neither,
// and getRangeForOutput and getDomainForInput answer the range 0 to 0 where
// there is no array to take the range from. The current PDFBox, over
// PDFunction.create(COSName.IDENTITY), printed:
//
//	getRangeForOutput(0) -> COSArray{[COSInt{0}, COSInt{0}]}
//	getRangeForOutput(0).getMin -> 0.0
//	getRangeForOutput(3).getMax -> 0.0
//	getDomainForInput(0) threw java.lang.UnsupportedOperationException: No dictionary available in PDFunctionTypeIdentity
//	getNumberOfInputParameters threw java.lang.UnsupportedOperationException: No dictionary available in PDFunctionTypeIdentity
//	getNumberOfOutputParameters -> 0
//	getCOSObject threw java.lang.UnsupportedOperationException: No dictionary available in PDFunctionTypeIdentity
//	setDomainValues threw java.lang.UnsupportedOperationException: No dictionary available in PDFunctionTypeIdentity

func newIdentity(t *testing.T) function.PDFunction {
	t.Helper()
	identity, err := function.NewPDFunction(cos.Identity)
	if err != nil {
		t.Fatalf("NewPDFunction(Identity): %v", err)
	}
	return identity
}

// panicMessage runs call and returns what it panicked with, as text, and
// whether it panicked at all.
func panicMessage(call func()) (message string, panicked bool) {
	defer func() {
		if recovered := recover(); recovered != nil {
			message, panicked = fmt.Sprint(recovered), true
		}
	}()
	call()
	return "", false
}

func TestIdentityRangeForOutputIsZeroToZero(t *testing.T) {
	identity := newIdentity(t)

	// The range takes no index, so every output has the same one.
	for _, n := range []int{0, 3} {
		r := identity.RangeForOutput(n)
		if r == nil {
			t.Fatalf("RangeForOutput(%d) = nil, want the range 0 to 0", n)
		}
		if r.Min() != 0 || r.Max() != 0 {
			t.Errorf("RangeForOutput(%d) = %v to %v, want 0 to 0", n, r.Min(), r.Max())
		}
		array, _ := r.COSObject().(*cos.Array)
		if array == nil || array.Size() != 2 {
			t.Errorf("RangeForOutput(%d) is over %v, want an array of the two entries 0 and 0",
				n, r.COSObject())
		}
	}
}

func TestIdentityHasNoOutputParameters(t *testing.T) {
	if got := newIdentity(t).NumberOfOutputParameters(); got != 0 {
		t.Errorf("NumberOfOutputParameters() = %d, want 0", got)
	}
}

func TestIdentityEvalReturnsItsInput(t *testing.T) {
	result, err := newIdentity(t).Eval([]float32{0.25, 0.75})
	if err != nil {
		t.Fatalf("Eval: %v", err)
	}
	if len(result) != 2 || result[0] != 0.25 || result[1] != 0.75 {
		t.Errorf("Eval = %v, want [0.25 0.75]", result)
	}
}

// TestIdentityHasNoDictionary: everything that reads the dictionary the
// function does not have throws UnsupportedOperationException, which is
// unchecked, so the port panics.
func TestIdentityHasNoDictionary(t *testing.T) {
	identity := newIdentity(t)
	const want = "No dictionary available in PDFunctionTypeIdentity"

	for name, call := range map[string]func(){
		"DomainForInput":          func() { identity.DomainForInput(0) },
		"NumberOfInputParameters": func() { identity.NumberOfInputParameters() },
		"COSObject":               func() { identity.COSObject() },
		"COSDictionary":           func() { identity.COSDictionary() },
		"SetDomainValues": func() {
			function.NewPDFunctionTypeIdentity(nil).SetDomainValues(cos.ArrayOfFloats([]float32{0, 1}))
		},
	} {
		message, panicked := panicMessage(call)
		if !panicked {
			t.Errorf("%s did not panic; Java throws UnsupportedOperationException", name)
		} else if !strings.Contains(message, want) {
			t.Errorf("%s panicked with %q, want one saying %q", name, message, want)
		}
	}
}
