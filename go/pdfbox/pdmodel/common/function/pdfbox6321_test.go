package function_test

// PDFBOX-6321, Apache 1145ceb70, and JAVA-BUGS.md 91.
//
// eval checks the number of values the program left against /Range. It threw
// IllegalStateException, which is unchecked and which the catch above it
// (PDFBOX-6320, PDFBOX-6362) does not reach, so a function that was short took
// the whole page down instead of the shading it belongs to. 1145ceb70 throws
// IOException instead, which is what eval declares and what every caller on the
// paint path handles.
//
// The Java suite has no test for this branch. The expected text below is the
// message in PDFunctionType4.eval, with the two counts of the program the test
// runs.

import (
	"testing"
)

// TestEvalWithTooFewOutputValuesIsAnError is the program that leaves two values
// where /Range asks for three.
func TestEvalWithTooFewOutputValuesIsAnError(t *testing.T) {
	f := createFunction(t, "{ dup }", []float32{0, 1}, []float32{0, 1, 0, 1, 0, 1})

	output, err := f.Eval([]float32{0.5})
	if err == nil {
		t.Fatalf("a program that returned too few values was accepted, output %v", output)
	}
	const want = "The type 4 function returned 2 values but the Range entry " +
		"indicates that 3 values be returned."
	if err.Error() != want {
		t.Errorf("Eval err = %q, want %q", err, want)
	}
}
