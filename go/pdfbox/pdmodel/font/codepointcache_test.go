package font_test

// PDFBOX-6287, Apache eec7c6cd9, 84492c427 and 22a0133f5.
//
// PDFont keeps two caches by code point: codepointToEncodingMap, which every
// encode(int) fills with the bytes it answered, and codepointToWidthMap, which
// getStringWidth fills with the width of the code point. PDCIDFont keeps a
// third by character code: codeToWidth.
//
// None of the three changes what a font answers, so each case asks the same
// question twice -- the first time the cache is empty and the second time it is
// not -- and compares both with what is worked out without the cache: the bytes
// of encode(int) are what the Java says they are, and a width is the sum of
// getWidth over the codes of those bytes, which is what getStringWidth did
// before PDFBOX-6287 and what the new one is a cache of.

import (
	"bytes"
	"strings"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/fontbox/ttf"
	"github.com/shinguakira/pdfbox-go/go/pdfbox"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/font"
)

// inputResourceDir is where the Java test PDFs of the whole library live, relative
// to this package.
const inputResourceDir = "../../../../pdfbox/src/test/resources/input/"

// widthOfCodes is getStringWidth the way it was written before PDFBOX-6287:
// encode the text, read the codes back one at a time and add up getWidth.
func widthOfCodes(t *testing.T, f font.PDFont, text string) float32 {
	t.Helper()
	encoded, err := f.Encode(text)
	if err != nil {
		t.Fatalf("Encode(%q): %v", text, err)
	}
	in := bytes.NewReader(encoded)
	var width float32
	for in.Len() > 0 {
		code, err := f.ReadCode(in)
		if err != nil {
			t.Fatalf("ReadCode: %v", err)
		}
		w, err := f.Width(code)
		if err != nil {
			t.Fatalf("Width(%d): %v", code, err)
		}
		width += w
	}
	return width
}

// checkCodepointCaches walks the given characters one by one. For each it
// checks that nothing is cached before the font is asked, that encode(int)
// answers wantBytes (when given) and leaves the same bytes behind, and that
// getStringWidth answers what the codes add up to and leaves that behind.
func checkCodepointCaches(t *testing.T, f font.PDFont, characters string, wantBytes map[rune][]byte) {
	t.Helper()
	for _, r := range characters {
		if _, ok := font.CodepointToEncoding(f, int(r)); ok {
			t.Errorf("U+%04X: the encoding was cached before anything asked for it", r)
		}
		if _, ok := font.CodepointToWidth(f, int(r)); ok {
			t.Errorf("U+%04X: the width was cached before anything asked for it", r)
		}

		// the empty cache
		first, err := f.Encode(string(r))
		if err != nil {
			t.Fatalf("Encode(%q): %v", r, err)
		}
		if want, ok := wantBytes[r]; ok && !bytes.Equal(first, want) {
			t.Errorf("Encode(%q) = % x, want % x", r, first, want)
		}
		cached, ok := font.CodepointToEncoding(f, int(r))
		if !ok || !bytes.Equal(cached, first) {
			t.Errorf("U+%04X: the cache holds % x, %v after Encode answered % x", r, cached, ok, first)
		}

		// the full one
		second, err := f.Encode(string(r))
		if err != nil {
			t.Fatalf("second Encode(%q): %v", r, err)
		}
		if !bytes.Equal(second, first) {
			t.Errorf("Encode(%q) answered % x and then % x", r, first, second)
		}

		want := widthOfCodes(t, f, string(r))
		firstWidth, err := f.StringWidth(string(r))
		if err != nil {
			t.Fatalf("StringWidth(%q): %v", r, err)
		}
		if firstWidth != want {
			t.Errorf("StringWidth(%q) = %v, want %v, the sum of the widths of its codes", r, firstWidth, want)
		}
		cachedWidth, ok := font.CodepointToWidth(f, int(r))
		if !ok || cachedWidth != firstWidth {
			t.Errorf("U+%04X: the cache holds %v, %v after StringWidth answered %v", r, cachedWidth, ok, firstWidth)
		}
		secondWidth, err := f.StringWidth(string(r))
		if err != nil {
			t.Fatalf("second StringWidth(%q): %v", r, err)
		}
		if secondWidth != firstWidth {
			t.Errorf("StringWidth(%q) answered %v and then %v", r, firstWidth, secondWidth)
		}
	}

	// a whole text is the sum of its code points, in any order of asking
	whole, err := f.StringWidth(characters)
	if err != nil {
		t.Fatalf("StringWidth(%q): %v", characters, err)
	}
	if want := widthOfCodes(t, f, characters); whole != want {
		t.Errorf("StringWidth(%q) = %v, want %v", characters, whole, want)
	}
}

// TestStandard14CodepointCaches is PDFont and PDType1Font.
//
// The bytes are WinAnsiEncoding's codes -- {0101, "A"} and {0351, "eacute"} --
// and the widths are Helvetica.afm's: H 722, e 556, l 222, o 556 and eacute
// 556.
func TestStandard14CodepointCaches(t *testing.T) {
	f, err := font.NewPDType1FontStandard14(font.Helvetica)
	if err != nil {
		t.Fatalf("Helvetica: %v", err)
	}
	checkCodepointCaches(t, f, "Aé", map[rune][]byte{'A': {0o101}, 'é': {0o351}})

	hello, err := f.StringWidth("Hello")
	if err != nil {
		t.Fatalf("StringWidth: %v", err)
	}
	if hello != 722+556+222+222+556 {
		t.Errorf("StringWidth(Hello) = %v, want %v", hello, 722+556+222+222+556)
	}
	for r, want := range map[rune]float32{'H': 722, 'e': 556, 'l': 222, 'o': 556, 'é': 556} {
		if got, ok := font.CodepointToWidth(f, int(r)); !ok || got != want {
			t.Errorf("the width cached for %q = %v, %v, want %v", r, got, ok, want)
		}
	}
}

// TestEncodeDoesNotCacheAFailure: encode(int) puts what it answers in the
// cache, and throws before it gets there where it cannot answer.
func TestEncodeDoesNotCacheAFailure(t *testing.T) {
	f, err := font.NewPDType1FontStandard14(font.Helvetica)
	if err != nil {
		t.Fatalf("Helvetica: %v", err)
	}
	// U+2603 is not a character WinAnsiEncoding holds
	for attempt := 1; attempt <= 2; attempt++ {
		if _, err := f.Encode("A\u2603"); err == nil {
			t.Fatalf("attempt %d: Encode of a snowman returned no error", attempt)
		} else if !strings.Contains(err.Error(), "U+2603") {
			t.Errorf("attempt %d: the error is %q, it should name U+2603", attempt, err)
		}
		if got, ok := font.CodepointToEncoding(f, 0x2603); ok {
			t.Errorf("attempt %d: the cache holds % x for the snowman", attempt, got)
		}
		if _, err := f.StringWidth("A\u2603"); err == nil {
			t.Fatalf("attempt %d: StringWidth of a snowman returned no error", attempt)
		}
		if got, ok := font.CodepointToWidth(f, 0x2603); ok {
			t.Errorf("attempt %d: the cache holds the width %v for the snowman", attempt, got)
		}
	}

	// a character outside the basic plane is one code point, so it is named once
	_, err = f.Encode("\U0001F600")
	if err == nil || !strings.Contains(err.Error(), "U+1F600") {
		t.Errorf("Encode of U+1F600 returned %v, want an error that names U+1F600", err)
	}
}

// TestTrueTypeCodepointCaches is PDTrueTypeFont, whose encode(int) is
// {(byte) encoding.getCode(name)} for a name WinAnsiEncoding holds.
func TestTrueTypeCodepointCaches(t *testing.T) {
	f := aTrueTypeFontWith(t, flagNonSymbolic, cos.WinAnsiEncoding)
	checkCodepointCaches(t, f, "Aé€", map[rune][]byte{'A': {0o101}, 'é': {0o351}, '€': {0o200}})
}

// TestType0CodepointCaches is PDType0Font, its own getStringWidth, and
// PDCIDFont's codeToWidth: encode(int) answers the two bytes of the GID the
// font's own (3, 1) cmap has for the code point, and getWidth(code) answers the
// /W width of that CID.
func TestType0CodepointCaches(t *testing.T) {
	document := pdmodel.NewPDDocument()
	t.Cleanup(func() { document.Close() })
	f, err := font.LoadPDType0FontSubset(document, openFont(t, liberationSans), false)
	if err != nil {
		t.Fatalf("LoadPDType0FontSubset: %v", err)
	}

	program, err := ttf.NewParser().ParseEmbedded(openFont(t, liberationSans))
	if err != nil {
		t.Fatalf("parsing LiberationSans: %v", err)
	}
	lookup, err := program.UnicodeCmapLookup(true)
	if err != nil {
		t.Fatalf("UnicodeCmapLookup: %v", err)
	}
	const characters = "Aé€Ж"
	wantBytes := map[rune][]byte{}
	for _, r := range characters {
		gid := lookup.GetGlyphID(int(r))
		if gid == 0 {
			t.Fatalf("LiberationSans has no glyph for %q", r)
		}
		wantBytes[r] = []byte{byte(gid >> 8), byte(gid)}
	}
	checkCodepointCaches(t, f, characters, wantBytes)

	// PDCIDFont.codeToWidth: filled by the first getWidth of a code, and then
	// answering the same
	descendant := f.DescendantFont()
	code := int(wantBytes['A'][0])<<8 | int(wantBytes['A'][1])
	got, ok := font.CodeToWidth(descendant, code)
	if !ok {
		t.Fatalf("the width of code %d is not cached after StringWidth asked for it", code)
	}
	width, err := f.Width(code)
	if err != nil {
		t.Fatalf("Width(%d): %v", code, err)
	}
	if got != width {
		t.Errorf("the width cached for code %d is %v, Width answers %v", code, got, width)
	}
	if again, err := f.Width(code); err != nil || again != width {
		t.Errorf("Width(%d) answered %v and then %v, %v", code, width, again, err)
	}
	if _, ok := font.CodeToWidth(descendant, 0xFFFF); ok {
		t.Error("the width of code 0xFFFF is cached before anything asked for it")
	}
}

// TestType1CCodepointCaches is PDType1CFont, which measures a code point as
// cffFont.getWidth(name) rather than through getWidth(code), and encodes it
// through the encoding of the font.
//
// PDFBOX-5920-...-spaces-reduced.pdf has a subset of FreightSans-Book as a
// Type1C font. Its /Encoding is MacRomanEncoding with a /Differences array that
// starts at code 1 and names space, quotesingle, ..., so that H is code 23, e is
// 41, l is 47 and o is 50, and its /Widths array gives those four 654, 470, 206
// and 531. The CFF gives the same widths (CFFType1Font.GetWidth), which the test
// checks before it relies on them. There is no glyph for G in the subset, and
// G is not in /Differences.
func TestType1CCodepointCaches(t *testing.T) {
	document, err := pdfbox.LoadPDF(inputResourceDir +
		"PDFBOX-5920-4MQTG6ZXOYSMTQ444KGQOVC6ZFQHWFNY-spaces-reduced.pdf")
	if err != nil {
		t.Fatalf("loading the document: %v", err)
	}
	defer document.Close()
	loaded, err := document.Page(0).Resources().GetFont(cos.GetPDFName("T1_1"))
	if err != nil {
		t.Fatalf("reading the font: %v", err)
	}
	f, ok := loaded.(*font.PDType1CFont)
	if !ok {
		t.Fatalf("the font is %T, want a PDType1CFont", loaded)
	}
	cff := f.CFFType1Font()
	if cff == nil {
		t.Fatal("the font has no embedded CFF")
	}
	for name, want := range map[string]float32{"H": 654, "e": 470, "l": 206, "o": 531} {
		if got, err := cff.GetWidth(name); err != nil || got != want {
			t.Fatalf("the CFF width of %s is %v, %v, this test expects %v", name, got, err, want)
		}
	}

	// the empty cache and then the full one
	for attempt := 1; attempt <= 2; attempt++ {
		got, err := f.StringWidth("Hello")
		if err != nil {
			t.Fatalf("attempt %d: StringWidth(Hello): %v", attempt, err)
		}
		if want := float32(654 + 470 + 206 + 206 + 531); got != want {
			t.Errorf("attempt %d: StringWidth(Hello) = %v, want %v", attempt, got, want)
		}
		for r, want := range map[rune]float32{'H': 654, 'e': 470, 'l': 206, 'o': 531} {
			if cached, ok := font.CodepointToWidth(f, int(r)); !ok || cached != want {
				t.Errorf("attempt %d: the width cached for %q = %v, %v, want %v", attempt, r, cached, ok, want)
			}
		}
	}

	// no glyph for G: an error that names the code point and the glyph, and no
	// width cached for it. H, which came first, stays cached.
	for attempt := 1; attempt <= 2; attempt++ {
		_, err := f.StringWidth("HG")
		if err == nil || !strings.Contains(err.Error(), "U+0047 ('G')") {
			t.Errorf("attempt %d: StringWidth(HG) returned %v, want an error for U+0047 ('G')", attempt, err)
		}
		if got, ok := font.CodepointToWidth(f, 'G'); ok {
			t.Errorf("attempt %d: the cache holds the width %v for G", attempt, got)
		}
	}
	_, err = f.StringWidth("\U0001F600")
	if err == nil || !strings.Contains(err.Error(), "U+1F600") {
		t.Errorf("StringWidth of U+1F600 returned %v, want an error that names U+1F600", err)
	}

	// encode(int)
	for attempt := 1; attempt <= 2; attempt++ {
		got, err := f.Encode("H")
		if err != nil {
			t.Fatalf("attempt %d: Encode(H): %v", attempt, err)
		}
		if !bytes.Equal(got, []byte{23}) {
			t.Errorf("attempt %d: Encode(H) = % x, want 23", attempt, got)
		}
		if cached, ok := font.CodepointToEncoding(f, 'H'); !ok || !bytes.Equal(cached, []byte{23}) {
			t.Errorf("attempt %d: the encoding cached for H is % x, %v", attempt, cached, ok)
		}
	}
	for attempt := 1; attempt <= 2; attempt++ {
		_, err := f.Encode("G")
		if err == nil || !strings.Contains(err.Error(), "No glyph for U+0047") {
			t.Errorf("attempt %d: Encode(G) returned %v, want 'No glyph for U+0047'", attempt, err)
		}
		if got, ok := font.CodepointToEncoding(f, 'G'); ok {
			t.Errorf("attempt %d: the cache holds % x for G", attempt, got)
		}
	}
}
