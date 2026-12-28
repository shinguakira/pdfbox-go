package type4

// PDFBOX-6331, Apache 47d20cb71 and 78b2bdb16, and JAVA-BUGS.md 93.
//
// The operands of eq, ne, ge, gt, le and lt arrive as Number, which in a type 4
// program is an Integer or a Float, and every comparison narrowed both to
// float. A float carries 24 bits of mantissa, so two ints that differ above
// 16,777,216 compared equal and the ordering operators answered on the rounded
// values. Upstream moved Eq to Double.compare and Ge, Gt and Le to
// doubleValue() in 47d20cb71, and Lt in 78b2bdb16, which says it was forgotten
// in the first.
//
// 16777216 is 2^24 and 16777217 is the first integer a float cannot hold; the
// expected values below are what each operator answers for that pair in the
// Java as it now stands.

import "testing"

// TestEqOfTwoIntegersAboveTheFloatMantissa is the fix for eq, and ne with it:
// the two integers are different, and before this they compared equal because
// both became the same float.
func TestEqOfTwoIntegersAboveTheFloatMantissa(t *testing.T) {
	newType4Tester(t, "16777216 16777217 eq").popBool(false).isEmpty()
	newType4Tester(t, "16777216 16777217 ne").popBool(true).isEmpty()
}

// TestGtOfTwoIntegersAboveTheFloatMantissa is gt, which answered false for a
// pair it can now tell apart.
func TestGtOfTwoIntegersAboveTheFloatMantissa(t *testing.T) {
	newType4Tester(t, "16777217 16777216 gt").popBool(true).isEmpty()
}

// TestGeOfTwoIntegersAboveTheFloatMantissa is ge, which answered true for a
// pair where the left side is the smaller.
func TestGeOfTwoIntegersAboveTheFloatMantissa(t *testing.T) {
	newType4Tester(t, "16777216 16777217 ge").popBool(false).isEmpty()
}

// TestLeOfTwoIntegersAboveTheFloatMantissa is le, the mirror of ge.
func TestLeOfTwoIntegersAboveTheFloatMantissa(t *testing.T) {
	newType4Tester(t, "16777217 16777216 le").popBool(false).isEmpty()
}

// TestLtOfTwoIntegersAboveTheFloatMantissa is lt, which answered false for a
// pair where the left side is the smaller: both operands rounded to 16777216.
func TestLtOfTwoIntegersAboveTheFloatMantissa(t *testing.T) {
	newType4Tester(t, "16777216 16777217 lt").popBool(true).isEmpty()
}

// TestComparisonsOfOrdinaryNumbersAreUnchanged is the guard on the widening. It
// passes either way, and would stop passing if comparing in float64 moved an
// answer the Java's own tests hold.
func TestComparisonsOfOrdinaryNumbersAreUnchanged(t *testing.T) {
	newType4Tester(t, "0.5 0.4 gt 0.5 0.5 ge 2 3 le 7 7 eq 1 2 lt").
		popBool(true).popBool(true).popBool(true).popBool(true).popBool(true).isEmpty()
}

// TestEqOfTwoNaNsOfOppositeSigns is what Double.compare does with NaN, which
// eq uses since PDFBOX-6331. It reads both arguments through doubleToLongBits,
// which gives every NaN the one bit pattern 0x7ff8000000000000, so two NaNs
// compare equal whatever sign or payload each carries.
//
// `0 0 div` is a NaN and `neg` turns the sign bit of a float over, so the two
// operands below are NaNs of opposite sign: Double.compare answers 0, eq is
// true and ne is false. Comparing the raw bits tells them apart.
func TestEqOfTwoNaNsOfOppositeSigns(t *testing.T) {
	newType4Tester(t, "0 0 div 0 0 div neg eq").popBool(true).isEmpty()
	newType4Tester(t, "0 0 div 0 0 div neg ne").popBool(false).isEmpty()
}
