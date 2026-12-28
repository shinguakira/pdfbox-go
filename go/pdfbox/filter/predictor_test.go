package filter

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
)

// Ported from pdfbox/src/test/java/org/apache/pdfbox/filter/PredictorTest.java.
//
// The Java assertions are written as Integer.parseInt("...", 2) so the bit
// patterns are readable; Go has 0b literals, which say the same thing.

func TestGetBitSeq(t *testing.T) {
	cases := []struct {
		by, startBit, bitSize, want int
	}{
		{0b11111111, 0, 8, 0b11111111},
		{0b00000000, 0, 8, 0b00000000},
		{0b11111111, 0, 1, 0b1},
		{0b00000000, 0, 1, 0b0},
		{0b00110001, 0, 3, 0b001},
		{0b10101010, 0, 8, 0b10101010},
		{0b10101010, 0, 2, 0b10},
		{0b10101010, 1, 2, 0b01},
		{0b10101010, 2, 2, 0b10},
		{0b10101010, 3, 3, 0b101},
		{0b10101010, 1, 7, 0b1010101},
		{0b10101010, 3, 2, 0b01},
		{0b00110001, 0, 8, 0b00110001},
		{0b00110001, 0, 5, 0b10001},
		{0b00110001, 4, 4, 0b0011},
		{0b00110001, 3, 3, 0b110},
		{0b00110001, 6, 2, 0b00},
		{0b11110000, 4, 4, 0b1111},
		{0b11110000, 6, 2, 0b11},
		{0b11110000, 0, 4, 0b0000},
	}
	for _, c := range cases {
		if got := getBitSeq(c.by, c.startBit, c.bitSize); got != c.want {
			t.Errorf("getBitSeq(%08b, %d, %d) = %08b, want %08b",
				c.by, c.startBit, c.bitSize, got, c.want)
		}
	}
}

func TestCalcSetBitSeq(t *testing.T) {
	cases := []struct {
		by, startBit, bitSize, val, want int
	}{
		{0b11111111, 0, 8, 0, 0b00000000},
		{0b11111111, 0, 8, 1, 0b00000001},
		{0b11111111, 0, 1, 1, 0b11111111},
		{0b11111111, 0, 2, 1, 0b11111101},
		{0b11111111, 0, 3, 1, 0b11111001},
		{0b00000000, 0, 2, 1, 0b00000001},
		{0b11111111, 0, 4, 1, 0b11110001},
		{0b11111111, 1, 4, 1, 0b11100011},
		{0b00000000, 1, 1, 1, 0b00000010},
		{0b11111111, 7, 1, 1, 0b11111111},
		{0b11111111, 7, 1, 0, 0b01111111},
		{0b00000000, 7, 1, 1, 0b10000000},
		{0b00000000, 7, 1, 0, 0b00000000},
		{0b00000000, 6, 1, 1, 0b01000000},
		{0b00000000, 6, 1, 0, 0b00000000},
		{0b00000000, 3, 3, 6, 0b00110000},
		{0b00000000, 4, 3, 6, 0b01100000},
		{0b00000000, 5, 3, 6, 0b11000000},
		{0b00000000, 0, 8, 0xFF, 0b11111111},
		{0b11111111, 0, 8, 0xFF, 0b11111111},
		{0xA5, 0, 8, 0xD9 + 0xA5, 0x7E},
		// the value is truncated to bitSize bits
		{0b00000000, 1, 1, 3, 0b00000010},
	}
	for _, c := range cases {
		if got := calcSetBitSeq(c.by, c.startBit, c.bitSize, c.val); got != c.want {
			t.Errorf("calcSetBitSeq(%08b, %d, %d, %d) = %08b, want %08b",
				c.by, c.startBit, c.bitSize, c.val, got, c.want)
		}
	}
}

// A non-PNG predictor whose parameters give a zero row length (such as
// /Columns 0) must be rejected rather than leaving Predictor.wrapPredictor with
// an output stream whose write loop never makes progress.
//
// PredictorTest.testNonPositiveRowLengthRejected, PDFBOX-6304.
func TestNonPositiveRowLengthRejected(t *testing.T) {
	decodeParams := cos.NewDictionary()
	decodeParams.SetInt(cos.Predictor, 2)
	decodeParams.SetInt(cos.Columns, 0)
	assertWrapPredictorRefuses(t, decodeParams, errNonPositiveRowLength)
}

// A row length above the limit must be rejected before the row buffers are
// allocated.
//
// PredictorTest.testTooHighRowLengthRejected, PDFBOX-6265.
func TestTooHighRowLengthRejected(t *testing.T) {
	decodeParams := createDecodeParams(1, 8, 20_000_000)
	assertWrapPredictorRefuses(t, decodeParams, errRowLengthTooHigh)
}

// Parameters whose product overflows an int must not result in a small row
// length.
//
// PredictorTest.testOverflowingRowLengthRejected, PDFBOX-6384.
func TestOverflowingRowLengthRejected(t *testing.T) {
	// 536870913 * 8 bits overflow to 8 bits, i.e. a row length of 1
	decodeParams := createDecodeParams(1, 8, 536_870_913)
	assertWrapPredictorRefuses(t, decodeParams, errRowLengthTooHigh)
}

// Negative /Colors and /BitsPerComponent must not result in a positive row
// length.
//
// PredictorTest.testNegativeParametersRejected, PDFBOX-6384.
func TestNegativeParametersRejected(t *testing.T) {
	decodeParams := createDecodeParams(-1, -8, 1)
	assertWrapPredictorRefuses(t, decodeParams, errNonPositiveRowLength)
}

// createDecodeParams is PredictorTest.createDecodeParams.
func createDecodeParams(colors, bitsPerComponent, columns int) *cos.Dictionary {
	decodeParams := cos.NewDictionary()
	decodeParams.SetInt(cos.Predictor, 2)
	decodeParams.SetInt(cos.Colors, colors)
	decodeParams.SetInt(cos.BitsPerComponent, bitsPerComponent)
	decodeParams.SetInt(cos.Columns, columns)
	return decodeParams
}

// assertWrapPredictorRefuses is the `assertThrows(IOException.class, () ->
// Predictor.wrapPredictor(new ByteArrayOutputStream(), decodeParams))` of the
// four tests above. They stop at the class; which of the two IOExceptions it is,
// "is not positive" or "is too high", is read out of Predictor.java.
func assertWrapPredictorRefuses(t *testing.T, decodeParams *cos.Dictionary, want error) {
	t.Helper()
	if _, err := wrapPredictor(readPredictorParams(readOnly(decodeParams))); !errors.Is(err, want) {
		t.Fatalf("wrapPredictor answered %v, want %v", err, want)
	}
}

// TestPredictorRowLengthLimit is the limit PDFBOX-6265 puts on a row. Java has
// no test for it beyond the one above; each answer below is PDFBox's own, taken
// by running FlateFilter.decode from this tree's Java over the same parameters.
func TestPredictorRowLengthLimit(t *testing.T) {
	cases := []struct {
		name                              string
		colors, bitsPerComponent, columns int
		wantTail                          string // the end of PDFBox's message, "" where it decodes
	}{
		{"a row of exactly the limit", 1, 8, 10_000_000, ""},
		{"a row one byte over", 1, 8, 10_000_001,
			"10000001 (colors: 1, bitsPerComponent: 8, columns: 10000001)"},
		{"bits are rounded up to a byte before they are compared", 1, 1, 80_000_001,
			"10000001 (colors: 1, bitsPerComponent: 1, columns: 80000001)"},
		{"the limit is met in bits", 1, 1, 80_000_000, ""},
		// /Colors 33 is 32 by the time the limit is looked at, and the message
		// names the 32
		{"clamped colors at the limit", 33, 8, 312_500, ""},
		{"clamped colors over the limit", 33, 8, 312_501,
			"10000032 (colors: 32, bitsPerComponent: 8, columns: 312501)"},
		// 4 * 1073741828 wraps to 16 in 32 bits, which gave a row of six bytes
		{"a pixel wider than an int", 4, 1073741828, 3,
			"1610612742 (colors: 4, bitsPerComponent: 1073741828, columns: 3)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			unsetPredictorMaxRowLength(t)
			_, err := wrapPredictor(readPredictorParams(readOnly(
				createDecodeParams(c.colors, c.bitsPerComponent, c.columns))))
			if c.wantTail == "" {
				if err != nil {
					t.Fatalf("wrapPredictor answered %v, want none", err)
				}
				return
			}
			if !errors.Is(err, errRowLengthTooHigh) || !strings.HasSuffix(err.Error(), ": "+c.wantTail) {
				t.Fatalf("wrapPredictor answered %v, want %v: %s", err, errRowLengthTooHigh, c.wantTail)
			}
		})
	}
}

// TestPredictorMaxRowLengthSetting is PDFBOX-6265's system property, which the
// port reads from the environment under the same name, as the CCITT one is. The
// answers are PDFBox's own, taken the way TestPredictorRowLengthLimit's were,
// with the property set by -D.
func TestPredictorMaxRowLengthSetting(t *testing.T) {
	cases := []struct {
		name    string
		value   string
		columns int // of one colour and eight bits, so a row of that many bytes
		want    error
	}{
		{"a lower limit holds a row of that length", "100", 100, nil},
		{"a lower limit refuses a longer row", "100", 101, errRowLengthTooHigh},
		{"a higher limit lets a longer row through", "30000000", 20_000_000, nil},
		{"a sign is read", "+30000000", 20_000_000, nil},
		{"the higher limit ends somewhere too", "30000000", 30_000_001, errRowLengthTooHigh},
		// an ignored value leaves the default: a short row passes and a row of
		// twenty million does not
		{"zero is ignored", "0", 100, nil},
		{"zero leaves the default", "0", 20_000_000, errRowLengthTooHigh},
		{"a negative value is ignored", "-5", 100, nil},
		{"a negative value leaves the default", "-5", 20_000_000, errRowLengthTooHigh},
		{"a value that is not a number is ignored", "abc", 100, nil},
		{"a value that is not a number leaves the default", "abc", 20_000_000, errRowLengthTooHigh},
		{"an empty value is ignored", "", 100, nil},
		{"an empty value leaves the default", "", 20_000_000, errRowLengthTooHigh},
		{"a value that does not fit a long is ignored", "99999999999999999999", 100, nil},
		{"a value that does not fit a long leaves the default", "99999999999999999999", 20_000_000,
			errRowLengthTooHigh},
		{"a number with a space in it is ignored", " 100", 101, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv(SysPropPredictorMaxRowLength, c.value)
			_, err := wrapPredictor(readPredictorParams(readOnly(createDecodeParams(1, 8, c.columns))))
			if !errors.Is(err, c.want) {
				t.Fatalf("wrapPredictor answered %v, want %v", err, c.want)
			}
		})
	}
}

// unsetPredictorMaxRowLength leaves the test without the setting, whatever the
// environment it runs in has, and puts it back afterwards.
func unsetPredictorMaxRowLength(t *testing.T) {
	t.Helper()
	t.Setenv(SysPropPredictorMaxRowLength, "")
	if err := os.Unsetenv(SysPropPredictorMaxRowLength); err != nil {
		t.Fatal(err)
	}
}

// TestDecodePredictorRowOutsideTheRow is where Java's decodePredictorRow throws
// ArrayIndexOutOfBoundsException and the port answers errPredictorIndex.
// wrapPredictor refuses every parameter set that gets there, so only a direct
// call reaches it, as this one does. /Colors -2 at 8 bits is a pixel of
// (-16 + 7) / 8 = -1 bytes: Sub starts its loop at p = -1, and Average reads the
// "left" byte at p + 1, which is off the end of the row at its last byte.
func TestDecodePredictorRowOutsideTheRow(t *testing.T) {
	for _, predictor := range []int{11, 13, 14} {
		row := []byte{1, 2}
		last := []byte{0, 0}
		if err := decodePredictorRow(predictor, -2, 8, -1, row, last); !errors.Is(err, errPredictorIndex) {
			t.Errorf("predictor %d answered %v, want %v", predictor, err, errPredictorIndex)
		}
	}
}

// TestCalculateRowLength covers the row-length arithmetic every predictor
// depends on. Java has no direct test for it.
func TestCalculateRowLength(t *testing.T) {
	cases := []struct {
		colors, bitsPerComponent, columns int
		want                              int64
	}{
		// a parameter that is not positive gives no row, whatever the others do
		// to the sign of the product (PDFBOX-6384)
		{0, 8, 5, 0},
		{1, 0, 5, 0},
		{1, 8, 0, 0},
		{-1, -8, 1, 0},
		{-1, 8, 1, 0},
		// the product is a long
		{1, 8, 536870913, 536870913},
		{4, 1073741828, 3, 1610612742},
		{1, 8, 1, 1},
		{3, 8, 4, 12},
		{1, 1, 8, 1},
		{1, 1, 9, 2}, // rounds up to a whole byte
		{1, 4, 3, 2}, // 12 bits rounds up to 2
		{4, 8, 5, 20},
	}
	for _, c := range cases {
		got := calculateRowLength(c.colors, c.bitsPerComponent, c.columns)
		if got != c.want {
			t.Errorf("calculateRowLength(%d, %d, %d) = %d, want %d",
				c.colors, c.bitsPerComponent, c.columns, got, c.want)
		}
	}
}

// TestDecodePredictorRowPNG covers the PNG predictors, which are what a PDF
// cross-reference stream uses — predictor 12 (Up) almost always.
func TestDecodePredictorRowPNG(t *testing.T) {
	t.Run("none", func(t *testing.T) {
		row := []byte{1, 2, 3}
		checkDecodeRow(t, 10, 1, 8, 3, row, []byte{9, 9, 9})
		assertBytes(t, []byte{1, 2, 3}, row)
	})

	t.Run("sub", func(t *testing.T) {
		// each byte adds the one bytesPerPixel to its left
		row := []byte{10, 5, 5}
		checkDecodeRow(t, 11, 1, 8, 3, row, []byte{0, 0, 0})
		assertBytes(t, []byte{10, 15, 20}, row)
	})

	t.Run("up", func(t *testing.T) {
		// each byte adds the byte above it
		row := []byte{1, 2, 3}
		checkDecodeRow(t, 12, 1, 8, 3, row, []byte{10, 20, 30})
		assertBytes(t, []byte{11, 22, 33}, row)
	})

	t.Run("up wraps at 255", func(t *testing.T) {
		row := []byte{1}
		checkDecodeRow(t, 12, 1, 8, 1, row, []byte{255})
		assertBytes(t, []byte{0}, row)
	})

	t.Run("average", func(t *testing.T) {
		// value + (left + up) / 2, with left 0 at the start of the row
		row := []byte{10, 10}
		checkDecodeRow(t, 13, 1, 8, 2, row, []byte{20, 20})
		// p0: 10 + (0+20)/2 = 20 ; p1: 10 + (20+20)/2 = 30
		assertBytes(t, []byte{20, 30}, row)
	})

	t.Run("paeth", func(t *testing.T) {
		// with a zero prior row and zero left, the predictor contributes 0
		row := []byte{7, 8, 9}
		checkDecodeRow(t, 14, 1, 8, 3, row, []byte{0, 0, 0})
		assertBytes(t, []byte{7, 15, 24}, row)
	})
}

// TestDecodePredictorRowTIFF covers predictor 2, which for 8 bits per component
// is the same algorithm as the PNG Sub predictor.
func TestDecodePredictorRowTIFF(t *testing.T) {
	row := []byte{10, 5, 5}
	checkDecodeRow(t, 2, 1, 8, 3, row, []byte{0, 0, 0})
	assertBytes(t, []byte{10, 15, 20}, row)
}

func TestDecodePredictorRowNoPrediction(t *testing.T) {
	row := []byte{1, 2, 3}
	checkDecodeRow(t, 1, 1, 8, 3, row, []byte{9, 9, 9})
	assertBytes(t, []byte{1, 2, 3}, row)
}

func assertBytes(t *testing.T, want, got []byte) {
	t.Helper()
	if len(want) != len(got) {
		t.Fatalf("length = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if want[i] != got[i] {
			t.Fatalf("byte %d = %d, want %d (got % d, want % d)", i, got[i], want[i], got, want)
		}
	}
}

// checkDecodeRow decodes one row in place and fails the test if the decode
// refuses the row.
func checkDecodeRow(t *testing.T, predictor, colors, bitsPerComponent, columns int, actline, lastline []byte) {
	t.Helper()
	if err := decodePredictorRow(predictor, colors, bitsPerComponent, columns, actline, lastline); err != nil {
		t.Fatalf("decodePredictorRow: %v", err)
	}
}
