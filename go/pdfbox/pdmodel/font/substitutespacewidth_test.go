package font_test

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/font"
)

// Port of org.apache.pdfbox.pdmodel.font.SubstituteSpaceWidthTest.
//
// PDFBOX-6292: The space width of a non-embedded Identity-H CIDFontType2
// without ToUnicode must come from the PDF, not from whichever substitute is
// installed.
func TestSpaceWidthIndependentOfSubstitute(t *testing.T) {
	type0, err := font.NewPDType0Font(simSunIdentityH(), nil)
	if err != nil {
		t.Fatalf("NewPDType0Font: %v", err)
	}
	cidFont, ok := type0.DescendantFont().(*font.PDCIDFontType2)
	if !ok {
		t.Fatalf("the descendant font is %T, want a PDCIDFontType2", type0.DescendantFont())
	}
	// any substitute works, down to the bundled last-resort font, as long as
	// its space GID lands in the /W range below
	cmapLookup, err := cidFont.TrueTypeFont().UnicodeCmapLookupStrict()
	if err != nil {
		t.Fatalf("UnicodeCmapLookupStrict: %v", err)
	}
	substituteSpaceGid := cmapLookup.GetGlyphID(' ')
	if !(substituteSpaceGid > 0 && substituteSpaceGid < 32) {
		t.Skip("substitute's space GID outside the test's /W range")
	}

	// an Identity CMap without ToUnicode says nothing about which code is a
	// space; the answer must not depend on which substitute happens to be
	// installed
	width, err := type0.Width(32)
	if err != nil {
		t.Fatalf("Width(32): %v", err)
	}
	spaceWidth := type0.SpaceWidth()
	if spaceWidth != width {
		t.Errorf("SpaceWidth() = %v, want Width(32) = %v", spaceWidth, width)
	}
}

func simSunIdentityH() *cos.Dictionary {
	ros := cos.NewDictionary()
	ros.SetItem(cos.Registry, cos.NewStringObj("Adobe"))
	ros.SetItem(cos.Ordering, cos.NewStringObj("GB1"))
	ros.SetInt(cos.Supplement, 2)

	fd := cos.NewDictionary()
	fd.SetItem(cos.Type, cos.FontDescriptor)
	fd.SetName(cos.FontName, "SimSun")
	fd.SetInt(cos.Flags, 6)
	bbox := cos.NewArray()
	bbox.Add(cos.GetInteger(0))
	bbox.Add(cos.GetInteger(-141))
	bbox.Add(cos.GetInteger(996))
	bbox.Add(cos.GetInteger(855))
	fd.SetItem(cos.FontBBox, bbox)
	fd.SetInt(cos.ItalicAngle, 0)
	fd.SetInt(cos.Ascent, 859)
	fd.SetInt(cos.Descent, -141)
	fd.SetInt(cos.CapHeight, 859)
	fd.SetInt(cos.StemV, 80)

	// widths for codes 0-31 only: the substitute's space GID lands here if it
	// is wrongly used as a code, while the PDF's code 32 falls back to /DW
	widths := cos.NewArray()
	for i := 0; i < 32; i++ {
		widths.Add(cos.GetInteger(500))
	}
	w := cos.NewArray()
	w.Add(cos.GetInteger(0))
	w.Add(widths)

	cid := cos.NewDictionary()
	cid.SetItem(cos.Type, cos.Font)
	cid.SetItem(cos.Subtype, cos.CIDFontType2)
	cid.SetName(cos.BaseFont, "SimSun")
	cid.SetItem(cos.CIDSystemInfo, ros)
	cid.SetItem(cos.FontDescriptor, fd)
	cid.SetInt(cos.DW, 1000)
	cid.SetItem(cos.W, w)

	descendants := cos.NewArray()
	descendants.Add(cid)
	type0 := cos.NewDictionary()
	type0.SetItem(cos.Type, cos.Font)
	type0.SetItem(cos.Subtype, cos.Type0)
	type0.SetName(cos.BaseFont, "SimSun")
	type0.SetName(cos.Encoding, "Identity-H")
	type0.SetItem(cos.DescendantFonts, descendants)
	return type0
}
