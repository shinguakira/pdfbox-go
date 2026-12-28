// Package function holds the PDF functions, which map numbers to numbers:
// sampled, exponential, stitching and PostScript calculator.
//
// Port of org.apache.pdfbox.pdmodel.common.function.
package function

import (
	"fmt"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common"
)

// PDFunction is a function in a PDF, which maps m input numbers to n output
// numbers.
//
// Port of the abstract org.apache.pdfbox.pdmodel.common.function.PDFunction:
// an interface plus the embedded pdFunctionBase below, which is how the port
// takes every abstract class.
//
// getFunctionType, which returned the type of the function, is not ported:
// PDFBOX-6280 deprecated it and then removed it, because it violates the
// interface segregation principle and nothing used it.
type PDFunction interface {
	common.COSObjectable

	// Eval evaluates the function for the given input.
	Eval(input []float32) ([]float32, error)

	// COSDictionary returns the dictionary below this function, which is what
	// Java's getCOSObject returns; the interface above returns a cos.Base,
	// because COSObjectable does.
	COSDictionary() *cos.Dictionary

	// NumberOfOutputParameters returns how many numbers Eval returns.
	NumberOfOutputParameters() int

	// NumberOfInputParameters returns how many numbers Eval takes.
	NumberOfInputParameters() int

	// DomainForInput returns the domain of input n.
	DomainForInput(n int) *common.PDRange

	// RangeForOutput returns the range of output n.
	RangeForOutput(n int) *common.PDRange
}

// pdFunctionBase carries what every function type shares.
type pdFunctionBase struct {
	functionStream       *common.PDStream
	functionDictionary   *cos.Dictionary
	domain               *cos.Array
	rangeArray           *cos.Array
	numberOfInputValues  int
	numberOfOutputValues int

	// typeName is the simple name of the Java class this base is embedded in,
	// which COSDictionary has to name in its message, where Java asks the object
	// for getClass().getSimpleName(); a Go base cannot see the type around it.
	typeName string
}

// newPDFunctionBase is Java's protected PDFunction(COSBase) constructor, with
// the simple name of the Java class that calls it.
func newPDFunctionBase(function cos.Base, typeName string) pdFunctionBase {
	b := pdFunctionBase{numberOfInputValues: -1, numberOfOutputValues: -1, typeName: typeName}
	switch f := function.(type) {
	case *cos.Stream:
		b.functionStream = common.NewPDStream(f)
		b.functionStream.Stream().SetItem(cos.Type, cos.Function)
	case *cos.Dictionary:
		b.functionDictionary = f
	}
	return b
}

// COSObject returns what Java's getCOSObject returns: the stream where the
// function is one, and the dictionary where it is not.
//
// Java's getCOSObject is declared to return a COSDictionary, and COSStream is
// one, so a function built over a stream answers the COSStream itself. A Go
// *cos.Stream embeds a dictionary without being one, so the dictionary
// COSDictionary returns is not the stream; the callers that store this in
// another dictionary, as Java's setItem(key, COSObjectable) does, need the
// stream, or what they store has no data.
func (b *pdFunctionBase) COSObject() cos.Base {
	if b.functionStream != nil {
		return b.functionStream.Stream()
	}
	return b.COSDictionary()
}

// COSDictionary returns the dictionary below this function, which is the
// stream's where the function is a stream.
//
// PDFunctionTypeIdentity passes null to the constructor and so has neither a
// stream nor a dictionary; since PDFBOX-5660 Java's getCOSObject, which is
// final, throws UnsupportedOperationException there where it returned null and
// left the caller to throw NullPointerException. It is unchecked, so the port
// panics.
func (b *pdFunctionBase) COSDictionary() *cos.Dictionary {
	if b.functionStream != nil {
		return &b.functionStream.Stream().Dictionary
	} else if b.functionDictionary == nil {
		panic("No dictionary available in " + b.typeName)
	}
	return b.functionDictionary
}

// PDStream returns the stream below this function, or nil where it is a plain
// dictionary.
func (b *pdFunctionBase) PDStream() *common.PDStream { return b.functionStream }

// NewPDFunction creates a function from its COS object.
//
// Port of the static PDFunction.create.
func NewPDFunction(function cos.Base) (PDFunction, error) {
	if function == cos.Base(cos.Identity) {
		return NewPDFunctionTypeIdentity(nil), nil
	}

	base := function
	if object, ok := function.(*cos.Object); ok {
		base = object.Object()
	}

	// Java tests `base instanceof COSDictionary`, which a COSStream satisfies
	// because COSStream extends COSDictionary -- and a type 0 or a type 4
	// function is always a stream, one holding a sample table and the other a
	// program. A Go *cos.Stream embeds cos.Dictionary but is not one, so the
	// two cases are named here; the constructor is handed `base`, the stream
	// itself, because that is what Java's `(COSDictionary) base` still is.
	var functionDictionary *cos.Dictionary
	switch value := base.(type) {
	case *cos.Stream:
		functionDictionary = &value.Dictionary
	case *cos.Dictionary:
		functionDictionary = value
	default:
		return nil, fmt.Errorf("Error: Function must be a Dictionary, but is %s",
			simpleName(base))
	}

	functionType := functionDictionary.GetInt(cos.FunctionType)
	switch functionType {
	case 0:
		return NewPDFunctionType0(base), nil
	case 2:
		return NewPDFunctionType2(base), nil
	case 3:
		return NewPDFunctionType3(base), nil
	case 4:
		return NewPDFunctionType4(base)
	default:
		return nil, fmt.Errorf("Error: Unknown function type %d", functionType)
	}
}

// simpleName is Java's Class.getSimpleName for the message above, which names
// the COS type the caller passed.
func simpleName(base cos.Base) string {
	switch base.(type) {
	case nil:
		return "(null)"
	case *cos.Array:
		return "COSArray"
	case *cos.Name:
		return "COSName"
	case *cos.Stream:
		return "COSStream"
	case *cos.Integer:
		return "COSInteger"
	case *cos.Float:
		return "COSFloat"
	case *cos.StringObj:
		return "COSString"
	case *cos.Boolean:
		return "COSBoolean"
	case *cos.Null:
		return "COSNull"
	default:
		return fmt.Sprintf("%T", base)
	}
}

// NumberOfOutputParameters returns how many numbers the function returns.
func (b *pdFunctionBase) NumberOfOutputParameters() int {
	if b.numberOfOutputValues == -1 {
		rangeValues := b.rangeValues()
		if rangeValues == nil {
			b.numberOfOutputValues = 0
		} else {
			b.numberOfOutputValues = rangeValues.Size() / 2
		}
	}
	return b.numberOfOutputValues
}

// RangeForOutput returns the range of output n. It never returns nil: if there
// is no /Range, it is the range 0 to 0.
func (b *pdFunctionBase) RangeForOutput(n int) *common.PDRange {
	rangeValues := b.rangeValues()
	if rangeValues == nil {
		return zeroRange()
	}
	return common.NewPDRangeOfIndex(rangeValues, n)
}

// zeroRange is the range 0 to 0, which RangeForOutput and DomainForInput answer
// where the function has no array to take it from. Java builds it as
// new PDRange(new COSArray(List.of(COSInteger.ZERO, COSInteger.ZERO))); it
// takes no index, so whichever output or input was asked for, this is the one.
// It was a NullPointerException on the first read of it before PDFBOX-5660.
func zeroRange() *common.PDRange {
	return common.NewPDRangeOf(cos.NewArrayOf([]cos.Base{cos.IntegerZero, cos.IntegerZero}))
}

// SetRangeValues sets the /Range array.
func (b *pdFunctionBase) SetRangeValues(rangeValues *cos.Array) {
	b.rangeArray = rangeValues
	b.COSDictionary().SetItem(cos.Range, rangeValues)
}

// NumberOfInputParameters returns how many numbers the function takes.
func (b *pdFunctionBase) NumberOfInputParameters() int {
	if b.numberOfInputValues == -1 {
		array := b.domainValues()
		if array == nil {
			b.numberOfInputValues = 0
		} else {
			b.numberOfInputValues = array.Size() / 2
		}
	}
	return b.numberOfInputValues
}

// DomainForInput returns the domain of input n. It never returns nil: if there
// is no /Domain, it is the range 0 to 0.
func (b *pdFunctionBase) DomainForInput(n int) *common.PDRange {
	domainValues := b.domainValues()
	if domainValues == nil {
		return zeroRange()
	}
	return common.NewPDRangeOfIndex(domainValues, n)
}

// SetDomainValues sets the /Domain array.
func (b *pdFunctionBase) SetDomainValues(domainValues *cos.Array) {
	b.domain = domainValues
	b.COSDictionary().SetItem(cos.Domain, domainValues)
}

// rangeValues returns the /Range array.
//
// PDFunctionTypeIdentity overrides it to return null; Go has no dynamic
// dispatch on an embedded method, so the callers that depend on that override
// -- NumberOfOutputParameters and RangeForOutput -- are written out on the
// override too. clipToRangeAll is the third caller, and only types 2 and 3
// reach it.
func (b *pdFunctionBase) rangeValues() *cos.Array {
	if b.rangeArray == nil {
		b.rangeArray = b.COSDictionary().GetCOSArray(cos.Range)
	}
	return b.rangeArray
}

func (b *pdFunctionBase) domainValues() *cos.Array {
	if b.domain == nil {
		b.domain = b.COSDictionary().GetCOSArray(cos.Domain)
	}
	return b.domain
}

// String is Java's toString, which PDFBOX-6280 rewrote to list the fields; it
// was "FunctionType" and the type before, which needed the removed
// getFunctionType.
//
// Java concatenates the PDStream with no toString of its own, so what it
// prints is the class name and the identity hash code; the port prints the
// class name and the address, which says the same, that it is one object.
func (b *pdFunctionBase) String() string {
	functionStream := "null"
	if b.functionStream != nil {
		functionStream = fmt.Sprintf("org.apache.pdfbox.pdmodel.common.PDStream@%p",
			b.functionStream)
	}
	functionDictionary := "null"
	if b.functionDictionary != nil {
		functionDictionary = b.functionDictionary.String()
	}
	domain := "null"
	if b.domain != nil {
		domain = b.domain.String()
	}
	rangeArray := "null"
	if b.rangeArray != nil {
		rangeArray = b.rangeArray.String()
	}
	return fmt.Sprintf("PDFunction{functionStream=%s, functionDictionary=%s, domain=%s, "+
		"range=%s, numberOfInputValues=%d, numberOfOutputValues=%d}",
		functionStream, functionDictionary, domain, rangeArray,
		b.numberOfInputValues, b.numberOfOutputValues)
}

// clipToRangeAll clips every output to its range.
func (b *pdFunctionBase) clipToRangeAll(inputValues []float32) []float32 {
	rangesArray := b.rangeValues()
	if rangesArray == nil || rangesArray.IsEmpty() {
		return inputValues
	}
	rangeValues := rangesArray.ToFloatArray()
	numberOfRanges := len(rangeValues) / 2
	result := make([]float32, numberOfRanges)
	for i := 0; i < numberOfRanges; i++ {
		index := i << 1
		result[i] = clipToRange(inputValues[i], rangeValues[index], rangeValues[index+1])
	}
	return result
}

// clipToRange clips one value.
func clipToRange(x, rangeMin, rangeMax float32) float32 {
	if x < rangeMin {
		return rangeMin
	} else if x > rangeMax {
		return rangeMax
	}
	return x
}

// interpolate maps x from one interval to another.
func interpolate(x, xRangeMin, xRangeMax, yRangeMin, yRangeMax float32) float32 {
	if xRangeMax == xRangeMin {
		// PDFBOX-5593 / PR #162
		return yRangeMin
	}
	return yRangeMin + ((x - xRangeMin) * (yRangeMax - yRangeMin) / (xRangeMax - xRangeMin))
}

// PDFunctionTypeIdentity is the function that returns its input.
//
// Port of org.apache.pdfbox.pdmodel.common.function.PDFunctionTypeIdentity.
type PDFunctionTypeIdentity struct {
	pdFunctionBase
}

var _ PDFunction = (*PDFunctionTypeIdentity)(nil)

// NewPDFunctionTypeIdentity creates the identity function.
func NewPDFunctionTypeIdentity(function cos.Base) *PDFunctionTypeIdentity {
	// Java passes null to the super constructor whatever it is given, which
	// leaves the function with neither a stream nor a dictionary: its
	// COSDictionary, and everything that reads the /Domain through it, throws.
	f := &PDFunctionTypeIdentity{
		pdFunctionBase: newPDFunctionBase(nil, "PDFunctionTypeIdentity")}

	return f
}

// Eval returns the input.
func (f *PDFunctionTypeIdentity) Eval(input []float32) ([]float32, error) {
	return input, nil
}

// rangeValues returns nil, which is Java's override.
func (f *PDFunctionTypeIdentity) rangeValues() *cos.Array { return nil }

// RangeForOutput returns the range 0 to 0. Java's base method reads
// getRangeValues, which this type answers with null; the port's base method would
// read the identity function's dictionary, which it does not have.
func (f *PDFunctionTypeIdentity) RangeForOutput(n int) *common.PDRange {
	return zeroRange()
}

// NumberOfOutputParameters is 0, because rangeValues is null.
//
// Java reaches the override through dynamic dispatch from the base class; Go
// has no such dispatch on an embedded method, so the callers that depend on it
// are written out here, this one and RangeForOutput.
func (f *PDFunctionTypeIdentity) NumberOfOutputParameters() int { return 0 }

// String is Java's toString.
func (f *PDFunctionTypeIdentity) String() string { return "FunctionTypeIdentity" }
