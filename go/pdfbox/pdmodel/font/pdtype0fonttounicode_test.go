package font_test

import (
	"os"
	"testing"
	"unicode/utf8"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/font"
)

// PDFBOX-6343 (18baee48a): PDType0Font.toUnicode keeps a supplementary
// character that the font's own cmap gives for a glyph, where it used to cut
// it to the char (the low 16 bits) and so answer another character.
//
// The Java commit has no test. The font is the Noto Emoji one the fontbox
// tests read; the Java build downloads it into fontbox/target/fonts, and it is
// skipped where it is not there.
//
// The font is embedded in a CIDFontType2 under Identity-H without /ToUnicode,
// so toUnicode is the PDFBOX-5324 route: the code is the glyph index, and the
// cmap table is read backwards for the character.
func TestToUnicodeFromFontCmapKeepsSupplementaryCharacters(t *testing.T) {
	const path = "../../../../fontbox/target/fonts/NotoEmoji-Regular.ttf"
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("the font the Java build downloads is not present: %v", err)
	}

	fd := cos.NewDictionary()
	fd.SetItem(cos.Type, cos.FontDescriptor)
	fd.SetName(cos.FontName, "NotoEmoji-Regular")
	fd.SetInt(cos.Flags, 4)
	bbox := cos.NewArray()
	for _, value := range []int64{-100, -300, 1100, 1000} {
		bbox.Add(cos.GetInteger(value))
	}
	fd.SetItem(cos.FontBBox, bbox)
	fd.SetInt(cos.ItalicAngle, 0)
	fd.SetInt(cos.Ascent, 900)
	fd.SetInt(cos.Descent, -200)
	fd.SetInt(cos.CapHeight, 700)
	fd.SetInt(cos.StemV, 80)
	fd.SetItem(cos.FontFile2, binaryStream(t, data...))

	systemInfo := cos.NewDictionary()
	systemInfo.SetItem(cos.Registry, cos.NewStringObj("Adobe"))
	systemInfo.SetItem(cos.Ordering, cos.NewStringObj("Identity"))
	systemInfo.SetInt(cos.Supplement, 0)
	cid := cos.NewDictionary()
	cid.SetItem(cos.Type, cos.Font)
	cid.SetItem(cos.Subtype, cos.CIDFontType2)
	cid.SetName(cos.BaseFont, "NotoEmoji-Regular")
	cid.SetItem(cos.CIDSystemInfo, systemInfo)
	cid.SetItem(cos.FontDescriptor, fd)
	cid.SetItem(cos.CIDToGIDMap, cos.Identity)
	descendants := cos.NewArray()
	descendants.Add(cid)
	dict := cos.NewDictionary()
	dict.SetItem(cos.Type, cos.Font)
	dict.SetItem(cos.Subtype, cos.Type0)
	dict.SetName(cos.BaseFont, "NotoEmoji-Regular")
	dict.SetItem(cos.Encoding, cos.IdentityH)
	dict.SetItem(cos.DescendantFonts, descendants)

	type0, err := font.NewPDType0Font(dict, nil)
	if err != nil {
		t.Fatalf("NewPDType0Font: %v", err)
	}
	cidFont, ok := type0.DescendantFont().(*font.PDCIDFontType2)
	if !ok {
		t.Fatalf("the descendant font is %T, want a PDCIDFontType2", type0.DescendantFont())
	}
	if !cidFont.IsEmbedded() {
		t.Fatal("the font is not embedded")
	}
	lookup, err := cidFont.TrueTypeFont().UnicodeCmapLookup(false)
	if err != nil {
		t.Fatalf("UnicodeCmapLookup: %v", err)
	}

	// helicopter, grinning face, thumbs up, rocket: the first of them the font
	// has a glyph for
	for _, codePoint := range []int{0x1F681, 0x1F600, 0x1F44D, 0x1F680} {
		gid := lookup.GetGlyphID(codePoint)
		if gid == 0 {
			continue
		}
		text, err := type0.ToUnicode(gid)
		if err != nil {
			t.Fatalf("ToUnicode(%d): %v", gid, err)
		}
		character, size := utf8.DecodeRuneInString(text)
		if size != len(text) || character == utf8.RuneError {
			t.Fatalf("ToUnicode(%d) = %q, want a single character", gid, text)
		}
		// the font may give a glyph more than one character; the answer is
		// the first the cmap lists, and what matters is that it is one the
		// glyph has and is not cut to 16 bits
		if int(character) <= 0xFFFF {
			t.Errorf("ToUnicode(%d) = U+%04X, want a supplementary character such as U+%X",
				gid, character, codePoint)
		}
		if lookup.GetGlyphID(int(character)) != gid {
			t.Errorf("ToUnicode(%d) = U+%X, which the font maps to glyph %d",
				gid, character, lookup.GetGlyphID(int(character)))
		}
		return
	}
	t.Skip("the font has none of the emoji the test looks for")
}
