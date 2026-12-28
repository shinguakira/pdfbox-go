package font_test

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/font"
)

// What PDCIDFont makes of /W, /DW2 and /W2 when they are malformed or overlap
// (PDFBOX-6319).
//
// Java has no test for these cases besides PDCIDFontWidthsTest, which
// pdcidfontwidths_test.go ports. The wanted values are read off the final form
// of PDCIDFont.readWidths, readDW2 and readVerticalDisplacements: no entry may
// throw, an entry that is not what it should be is skipped, and a /W range
// stays a range, which a width of its own for a CID goes before.

// numbers is an array of integers.
func numbers(values ...int64) *cos.Array {
	array := cos.NewArray()
	for _, value := range values {
		array.Add(cos.GetInteger(value))
	}
	return array
}

// arrayOf is an array of the given items.
func arrayOf(items ...cos.Base) *cos.Array {
	array := cos.NewArray()
	for _, item := range items {
		array.Add(item)
	}
	return array
}

// type0FontWith is a Type 0 font over a CIDFontType2 with /DW 1000, which
// configure may add entries to.
func type0FontWith(t *testing.T, configure func(cidFont *cos.Dictionary)) *font.PDType0Font {
	t.Helper()
	systemInfo := cos.NewDictionary()
	systemInfo.SetString(cos.Registry, "Adobe")
	systemInfo.SetString(cos.Ordering, "Identity")
	systemInfo.SetInt(cos.Supplement, 0)
	cidFont := cos.NewDictionary()
	cidFont.SetItem(cos.Type, cos.Font)
	cidFont.SetItem(cos.Subtype, cos.CIDFontType2)
	cidFont.SetName(cos.BaseFont, "Test")
	cidFont.SetItem(cos.CIDSystemInfo, systemInfo)
	cidFont.SetInt(cos.DW, 1000)
	configure(cidFont)
	descendants := cos.NewArray()
	descendants.Add(cidFont)
	fontDictionary := cos.NewDictionary()
	fontDictionary.SetItem(cos.Type, cos.Font)
	fontDictionary.SetItem(cos.Subtype, cos.Type0)
	fontDictionary.SetName(cos.BaseFont, "Test")
	fontDictionary.SetItem(cos.Encoding, cos.IdentityH)
	fontDictionary.SetItem(cos.DescendantFonts, descendants)
	type0, err := font.NewPDType0Font(fontDictionary, nil)
	if err != nil {
		t.Fatalf("NewPDType0Font: %v", err)
	}
	return type0
}

// widthOf is what the font answers for the code, which Identity-H makes the CID.
func widthOf(t *testing.T, type0 *font.PDType0Font, code int) float32 {
	t.Helper()
	width, err := type0.Width(code)
	if err != nil {
		t.Fatalf("Width(%d): %v", code, err)
	}
	return width
}

func TestWidthRangesAndIndividualWidths(t *testing.T) {
	// the array gives CID 0 a width of 100 and CID 1 one of 200, and the range
	// 1 3 500 is read after it
	type0 := type0FontWith(t, func(cidFont *cos.Dictionary) {
		cidFont.SetItem(cos.W, arrayOf(cos.IntegerZero, numbers(100, 200),
			cos.IntegerOne, cos.GetInteger(3), cos.GetInteger(500)))
	})
	for code, want := range map[int]float32{
		0: 100, // from the array
		1: 200, // from the array, which goes before the range that also has it
		2: 500, // from the range
		3: 500,
		4: 1000, // /DW
	} {
		if got := widthOf(t, type0, code); got != want {
			t.Errorf("Width(%d) = %v, want %v", code, got, want)
		}
	}
	for code, want := range map[int]bool{0: true, 1: true, 3: true, 4: false} {
		got, err := type0.HasExplicitWidth(code)
		if err != nil {
			t.Fatalf("HasExplicitWidth(%d): %v", code, err)
		}
		if got != want {
			t.Errorf("HasExplicitWidth(%d) = %v, want %v", code, got, want)
		}
	}
	// Java adds the widths of the array, 100 and 200, and then the range of 3
	// CIDs of 500, and counts a CID once for each of them it is in:
	// (100 + 200 + 3 * 500) / (2 + 3)
	if got := type0.AverageFontWidth(); got != 360 {
		t.Errorf("AverageFontWidth() = %v, want 360", got)
	}
}

func TestOverlappingWidthRangesTheFirstWins(t *testing.T) {
	type0 := type0FontWith(t, func(cidFont *cos.Dictionary) {
		cidFont.SetItem(cos.W, numbers(0, 10, 100, 5, 20, 200))
	})
	for code, want := range map[int]float32{
		7:  100, // in both ranges, and the first one is the one found
		15: 200,
		21: 1000,
	} {
		if got := widthOf(t, type0, code); got != want {
			t.Errorf("Width(%d) = %v, want %v", code, got, want)
		}
	}
}

func TestMalformedWidthsAreSkipped(t *testing.T) {
	// a first code that is no number is skipped on its own; a range whose end is
	// no number takes its start with it; a range with no width ends the array
	type0 := type0FontWith(t, func(cidFont *cos.Dictionary) {
		cidFont.SetItem(cos.W, arrayOf(
			cos.NewStringObj("x"),
			cos.GetInteger(4), cos.GetPDFName("Y"), cos.GetInteger(300),
			cos.GetInteger(8), cos.GetInteger(9), cos.GetInteger(600),
			cos.GetInteger(12), cos.GetInteger(13)))
	})
	for code, want := range map[int]float32{
		4:  1000, // the range 4 /Y 300 is not read
		8:  600,
		9:  600,
		12: 1000, // the range 12 13 has no width
	} {
		if got := widthOf(t, type0, code); got != want {
			t.Errorf("Width(%d) = %v, want %v", code, got, want)
		}
	}
}

// verticalMetrics is what the CIDFont answers for the code: the position vector
// and the y component of the vertical displacement vector. The Type 0 font
// scales the vector by -1/1000 and the CIDFont does not.
func verticalMetrics(t *testing.T, type0 *font.PDType0Font, code int) (x, y, w1y float32) {
	t.Helper()
	cidFont := type0.DescendantFont()
	position := cidFont.PositionVector(code, type0)
	return position.X(), position.Y(), cidFont.VerticalDisplacementVectorY(code, type0)
}

func TestDW2(t *testing.T) {
	for name, test := range map[string]struct {
		dw2            cos.Base
		wantY, wantW1y float32
	}{
		"two numbers": {numbers(900, -800), 900, -800},
		// Java reads the first two entries only where there are two
		"one number":       {numbers(900), 880, -1000},
		"no number":        {cos.NewArray(), 880, -1000},
		"second no number": {arrayOf(cos.GetInteger(900), cos.NewStringObj("x")), 880, -1000},
		"first no number":  {arrayOf(cos.NewStringObj("x"), cos.GetInteger(-800)), 880, -1000},
	} {
		t.Run(name, func(t *testing.T) {
			type0 := type0FontWith(t, func(cidFont *cos.Dictionary) {
				cidFont.SetItem(cos.DW2, test.dw2)
			})
			x, y, w1y := verticalMetrics(t, type0, 5)
			// the default position vector is (w0 / 2, DW2[0]) and w0 is /DW
			if x != 500 || y != test.wantY || w1y != test.wantW1y {
				t.Errorf("position (%v, %v) and w1y %v, want (500, %v) and %v",
					x, y, w1y, test.wantY, test.wantW1y)
			}
		})
	}
}

func TestW2(t *testing.T) {
	name := cos.GetPDFName("Stray")
	text := cos.NewStringObj("x")
	n := cos.GetInteger
	type vertical struct {
		x, y, w1y float32
	}
	// the metrics of a CID /W2 says nothing about: (w0 / 2, 880) and -1000
	nothing := vertical{500, 880, -1000}
	for name, test := range map[string]struct {
		w2   *cos.Array
		want map[int]vertical
	}{
		"individual CIDs": {
			// 7 gets the first triple and 8 the second
			arrayOf(n(7), numbers(-500, 250, 800, -400, 100, 700)),
			map[int]vertical{7: {250, 800, -500}, 8: {100, 700, -400}, 9: nothing},
		},
		"a triple cut short": {
			// the loop runs while there are three entries left
			arrayOf(n(7), numbers(-500, 250, 800, -400, 100)),
			map[int]vertical{7: {250, 800, -500}, 8: nothing},
		},
		"an entry that is no number": {
			arrayOf(text, n(7), numbers(-500, 250, 800)),
			map[int]vertical{7: {250, 800, -500}},
		},
		"a triple with a string": {
			arrayOf(n(7), arrayOf(n(-500), text, n(800))),
			map[int]vertical{7: nothing},
		},
		"a range": {
			numbers(10, 20, -300, 111, 222),
			map[int]vertical{9: nothing, 10: {111, 222, -300}, 15: {111, 222, -300},
				20: {111, 222, -300}, 21: nothing},
		},
		"a range cut short": {
			// i + 3 >= size: the three entries are not all there
			numbers(10, 20, -300, 111),
			map[int]vertical{15: nothing},
		},
		"a range with a string": {
			arrayOf(n(10), n(20), n(-300), text, n(222)),
			map[int]vertical{15: nothing},
		},
		"a stray name after a number": {
			// the name is skipped with the number before it
			arrayOf(n(5), name, n(10), n(20), n(-300), n(111), n(222)),
			map[int]vertical{5: nothing, 15: {111, 222, -300}},
		},
		"a bad triple does not end the array": {
			// the triple with the string is given up, and the range after the
			// array is still read
			arrayOf(n(7), arrayOf(n(-500), text, n(800)),
				n(10), n(20), n(-300), n(111), n(222)),
			map[int]vertical{7: nothing, 15: {111, 222, -300}},
		},
		"a range cut short ends the array": {
			arrayOf(n(10), n(20), n(-300), n(111), n(222), n(30), n(40), n(-1), n(2)),
			map[int]vertical{15: {111, 222, -300}, 35: nothing},
		},
	} {
		t.Run(name, func(t *testing.T) {
			type0 := type0FontWith(t, func(cidFont *cos.Dictionary) {
				cidFont.SetItem(cos.W2, test.w2)
			})
			for code, want := range test.want {
				x, y, w1y := verticalMetrics(t, type0, code)
				if got := (vertical{x, y, w1y}); got != want {
					t.Errorf("CID %d: position (%v, %v) and w1y %v, want (%v, %v) and %v",
						code, x, y, w1y, want.x, want.y, want.w1y)
				}
			}
		})
	}
}
