package type4

// PDFBOX-6362, Apache 803b88270: the limits ExecutionContext puts on a Type 4
// function. Java's TestPDFunctionType4 has the three tests that need a whole
// function, and they are in function/pdfunctiontype4_test.go. Java has no test
// of where each limit lies; the values here follow from its constants and from
// the order of its checks:
//
//   - MAX_STACK_SIZE is 1000, and instructionExecuted throws if the stack holds
//     more than that, so 1000 entries stand and 1001 do not;
//   - MAX_DEPTH is 100, and enterSequence counts the outermost sequence as the
//     first level, so a program with 99 braces nested in one another stands
//     and one with 100 does not;
//   - MAX_EXECUTIONS_PER_INSTRUCTION is 10, times the instructions of the
//     outermost sequence and of every procedure in it.

import (
	"errors"
	"strings"
	"testing"
)

// illegalStatePanic runs f and returns the error it panics with, which has to
// wrap ErrIllegalState, as Java's IllegalStateException.
func illegalStatePanic(t *testing.T, f func()) (failure error) {
	t.Helper()
	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Error("no panic, want one for an IllegalStateException")
			return
		}
		var isError bool
		failure, isError = recovered.(error)
		if !isError || !errors.Is(failure, ErrIllegalState) {
			t.Errorf("panicked with %v, want an error wrapping %v", recovered, ErrIllegalState)
		}
	}()
	f()
	return nil
}

func execute(text string) *ExecutionContext {
	context := NewExecutionContext(NewOperators())
	Parse(text).Execute(context)
	return context
}

func TestStackOfAThousandEntriesStands(t *testing.T) {
	context := execute(strings.Repeat("1 ", 1000))

	if context.Size() != 1000 {
		t.Errorf("the stack holds %d entries, want 1000", context.Size())
	}
}

func TestStackOfMoreThanAThousandEntriesIsRefused(t *testing.T) {
	failure := illegalStatePanic(t, func() { execute(strings.Repeat("1 ", 1001)) })

	if want := "stack has more than 1000 entries"; failure != nil &&
		!strings.Contains(failure.Error(), want) {
		t.Errorf("panicked with %q, want one saying %q", failure, want)
	}
}

func TestProceduresNestedToADepthOfOneHundredStand(t *testing.T) {
	context := execute(strings.Repeat("{ ", 99) + "1 " + strings.Repeat("} ", 99))

	if context.Size() != 1 || context.Pop() != int32(1) {
		t.Errorf("the stack holds %v, want the integer the innermost procedure pushed",
			context.Stack())
	}
}

func TestProceduresNestedDeeperThanOneHundredLevelsAreRefused(t *testing.T) {
	failure := illegalStatePanic(t, func() {
		execute(strings.Repeat("{ ", 100) + "1 " + strings.Repeat("} ", 100))
	})

	if want := "procedures are nested deeper than 100 levels"; failure != nil &&
		!strings.Contains(failure.Error(), want) {
		t.Errorf("panicked with %q, want one saying %q", failure, want)
	}
}

// TestDeeplyNestedProceduresAreCountedWithoutRecursion: "without recursion, as
// the nesting depth of the procedures isn't limited when parsing".
func TestDeeplyNestedProceduresAreCountedWithoutRecursion(t *testing.T) {
	const depth = 200_000
	illegalStatePanic(t, func() {
		execute(strings.Repeat("{ ", depth) + strings.Repeat("} ", depth))
	})
}

// TestExecutedInstructionsAreLimitedToTenPerInstruction: the program has two
// instructions in the outermost sequence, the procedure and `dup`, and one in
// the procedure, so it may execute 10 * 3 = 30. It leaves a copy of its
// procedure on the stack each time it runs, so it would not stop on its own.
func TestExecutedInstructionsAreLimitedToTenPerInstruction(t *testing.T) {
	failure := illegalStatePanic(t, func() { execute("{ dup } dup") })

	if want := "more than 30 instructions executed"; failure != nil &&
		!strings.Contains(failure.Error(), want) {
		t.Errorf("panicked with %q, want one saying %q", failure, want)
	}
}

func TestInstructionCountIncludesTheNestedProcedures(t *testing.T) {
	// the outermost sequence: the procedure and 3; the procedure: 1 and 2
	if got := Parse("{ 1 2 } 3").getInstructionCount(); got != 4 {
		t.Errorf("getInstructionCount = %d, want 4", got)
	}
}

// TestInstructionCountIsCountedAgainAfterAnAdd: every add resets the count,
// which Java does by setting instructionCount back to -1.
func TestInstructionCountIsCountedAgainAfterAnAdd(t *testing.T) {
	sequence := NewInstructionSequence()
	sequence.AddInteger(1)
	if got := sequence.getInstructionCount(); got != 1 {
		t.Fatalf("getInstructionCount = %d, want 1", got)
	}

	sequence.AddName("pop")
	if got := sequence.getInstructionCount(); got != 2 {
		t.Errorf("after addName, getInstructionCount = %d, want 2", got)
	}
	sequence.AddReal(0.5)
	if got := sequence.getInstructionCount(); got != 3 {
		t.Errorf("after addReal, getInstructionCount = %d, want 3", got)
	}
	sequence.AddBoolean(true)
	if got := sequence.getInstructionCount(); got != 4 {
		t.Errorf("after addBoolean, getInstructionCount = %d, want 4", got)
	}
	child := NewInstructionSequence()
	child.AddInteger(2)
	child.AddInteger(3)
	sequence.AddProc(child)
	if got := sequence.getInstructionCount(); got != 7 {
		t.Errorf("after addProc, getInstructionCount = %d, want 7", got)
	}
}
