package type4

import "errors"

// The three Java exceptions PDFunctionType4.eval turns into an IOException:
// EmptyStackException, which java.util.Stack's pop and peek throw, and
// ClassCastException, which the casts the operators make on their operands
// throw, since PDFBOX-6320; and IllegalStateException, which the limits of
// ExecutionContext throw, since PDFBOX-6362. The port panics with errors
// wrapping these where the Java throws them, so that Eval can tell them from the
// unchecked failures it still lets through -- the IllegalArgumentException of
// `rangecheck` and of a negative `sqrt`, the UnsupportedOperationException of an
// unknown operator, the NumberFormatException of a token that is not a number,
// and the IllegalStateException of too few output values, which is thrown
// outside the try.
var (
	// ErrEmptyStack stands for Java's EmptyStackException.
	ErrEmptyStack = errors.New("empty stack")
	// ErrWrongType stands for Java's ClassCastException.
	ErrWrongType = errors.New("wrong type")
	// ErrIllegalState stands for Java's IllegalStateException, which
	// ExecutionContext throws where a function nests its procedures too deep,
	// executes too many instructions or builds too large a stack.
	ErrIllegalState = errors.New("illegal state")
)
