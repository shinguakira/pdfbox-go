package type4

import "fmt"

// The boolean and bitwise operators of the calculator language.
//
// Port of org.apache.pdfbox.pdmodel.common.function.type4.BitwiseOperators.

// logicalOperator is Java's AbstractLogicalOperator, which reads two operands
// and applies one rule to booleans and another to integers.
type logicalOperator struct {
	logic binaryLogic
}

// binaryLogic is the pair of abstract methods AbstractLogicalOperator declares.
type binaryLogic interface {
	applyForBoolean(bool1, bool2 bool) bool
	applyForInteger(int1, int2 int32) int32
}

func (o logicalOperator) Execute(context *ExecutionContext) {
	op2 := context.Pop()
	op1 := context.Pop()
	bool1, isBool1 := op1.(bool)
	bool2, isBool2 := op2.(bool)
	if isBool1 && isBool2 {
		context.Push(o.logic.applyForBoolean(bool1, bool2))
		return
	}
	int1, isInt1 := op1.(int32)
	int2, isInt2 := op2.(int32)
	if isInt1 && isInt2 {
		context.Push(o.logic.applyForInteger(int1, int2))
		return
	}
	// Java throws ClassCastException, which is unchecked.
	panic(fmt.Errorf("type4: %w: Operands must be bool/bool or int/int", ErrWrongType))
}

type andLogic struct{}

func (andLogic) applyForBoolean(bool1, bool2 bool) bool { return bool1 && bool2 }
func (andLogic) applyForInteger(int1, int2 int32) int32 { return int1 & int2 }

type orLogic struct{}

func (orLogic) applyForBoolean(bool1, bool2 bool) bool { return bool1 || bool2 }
func (orLogic) applyForInteger(int1, int2 int32) int32 { return int1 | int2 }

type xorLogic struct{}

func (xorLogic) applyForBoolean(bool1, bool2 bool) bool { return bool1 != bool2 }
func (xorLogic) applyForInteger(int1, int2 int32) int32 { return int1 ^ int2 }

type bitshiftOperator struct{}

func (bitshiftOperator) Execute(context *ExecutionContext) {
	// Java casts both operands to Integer, which throws ClassCastException for
	// anything else; PopInt raises ErrWrongType, which eval takes.
	shift := context.PopInt()
	int1 := context.PopInt()
	if shift < 0 {
		// Java's >> is arithmetic, and Go's is too for a signed left operand.
		// Java also reads only the low five bits of the distance, and Go does
		// not, so the distance is masked: `1 32 bitshift` is 1. Math.abs of
		// Integer.MIN_VALUE is Integer.MIN_VALUE, and -shift wraps to it as well,
		// which is a distance of 0.
		context.Push(int1 >> (uint32(-shift) & 31))
	} else {
		context.Push(int1 << (uint32(shift) & 31))
	}
}

type falseOperator struct{}

func (falseOperator) Execute(context *ExecutionContext) { context.Push(false) }

type trueOperator struct{}

func (trueOperator) Execute(context *ExecutionContext) { context.Push(true) }

type notOperator struct{}

func (notOperator) Execute(context *ExecutionContext) {
	op1 := context.Pop()
	switch v := op1.(type) {
	case bool:
		context.Push(!v)
	case int32:
		// Java writes ~int1 here since PDFBOX-6331, the bitwise complement
		// PostScript's `not` is defined as: PDF 32000-1:2008 table 42, and the
		// PostScript Language Reference before it. It wrote -int1 before, which
		// is the arithmetic negation.
		context.Push(^v)
	default:
		// Java throws ClassCastException, which is unchecked.
		panic(fmt.Errorf("type4: %w: Operand must be bool or int", ErrWrongType))
	}
}
