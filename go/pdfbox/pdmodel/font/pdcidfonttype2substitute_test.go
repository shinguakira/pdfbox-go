package font_test

import (
	"os"
	"strings"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/font"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/interactive/form"
)

// Port of org.apache.pdfbox.pdmodel.font.PDCIDFontType2SubstituteTest.
//
// A non-embedded CIDFontType2 whose declared /Encoding is a predefined
// "Uni...-UCS2/UTF16" CMap must write a code that is valid under that encoding
// - the raw Unicode value - when generating new appearance content, not the
// substituted font's own glyph index. Before the fix, the substitute font's
// glyph index was written regardless of the declared encoding; since that
// index is unrelated to the Unicode-based codespace of a "Uni...-UTF16-H" CMap,
// a conforming reader (including PDFBox itself) decoded it back into a wrong,
// essentially arbitrary character. PDFBOX-5953.
//
// The fixture is the AcroForm/DR "SimSun" font (Type0/CIDFontType2, /Encoding
// UniGB-UTF16-H, not embedded) of a real-world Chinese bank receipt form
// attached to the JIRA issue, whose filled-in field values (account numbers,
// amounts, company names) render as garbled or blank text because of this bug.
//
// The file is read from `target/pdfs`, which the Maven build downloads;
// `migration/scripts/fetch-testdata.ps1` fills that directory.
func TestEncodeNonEmbeddedPredefinedUnicodeEncoding(t *testing.T) {
	const path = "../../../../pdfbox/target/pdfs/PDFBOX-5953-test.pdf"
	if _, err := os.Stat(path); err != nil {
		t.Skip("PDFBOX-5953-test.pdf is not there; run migration/scripts/fetch-testdata.ps1")
	}
	doc, err := pdfbox.LoadPDF(path)
	if err != nil {
		t.Fatalf("LoadPDF: %v", err)
	}
	defer doc.Close()

	acroForm := form.AcroFormOfCatalog(doc.DocumentCatalog())
	if acroForm == nil {
		t.Fatal("the document has no AcroForm")
	}
	pdFont, err := acroForm.DefaultResources().GetFont(cos.GetPDFName("SimSun"))
	if err != nil {
		t.Fatalf("GetFont: %v", err)
	}
	type0, ok := pdFont.(*font.PDType0Font)
	if !ok {
		t.Fatalf("the font is %T, want a PDType0Font", pdFont)
	}
	cidFont, ok := type0.DescendantFont().(*font.PDCIDFontType2)
	if !ok {
		t.Fatalf("the descendant font is %T, want a PDCIDFontType2", type0.DescendantFont())
	}
	if cidFont.IsEmbedded() {
		t.Skip("font is embedded in this fixture, can't test substitution")
	}
	if !strings.HasPrefix(type0.CMap().Name(), "Uni") {
		t.Skip("fixture font's encoding changed, can't test")
	}

	substituteCmap, err := cidFont.TrueTypeFont().UnicodeCmapLookup(false)
	if err != nil {
		t.Fatalf("UnicodeCmapLookup: %v", err)
	}
	// '百' (as in 百色, the city in the receipts): a common GB1 Hanzi,
	// guaranteed to be resolvable through the Adobe-GB1 <-> Unicode predefined
	// CMaps
	const unicode = 0x767E
	expectedGid := substituteCmap.GetGlyphID(unicode)
	if expectedGid == 0 {
		t.Skip("no CJK glyph for U+767E in the substituted font, can't test")
	}

	bytes, err := cidFont.Encode(unicode, type0)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if len(bytes) != 2 {
		t.Fatalf("len(Encode(U+767E)) = %d, want 2", len(bytes))
	}
	code := int(bytes[0])<<8 | int(bytes[1])

	// before the fix, 'code' was the substitute font's own glyph index;
	// decoding it again (as any reader must, since the font's /Encoding is
	// UniGB-UTF16-H, not Identity-H) produced a wrong, essentially arbitrary
	// glyph instead of round tripping back to the glyph for U+767E
	gid, err := cidFont.CodeToGID(code, type0)
	if err != nil {
		t.Fatalf("CodeToGID: %v", err)
	}
	if gid != expectedGid {
		t.Errorf("encoded code must decode back to the substitute font's glyph for U+767E: "+
			"CodeToGID(%#x) = %d, want %d", code, gid, expectedGid)
	}
}
