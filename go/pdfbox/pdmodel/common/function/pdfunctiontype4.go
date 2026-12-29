package function

import (
	"errors"
	"fmt"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common/function/type4"
)

// type4Operators is the operator set every type 4 function runs against.
//
// Port of the static PDFunctionType4.OPERATORS.
var type4Operators = type4.NewOperators()

// PDFunctionType4 is a PostScript calculator function.
//
// Port of org.apache.pdfbox.pdmodel.common.function.PDFunctionType4.
type PDFunctionType4 struct {
	pdFunctionBase

	instructions *type4.InstructionSequence
}

var _ PDFunction = (*PDFunctionType4)(nil)

// NewPDFunctionType4 parses a calculator function out of its stream.
func NewPDFunctionType4(functionStream cos.Base) (*PDFunctionType4, error) {
	f := &PDFunctionType4{pdFunctionBase: newPDFunctionBase(functionStream, "PDFunctionType4")}
	strm := f.PDStream()
	var bytes []byte
	if strm != nil {
		var err error
		bytes, err = strm.ToByteArray()
		if err != nil {
			return nil, err
		}
	}
	// Java reads the program as ISO-8859-1, which maps each byte to the code
	// point of the same value; the tokenizer walks bytes, so the port hands it
	// the bytes as they are.
	f.instructions = type4.Parse(string(bytes))
	return f, nil
}

// Eval runs the calculator program.
func (f *PDFunctionType4) Eval(input []float32) ([]float32, error) {
	// Setup the input values
	context := type4.NewExecutionContext(type4Operators)
	for i := 0; i < len(input); i++ {
		domain := f.DomainForInput(i)
		value := clipToRange(input[i], domain.Min(), domain.Max())
		context.Push(value)
	}

	// Execute the type 4 function.
	//
	// PDFBOX-6320: the EmptyStackException and the ClassCastException a program
	// can raise become an IOException here, which every caller on the paint path
	// already handles; before that commit they went past all of them. So does
	// the IllegalStateException of the limits on the nesting, the executed
	// instructions and the stack (PDFBOX-6362). The unchecked failures upstream
	// left alone still do: `rangecheck`, a negative `sqrt`, an unknown operator
	// and a token that is not a number.
	if err := executeType4(f.instructions, context); err != nil {
		return nil, err
	}

	// Extract the output values
	numberOfOutputValues := f.NumberOfOutputParameters()
	numberOfActualOutputValues := context.Size()
	if numberOfActualOutputValues < numberOfOutputValues {
		// PDFBOX-6321: an IOException, since 1145ceb70; it was an
		// IllegalStateException, which no caller is written for.
		return nil, fmt.Errorf("The type 4 function returned %d values but the Range entry "+
			"indicates that %d values be returned.",
			numberOfActualOutputValues, numberOfOutputValues)
	}
	outputValues := make([]float32, numberOfOutputValues)
	for i := numberOfOutputValues - 1; i >= 0; i-- {
		rangeForOutput := f.RangeForOutput(i)
		outputValues[i] = context.PopReal()
		outputValues[i] = clipToRange(outputValues[i], rangeForOutput.Min(), rangeForOutput.Max())
	}

	// Return the resulting array
	return outputValues, nil
}

// executeType4 runs a calculator program and returns the three failures
// PDFBOX-6320 and PDFBOX-6362 catch -- EmptyStackException, ClassCastException
// and IllegalStateException, which the port raises as panics wrapping
// type4.ErrEmptyStack, type4.ErrWrongType and type4.ErrIllegalState -- as an
// error. Anything else is re-panicked, because the Java leaves it unchecked and
// eval's callers are not written for it.
func executeType4(instructions *type4.InstructionSequence, context *type4.ExecutionContext) (err error) {
	defer func() {
		recovered := recover()
		if recovered == nil {
			return
		}
		failure, isError := recovered.(error)
		if isError && (errors.Is(failure, type4.ErrEmptyStack) ||
			errors.Is(failure, type4.ErrWrongType) ||
			errors.Is(failure, type4.ErrIllegalState)) {
			err = failure
			return
		}
		panic(recovered)
	}()
	instructions.Execute(context)
	return nil
}
