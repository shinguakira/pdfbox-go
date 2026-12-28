package font_test

import (
	"testing"
	"time"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/font"
)

// Port of org.apache.pdfbox.pdmodel.font.PDCIDFontWidthsTest.
//
// Widths of a CIDFont from its /W array (PDFBOX-6319): a c_first c_last w range
// is not expanded per CID.

// type0Font is the test's type0Font(COSBase... w): a Type 0 font over a
// CIDFontType2 whose /W is the given items.
func type0Font(t *testing.T, w ...cos.Base) *font.PDType0Font {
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
	widths := cos.NewArray()
	for _, item := range w {
		widths.Add(item)
	}
	cidFont.SetItem(cos.W, widths)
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

// TestRangeUpToIntegerMaxValueIsNotExpanded has @Timeout(10) in Java.
func TestRangeUpToIntegerMaxValueIsNotExpanded(t *testing.T) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		type0 := type0Font(t, cos.IntegerZero, cos.GetInteger(2147483647), cos.GetInteger(500))
		width, err := type0.Width(0x4E00)
		if err != nil {
			t.Errorf("Width: %v", err)
		}
		if width != 500 {
			t.Errorf("Width(0x4E00) = %v, want 500", width)
		}
		explicit, err := type0.HasExplicitWidth(0xFFFF)
		if err != nil {
			t.Errorf("HasExplicitWidth: %v", err)
		}
		if !explicit {
			t.Error("HasExplicitWidth(0xFFFF) = false, want true")
		}
		if average := type0.AverageFontWidth(); average != 500 {
			t.Errorf("AverageFontWidth() = %v, want 500", average)
		}
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("did not finish within the 10 seconds Java's @Timeout(10) allows")
	}
}

func TestReversedRangeIsIgnored(t *testing.T) {
	type0 := type0Font(t, cos.GetInteger(5), cos.IntegerOne, cos.NewFloat(250),
		cos.NewStringObj("x"))
	width, err := type0.Width(3)
	if err != nil {
		t.Fatalf("Width: %v", err)
	}
	if width != 1000 {
		t.Errorf("Width(3) = %v, want 1000", width)
	}
	explicit, err := type0.HasExplicitWidth(3)
	if err != nil {
		t.Fatalf("HasExplicitWidth: %v", err)
	}
	if explicit {
		t.Error("HasExplicitWidth(3) = true, want false")
	}
}
