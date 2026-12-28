package font_test

// PDFBOX-6287, Apache d59473bf9: PDTrueTypeFont.codeToGIDByName asks
// MacOSRomanEncoding.INSTANCE.getCode(name) for the Mac code of a glyph name.
// It used to ask INVERTED_MACOS_ROMAN, a map the class built out of
// MacOSRomanEncoding.getCodeToNameMap(), so the two answer differently for a
// name that the encoding's code to name map no longer holds.
//
// MacRomanEncoding has {0333, "currency"} and MacOSRomanEncoding adds
// {0333, "Euro"} on top. add() puts 0333 -> Euro into the code to name map,
// which loses currency, and keeps currency -> 0333 in the name to code map,
// which is what getCode reads. So getCode("currency") is 0333, where the old
// map had nothing for it.
//
// LiberationSans-Regular.ttf has a (1, 0) cmap that puts its Euro glyph at 0333
// (GID 2088), a (3, 1) cmap that puts currency at U+00A4 (GID 102) and a 'post'
// name for currency that is the same GID 102. Taking the (3, 1) cmap away is
// what lets the lookup reach the (1, 0) one.

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/fontbox/ttf"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
)

const (
	gidOfCurrencyByPost = 102
	gidOfMacCode0333    = 2088
	gidOfMacCode0255    = 2137
)

func TestCodeToGIDByNameAsksTheEncodingForTheCodeOfTheName(t *testing.T) {
	f := aTrueTypeFontWith(t, flagNonSymbolic, cos.WinAnsiEncoding)
	if err := f.DropWindowsUnicodeCmap(); err != nil {
		t.Fatalf("DropWindowsUnicodeCmap: %v", err)
	}

	// what the (1, 0) cmap of the font answers for code 0333, read without the
	// font that is being tested
	cmapTable, err := f.TrueTypeFont().Cmap()
	if err != nil {
		t.Fatalf("Cmap: %v", err)
	}
	mac := cmapTable.GetSubtable(ttf.CmapPlatformMacintosh, ttf.EncodingMacRoman)
	if mac == nil {
		t.Fatal("LiberationSans has no (1, 0) cmap")
	}
	if got := mac.GetGlyphID(0o333); got != gidOfMacCode0333 {
		t.Fatalf("the (1, 0) cmap puts GID %d at 0333, this test expects %d", got, gidOfMacCode0333)
	}
	if got := mac.GetGlyphID(0o255); got != gidOfMacCode0255 {
		t.Fatalf("the (1, 0) cmap puts GID %d at 0255, this test expects %d", got, gidOfMacCode0255)
	}

	cases := []struct {
		name string
		want int
		why  string
	}{
		{"currency", gidOfMacCode0333, "getCode(currency) is 0333, which the (1, 0) cmap maps to its Euro glyph"},
		{"Euro", gidOfMacCode0333, "getCode(Euro) is 0333"},
		{"notequal", gidOfMacCode0255, "getCode(notequal) is 0255, and the (1, 0) cmap maps it to GID 2137"},
		{"apple", 0, "getCode(apple) is 0360, the (1, 0) cmap has nothing there and the font has no post name"},
	}
	for _, c := range cases {
		got, err := f.CodeToGIDByName(c.name)
		if err != nil {
			t.Fatalf("CodeToGIDByName(%s): %v", c.name, err)
		}
		if got != c.want {
			t.Errorf("CodeToGIDByName(%q) = %d, want %d: %s (the post table gives GID %d for currency)",
				c.name, got, c.want, c.why, gidOfCurrencyByPost)
		}
	}
}
