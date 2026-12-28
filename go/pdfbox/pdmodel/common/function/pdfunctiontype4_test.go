package function_test

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/filter"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common/function"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common/function/type4"
)

// Port of
// pdfbox/src/test/java/org/apache/pdfbox/pdmodel/common/function/TestPDFunctionType4.java.

func createFunction(t *testing.T, program string, domain, rangeValues []float32) *function.PDFunctionType4 {
	t.Helper()
	stream := cos.NewStream(filter.Provider{})
	stream.SetInt(cos.FunctionType, 4)
	stream.SetItem(cos.Domain, cos.ArrayOfFloats(domain))
	stream.SetItem(cos.Range, cos.ArrayOfFloats(rangeValues))
	out, err := stream.CreateWriter()
	if err != nil {
		t.Fatalf("CreateWriter: %v", err)
	}
	if _, err := out.Write([]byte(program)); err != nil {
		t.Fatalf("writing the program: %v", err)
	}
	if err := out.Close(); err != nil {
		t.Fatalf("closing the stream: %v", err)
	}
	f, err := function.NewPDFunctionType4(stream)
	if err != nil {
		t.Fatalf("NewPDFunctionType4: %v", err)
	}
	return f
}

func TestFunctionSimple(t *testing.T) {
	functionText := "{ add }"
	// Simply adds the two arguments and returns the result
	f := createFunction(t, functionText,
		[]float32{-1.0, 1.0, -1.0, 1.0},
		[]float32{-1.0, 1.0})

	output := mustEval(t, f, []float32{0.8, 0.1})
	if len(output) != 1 {
		t.Fatalf("got %d outputs, want 1", len(output))
	}
	if math.Abs(float64(output[0])-0.9) > 0.0001 {
		t.Errorf("output = %v, want 0.9", output[0])
	}

	output = mustEval(t, f, []float32{0.8, 0.3}) // results in 1.1f being outside Range
	if len(output) != 1 {
		t.Fatalf("got %d outputs, want 1", len(output))
	}
	if output[0] != 1 {
		t.Errorf("output = %v, want 1", output[0])
	}

	output = mustEval(t, f, []float32{0.8, 1.2}) // input argument outside Dimension
	if len(output) != 1 {
		t.Fatalf("got %d outputs, want 1", len(output))
	}
	if output[0] != 1 {
		t.Errorf("output = %v, want 1", output[0])
	}
}

func TestFunctionArgumentOrder(t *testing.T) {
	functionText := "{ pop }"
	// pops an argument (2nd) and returns the next argument (1st)
	f := createFunction(t, functionText,
		[]float32{-1.0, 1.0, -1.0, 1.0},
		[]float32{-1.0, 1.0})

	output := mustEval(t, f, []float32{-0.7, 0.0})
	if len(output) != 1 {
		t.Fatalf("got %d outputs, want 1", len(output))
	}
	if math.Abs(float64(output[0])+0.7) > 0.0001 {
		t.Errorf("output = %v, want -0.7", output[0])
	}
}

func mustEval(t *testing.T, f function.PDFunction, input []float32) []float32 {
	t.Helper()
	output, err := f.Eval(input)
	if err != nil {
		t.Fatalf("Eval(%v): %v", input, err)
	}
	return output
}

// The three tests below are TestPDFunctionType4.testCopyChain,
// testSelfDuplicatingProcedure and testProcedureTree, which PDFBOX-6362
// (Apache 803b88270) added with the limits on the stack, on the executed
// instructions and on the nesting depth of a Type 4 function. Each program
// would run without end, or build a stack without end, before it; Java answers
// each with an IllegalStateException that eval wraps in an IOException, and the
// port with an error that wraps type4.ErrIllegalState.

func assertEvalFails(t *testing.T, f *function.PDFunctionType4) {
	t.Helper()
	output, err := f.Eval([]float32{0.5})
	if err == nil {
		t.Fatalf("Eval returned %v, want an error", output)
	}
	if !errors.Is(err, type4.ErrIllegalState) {
		t.Errorf("Eval err = %v, want one wrapping %v", err, type4.ErrIllegalState)
	}
}

// TestCopyChain: each "copy" doubles the stack, so that a short function would
// build a huge stack.
func TestCopyChain(t *testing.T) {
	var functionText strings.Builder
	functionText.WriteString("{ 1")
	for i := 0; i < 20; i++ {
		functionText.WriteString(" " + strconv.Itoa(1<<i) + " copy")
	}
	functionText.WriteString(" }")
	f := createFunction(t, functionText.String(), []float32{0, 1}, []float32{0, 1})

	assertEvalFails(t, f)
}

// TestSelfDuplicatingProcedure: a procedure that leaves a copy of itself on the
// stack is executed again and again.
func TestSelfDuplicatingProcedure(t *testing.T) {
	f := createFunction(t, "{ { dup } dup }", []float32{0, 1}, []float32{0, 1})

	assertEvalFails(t, f)
}

// TestProcedureTree: a procedure on the stack that calls itself twice for each
// level, 2^30 calls in total. Java's @Timeout is 60 seconds on a separate
// thread.
func TestProcedureTree(t *testing.T) {
	// stack before each call: procedure, level
	procedure := "{ dup 0 gt { 1 sub 2 copy 1 index true exch if " +
		"1 index true exch if } { pop pop } ifelse }"
	f := createFunction(t, "{ "+procedure+" 30 1 index true exch if }",
		[]float32{0, 1}, []float32{0, 1})

	finished := make(chan struct{})
	go func() {
		defer close(finished)
		assertEvalFails(t, f)
	}()
	select {
	case <-finished:
	case <-time.After(60 * time.Second):
		t.Fatal("Eval did not finish within 60 seconds")
	}
}
