package type4

// The distance of a bitshift is the low five bits of its count.
//
// BitwiseOperators.Bitshift writes `int1 >> Math.abs(shift)` and
// `int1 << shift`, and an int shift in Java reads only the five lowest bits of
// its distance (JLS 15.19), so `1 32 bitshift` shifts by 0 and is 1. Go's
// shifts do not mask their count: a signed value shifted by 32 or more gives 0
// to the left and its sign to the right, which is not what PDFBox answers.
//
// Java has no test of it -- TestOperators.testBitshift stops at 7 3 and 142 -3
// -- so every expected value below is PDFBox's own answer, taken by running
// the Bitshift operator through InstructionSequenceBuilder and
// ExecutionContext, which is what Type4Tester does, over the same programs.

import "testing"

func TestBitshiftDistanceIsFiveBits(t *testing.T) {
	cases := []struct {
		program string
		want    int32
	}{
		{"1 32 bitshift", 1},
		{"256 -32 bitshift", 256},
		{"1 33 bitshift", 2},
		{"-8 -33 bitshift", -4},
		{"1 31 bitshift", -2147483648},
		{"-1 -31 bitshift", -1},
		{"5 64 bitshift", 5},
		{"5 -64 bitshift", 5},
		{"5 100 bitshift", 80},
		{"8 -100 bitshift", 0},
		{"1 2147483647 bitshift", -2147483648},
		{"1 -2147483647 bitshift", 0},
		// Math.abs(Integer.MIN_VALUE) is Integer.MIN_VALUE, which is negative
		// and has no low bits set: a distance of 0
		{"1 -2147483648 bitshift", 1},
		{"-16 -2147483648 bitshift", -16},
	}
	for _, c := range cases {
		t.Run(c.program, func(t *testing.T) {
			newType4Tester(t, c.program).popInt(c.want).isEmpty()
		})
	}
}
