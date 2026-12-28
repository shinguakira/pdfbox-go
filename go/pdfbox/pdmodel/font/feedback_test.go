package font

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/util"
)

// Tests for the slice 4 pull request feedback. Each fails without its fix.

// TestMalformedW2IsSkipped pins what PDCIDFont.readVerticalDisplacements does
// with a /W2 array that does not hold what it should.
//
// It used to be TestMalformedW2Fails. The Java of the slice 4 pull request
// cast every entry with (COSNumber), which throws ClassCastException on
// anything else and took the font construction with it, and the port had
// softened that to a warning and a partial read; the test pinned the cast.
// PDFBOX-6319 (fff879ba8 to 3105ac307) replaced the casts with checks: an entry
// that is not a number is skipped, a triple that is not three numbers ends the
// array with a warning, and nothing is thrown. What the array held before the
// bad entry is kept.
func TestMalformedW2IsSkipped(t *testing.T) {
	dict := cos.NewDictionary()
	dict.SetItem(cos.Type, cos.Font)
	dict.SetItem(cos.Subtype, cos.CIDFontType2)
	dict.SetName(cos.BaseFont, "Test")

	// a first range that reads cleanly, then a name where a number belongs
	w2 := cos.NewArray()
	w2.Add(cos.GetInteger(1))
	w2.Add(cos.GetInteger(2))
	w2.Add(cos.GetInteger(-500))
	w2.Add(cos.GetInteger(0))
	w2.Add(cos.GetInteger(880))
	w2.Add(cos.GetInteger(3))
	w2.Add(cos.GetPDFName("Bogus"))
	dict.SetItem(cos.W2, w2)

	// 1 2 -500 0 880 is the range CID 1..2 with w1y -500 and v (0, 880); the 3
	// that follows has a name for its partner, which is neither an array nor a
	// number, so it is read over and the array is at its end
	font, err := NewPDCIDFontType2(dict, nil)
	if err != nil {
		t.Fatalf("NewPDCIDFontType2: %v", err)
	}
	if len(font.displacementRanges) != 1 {
		t.Fatalf("%d displacement ranges, want the one before the name",
			len(font.displacementRanges))
	}
	got := font.displacementRanges[0]
	if got.rangeStart != 1 || got.rangeEnd != 2 || got.verticalDisplacment != -500 ||
		got.positionVector != util.NewVector(0, 880) {
		t.Errorf("range = %+v, want CIDs 1..2, w1y -500, v (0, 880)", got)
	}
}
