package font_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/filter"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/font"
)

// PDCIDFontType2.codeToGID of a font that is not embedded, as the current Java
// has it. The Java has no test for these paths; every expected value below is
// what the Java source gives, worked out by hand from the code it runs:
//
//   - PDFBOX-6251 (78acaf37e): a CFF-based OpenType substitute takes the CID as
//     the glyph index, as an embedded font does
//   - PDFBOX-6293 (410a0271c): except where the substitute is CID-keyed with a
//     character collection of its own, whose CIDs mean nothing to this font
//   - PDFBOX-6288 and PDFBOX-5384 (e39c22fee, 4c51373b6, 39cf80513, d297f659d):
//     where the substitute has the name of this font, the code is the glyph
//     index and the /CIDToGIDMap is honoured, the names being compared with
//     "," and "-" taken out; the warning is given once per font
//
// The substitute is the Noto fixture of IdentityCJKFixture, which every test
// here installs, so none of them is parallel.

// identityCJKFontName is the name the fixture carries in its 'name' table.
const identityCJKFontName = "NotoSansCJKsc-Regular"

// toUnicodeStream is a /ToUnicode CMap that maps the two-byte code 0x0100 to
// U+4E2D, the one character the fixture has.
func toUnicodeStream(t *testing.T) *cos.Stream {
	t.Helper()
	const toUnicode = `/CIDInit /ProcSet findresource begin
12 dict begin
begincmap
/CMapName /Test def
/CMapType 2 def
1 begincodespacerange
<0000> <ffff>
endcodespacerange
1 beginbfchar
<0100> <4E2D>
endbfchar
endcmap
CMapName currentdict /CMap defineresource pop
end
end`
	stream := cos.NewStream(filter.Provider{})
	writer, err := stream.CreateWriter()
	if err != nil {
		t.Fatalf("CreateWriter: %v", err)
	}
	if _, err := writer.Write([]byte(toUnicode)); err != nil {
		t.Fatalf("writing the CMap: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("closing the CMap: %v", err)
	}
	return stream
}

// binaryStream is a stream of the given bytes.
func binaryStream(t *testing.T, data ...byte) *cos.Stream {
	t.Helper()
	stream := cos.NewStream(filter.Provider{})
	writer, err := stream.CreateWriter()
	if err != nil {
		t.Fatalf("CreateWriter: %v", err)
	}
	if _, err := writer.Write(data); err != nil {
		t.Fatalf("writing the stream: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("closing the stream: %v", err)
	}
	return stream
}

// identityH is a non-embedded CIDFontType2 over Identity-H, the way
// identityCJKType0 builds it for UniGB-UCS2-H, with the character collection
// of the CID font as the test says.
//
// An empty registry takes /CIDSystemInfo out of the font.
func identityH(baseFont, registry, ordering string, configure func(type0, cid *cos.Dictionary)) *cos.Dictionary {
	type0 := identityCJKType0(baseFont, cos.CIDFontType2, "Identity-H")
	cid := type0.GetDictionaryObject(cos.DescendantFonts).(*cos.Array).GetObject(0).(*cos.Dictionary)
	if registry == "" {
		cid.RemoveItem(cos.CIDSystemInfo)
	} else {
		ros := cid.GetDictionaryObject(cos.CIDSystemInfo).(*cos.Dictionary)
		ros.SetItem(cos.Registry, cos.NewStringObj(registry))
		ros.SetItem(cos.Ordering, cos.NewStringObj(ordering))
		ros.SetInt(cos.Supplement, 0)
	}
	if configure != nil {
		configure(type0, cid)
	}
	return type0
}

func cidFontType2Of(t *testing.T, dict *cos.Dictionary) (*font.PDType0Font, *font.PDCIDFontType2) {
	t.Helper()
	type0, err := font.NewPDType0Font(dict, nil)
	if err != nil {
		t.Fatalf("NewPDType0Font: %v", err)
	}
	cidFont, ok := type0.DescendantFont().(*font.PDCIDFontType2)
	if !ok {
		t.Fatalf("the descendant font is %T, want a PDCIDFontType2", type0.DescendantFont())
	}
	return type0, cidFont
}

// TestNonEmbeddedPostScriptSubstituteUsesTheCIDAsGID is PDFBOX-6251 with the
// PDFBOX-6293 exception. The /ToUnicode CMap says that code 0x0100 is U+4E2D;
// the substitute has that character at GID 9544.
//
//   - Where the substitute is a CFF-based OpenType font of this font's own
//     character collection, its glyphs are addressed by CID, and the CID of
//     Identity-H code 0x0100 is 0x0100.
//   - Where it is CID-keyed with another character collection (or the font
//     says none) the CID means nothing in it, and the Unicode value, which
//     /ToUnicode gave, is looked up in the substitute's cmap.
func TestNonEmbeddedPostScriptSubstituteUsesTheCIDAsGID(t *testing.T) {
	installIdentityCJKSubstitute(t)
	for _, test := range []struct {
		name               string
		registry, ordering string
		want               int
	}{
		{"same registry and ordering as the substitute", "Adobe", "Identity", 0x0100},
		{"other ordering", "Adobe", "GB1", zhongGID},
		{"other registry", "Foo", "Identity", zhongGID},
		{"no /CIDSystemInfo", "", "", zhongGID},
	} {
		t.Run(test.name, func(t *testing.T) {
			dict := identityH("SimSun", test.registry, test.ordering,
				func(type0, cid *cos.Dictionary) {
					type0.SetItem(cos.ToUnicode, toUnicodeStream(t))
				})
			type0, cidFont := cidFontType2Of(t, dict)
			got, err := cidFont.CodeToGID(0x0100, type0)
			if err != nil {
				t.Fatalf("CodeToGID: %v", err)
			}
			if got != test.want {
				t.Errorf("CodeToGID(0x0100) = %d, want %d", got, test.want)
			}
		})
	}
}

// substituteNames are base font names set against the fixture's own,
// "NotoSansCJKsc-Regular", and whether PDCIDFontType2.initNameEquality takes
// them for the same font: equal as they are, equal once "," and "-" are taken
// out, or one a prefix of the other.
var substituteNames = []struct {
	baseFont string
	equal    bool
}{
	{"NotoSansCJKsc-Regular", true},
	{"NotoSansCJKscRegular", true},
	{"NotoSansCJKsc,Regular", true},
	{"NotoSansCJKsc", true},
	{"NotoSansCJKsc-Regular-Extra", true},
	{"NotoSansCJKsc,Reg", true},
	{"SimSun", false},
	{"NotoSerifCJKsc-Regular", false},
}

// TestNonEmbeddedCIDAsGIDForTheCorrectFont is PDFBOX-6288 and PDFBOX-5384: a
// non-embedded Identity font with no /CIDToGIDMap whose substitute is the font
// itself has the code for its glyph index, and glyph 0 where there is no such
// glyph.
func TestNonEmbeddedCIDAsGIDForTheCorrectFont(t *testing.T) {
	fixture := installIdentityCJKSubstitute(t)
	name, err := fixture.substitute.Name()
	if err != nil {
		t.Fatalf("Name: %v", err)
	}
	if name != identityCJKFontName {
		t.Fatalf("the fixture is called %q, the test is written for %q", name, identityCJKFontName)
	}
	numberOfGlyphs, err := fixture.substitute.NumberOfGlyphs()
	if err != nil {
		t.Fatalf("NumberOfGlyphs: %v", err)
	}

	for _, test := range substituteNames {
		t.Run(test.baseFont, func(t *testing.T) {
			type0, cidFont := cidFontType2Of(t, identityH(test.baseFont, "Adobe", "Identity", nil))
			// without the name, a code the font has no glyph for is taken for a
			// CID, whatever it is: the failure to find a mapping returns it
			for _, code := range []int{5, numberOfGlyphs - 1, numberOfGlyphs, 60000} {
				want := code
				if test.equal && code >= numberOfGlyphs {
					want = 0
				}
				got, err := cidFont.CodeToGID(code, type0)
				if err != nil {
					t.Fatalf("CodeToGID(%d): %v", code, err)
				}
				if got != want {
					t.Errorf("CodeToGID(%d) = %d, want %d (%d glyphs)", code, got, want,
						numberOfGlyphs)
				}
			}
		})
	}
}

// TestNonEmbeddedCIDToGIDMapForTheCorrectFont is the second branch of the
// same: with a /CIDToGIDMap, PDFBOX-5612's "really the same font" is the name
// equality too.
func TestNonEmbeddedCIDToGIDMapForTheCorrectFont(t *testing.T) {
	installIdentityCJKSubstitute(t)
	for _, test := range substituteNames {
		t.Run(test.baseFont, func(t *testing.T) {
			// CID 0 is glyph 0 and CID 1 is glyph 9544; CID 2 is not in the map
			dict := identityH(test.baseFont, "Adobe", "Identity",
				func(type0, cid *cos.Dictionary) {
					cid.SetItem(cos.CIDToGIDMap, binaryStream(t, 0x00, 0x00, 0x25, 0x48))
				})
			type0, cidFont := cidFontType2Of(t, dict)
			for code, equalWant := range map[int]int{0: 0, 1: zhongGID, 2: 0} {
				// where the names differ the CID is the answer, nothing is
				// known of the character
				want := code
				if test.equal {
					want = equalWant
				}
				got, err := cidFont.CodeToGID(code, type0)
				if err != nil {
					t.Fatalf("CodeToGID(%d): %v", code, err)
				}
				if got != want {
					t.Errorf("CodeToGID(%d) = %d, want %d", code, got, want)
				}
			}
		})
	}
}

// logged runs the function with the default logger writing to the buffer it
// returns.
func logged(t *testing.T, run func()) string {
	t.Helper()
	var buffer bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buffer, nil)))
	defer slog.SetDefault(previous)
	run()
	return buffer.String()
}

// TestNonEmbeddedWarnsOnceForTheCorrectFont is PDFBOX-6288's "warn only once":
// a page of text has a glyph per code, and one warning per glyph is not what
// anyone wants to read.
func TestNonEmbeddedWarnsOnceForTheCorrectFont(t *testing.T) {
	installIdentityCJKSubstitute(t)
	for _, test := range []struct {
		name      string
		configure func(type0, cid *cos.Dictionary)
		message   string
	}{
		{"CID as GID", nil, "Using non-embedded CID2GID identity"},
		{"CIDToGIDMap", func(type0, cid *cos.Dictionary) {
			cid.SetItem(cos.CIDToGIDMap, binaryStream(t, 0x00, 0x00, 0x25, 0x48))
		}, "Using non-embedded GIDs in font"},
	} {
		t.Run(test.name, func(t *testing.T) {
			type0, cidFont := cidFontType2Of(t,
				identityH(identityCJKFontName, "Adobe", "Identity", test.configure))
			output := logged(t, func() {
				for _, code := range []int{0, 1, 2, 3, 9544} {
					if _, err := cidFont.CodeToGID(code, type0); err != nil {
						t.Errorf("CodeToGID(%d): %v", code, err)
					}
				}
			})
			if got := strings.Count(output, test.message); got != 1 {
				t.Errorf("%q was logged %d times, want once:\n%s", test.message, got, output)
			}
		})
	}
}
