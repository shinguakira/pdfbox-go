package font_test

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/awt/geom"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/font"
)

// Port of org.apache.pdfbox.pdmodel.font.IdentityCJKSubstituteTest.
//
// Non-embedded Adobe-GB1 CID fonts substituted by an Adobe-Identity-0
// CID-keyed font (Noto CJK, Source Han). The PDF's CIDs are not glyph indices
// in such a substitute, so glyphs must be resolved via Unicode: PDFBOX-6249 for
// CIDFontType0, PDFBOX-6293 for CIDFontType2.
//
// Java marks the class @Isolated because the font mapper is shared; none of
// these tests is parallel, which is the same thing.

func TestCIDFontType2ResolvesViaUnicode(t *testing.T) {
	fixture := installIdentityCJKSubstitute(t)
	type0, err := font.NewPDType0Font(
		identityCJKType0("SimSun", cos.CIDFontType2, "UniGB-UCS2-H"), nil)
	if err != nil {
		t.Fatalf("NewPDType0Font: %v", err)
	}
	cidFont, ok := type0.DescendantFont().(*font.PDCIDFontType2)
	if !ok {
		t.Fatalf("the descendant font is %T, want a PDCIDFontType2", type0.DescendantFont())
	}

	gid, err := cidFont.CodeToGID(zhong, type0)
	if err != nil {
		t.Fatalf("CodeToGID: %v", err)
	}
	if gid != zhongGID {
		t.Errorf("GID must be resolved via Unicode, not used as a CID: got %d, want %d",
			gid, zhongGID)
	}
	path, err := cidFont.GetPath(zhong, type0)
	if err != nil {
		t.Fatalf("GetPath: %v", err)
	}
	assertSameGlyph(t, fixture, path)
}

func TestCIDFontType0ResolvesViaUnicode(t *testing.T) {
	fixture := installIdentityCJKSubstitute(t)
	type0, err := font.NewPDType0Font(
		identityCJKType0("AdobeSongStd-Light", cos.CIDFontType0, "UniGB-UCS2-H"), nil)
	if err != nil {
		t.Fatalf("NewPDType0Font: %v", err)
	}
	cidFont, ok := type0.DescendantFont().(*font.PDCIDFontType0)
	if !ok {
		t.Fatalf("the descendant font is %T, want a PDCIDFontType0", type0.DescendantFont())
	}

	gid, err := cidFont.CodeToGID(zhong, type0)
	if err != nil {
		t.Fatalf("CodeToGID: %v", err)
	}
	if gid != zhongGID {
		t.Errorf("GID must be resolved via Unicode, not used as a CID: got %d, want %d",
			gid, zhongGID)
	}
	path, err := cidFont.GetPath(zhong, type0)
	if err != nil {
		t.Fatalf("GetPath: %v", err)
	}
	assertSameGlyph(t, fixture, path)
}

func assertSameGlyph(t *testing.T, fixture *identityCJKFixture, path *geom.Path2D) {
	t.Helper()
	// with the CID used as a GID, the fixture yields an empty glyph
	if path.PathIterator(nil).IsDone() {
		t.Fatal("glyph for U+4E2D has an empty path")
	}
	expected := fixture.zhongGlyph(t)
	if got, want := *path.Bounds2D(), *expected.Bounds2D(); got != want {
		t.Errorf("bounds of the glyph = %v, want %v", got, want)
	}
	if path.Bounds2D().Width <= 0 {
		t.Errorf("width of the glyph's bounds = %v, want > 0", path.Bounds2D().Width)
	}
}
