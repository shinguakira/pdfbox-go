package font_test

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/awt/geom"
	"github.com/shinguakira/pdfbox-go/go/fontbox"
	"github.com/shinguakira/pdfbox-go/go/fontbox/cff"
	"github.com/shinguakira/pdfbox-go/go/fontbox/ttf"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/font"
	"github.com/shinguakira/pdfbox-go/go/pdfio"
)

// Port of org.apache.pdfbox.pdmodel.font.IdentityCJKFixture.
//
// Installs an Adobe-Identity-0 CID-keyed font as the substitute for every
// non-embedded CID font, standing in for an installed Noto CJK / Source Han
// font, and restores the previous mapper when the test ends. The font mapper is
// process-wide, as FontMappers is in the JVM, so a test that installs this must
// not call t.Parallel: Java's `@Isolated`.
//
// The substitute is Noto Sans CJK SC (SIL OFL 1.1) cut down to space and
// U+4E2D with glyph IDs kept, so that CIDs still equal GIDs as in the full
// font; every other glyph is empty.

const (
	identityCJKFixtureFile = fontResourceDir + "NotoSansCJKsc-Regular-subset.otf"

	// zhong is U+4E2D: GID/CID 9544 in the substitute, CID 4559 in Adobe-GB1.
	zhong    = 0x4E2D
	zhongGID = 9544
)

type identityCJKFixture struct {
	substitute *ttf.OpenTypeFont
}

// installIdentityCJKSubstitute is `new IdentityCJKFixture()` and its close(),
// the latter run when the test finishes.
func installIdentityCJKSubstitute(t *testing.T) *identityCJKFixture {
	t.Helper()
	file, err := pdfio.OpenBufferedFile(identityCJKFixtureFile)
	if err != nil {
		t.Fatalf("OpenBufferedFile: %v", err)
	}
	substitute, err := ttf.NewOTFParser().Parse(file)
	if err != nil {
		t.Fatalf("parsing the fixture: %v", err)
	}
	cffTable, err := substitute.CFF()
	if err != nil {
		t.Fatalf("CFF: %v", err)
	}
	cidKeyed, ok := cffTable.Font().(*cff.CFFCIDFont)
	if !ok {
		t.Fatalf("the fixture's CFF font is %T, want a CFFCIDFont", cffTable.Font())
	}
	if cidKeyed.Ordering() != "Identity" {
		t.Fatal("fixture is not Adobe-Identity-0")
	}
	original := font.FontMappersInstance()
	font.FontMappersSet(&identityCJKMapper{delegate: original, substitute: substitute})
	t.Cleanup(func() {
		font.FontMappersSet(original)
		if err := substitute.Close(); err != nil {
			t.Errorf("closing the fixture: %v", err)
		}
	})
	return &identityCJKFixture{substitute: substitute}
}

// type0 is a non-embedded Adobe-GB1 Type0 font dictionary.
func identityCJKType0(baseFont string, subtype *cos.Name, encoding string) *cos.Dictionary {
	ros := cos.NewDictionary()
	ros.SetItem(cos.Registry, cos.NewStringObj("Adobe"))
	ros.SetItem(cos.Ordering, cos.NewStringObj("GB1"))
	ros.SetInt(cos.Supplement, 2)

	fd := cos.NewDictionary()
	fd.SetItem(cos.Type, cos.FontDescriptor)
	fd.SetName(cos.FontName, baseFont)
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

	cid := cos.NewDictionary()
	cid.SetItem(cos.Type, cos.Font)
	cid.SetItem(cos.Subtype, subtype)
	cid.SetName(cos.BaseFont, baseFont)
	cid.SetItem(cos.CIDSystemInfo, ros)
	cid.SetItem(cos.FontDescriptor, fd)
	cid.SetInt(cos.DW, 1000)

	descendants := cos.NewArray()
	descendants.Add(cid)
	type0 := cos.NewDictionary()
	type0.SetItem(cos.Type, cos.Font)
	type0.SetItem(cos.Subtype, cos.Type0)
	type0.SetName(cos.BaseFont, baseFont)
	type0.SetName(cos.Encoding, encoding)
	type0.SetItem(cos.DescendantFonts, descendants)
	return type0
}

// zhongGlyph is the outline the fixture has for U+4E2D, which is the glyph the
// tests below must end up with.
func (f *identityCJKFixture) zhongGlyph(t *testing.T) *geom.Path2D {
	t.Helper()
	cffTable, err := f.substitute.CFF()
	if err != nil {
		t.Fatalf("CFF: %v", err)
	}
	charString, err := cffTable.Font().GetType2CharString(zhongGID)
	if err != nil {
		t.Fatalf("GetType2CharString(%d): %v", zhongGID, err)
	}
	return charString.Path()
}

// identityCJKMapper is Java's FixtureMapper.
type identityCJKMapper struct {
	delegate   font.FontMapper
	substitute *ttf.OpenTypeFont
}

func (m *identityCJKMapper) GetTrueTypeFont(baseFont string,
	fontDescriptor *font.PDFontDescriptor) *font.FontMapping[*ttf.TrueTypeFont] {
	return m.delegate.GetTrueTypeFont(baseFont, fontDescriptor)
}

func (m *identityCJKMapper) GetFontBoxFont(baseFont string,
	fontDescriptor *font.PDFontDescriptor) *font.FontMapping[fontbox.FontBoxFont] {
	return m.delegate.GetFontBoxFont(baseFont, fontDescriptor)
}

func (m *identityCJKMapper) GetCIDFont(baseFont string, fontDescriptor *font.PDFontDescriptor,
	cidSystemInfo *font.PDCIDSystemInfo) *font.CIDFontMapping {
	return font.NewCIDFontMapping(m.substitute, nil, true)
}
