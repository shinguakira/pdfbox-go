package cmap

import (
	"fmt"
	"strings"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfio"
)

// Port of org.apache.fontbox.cmap.TestCMapParser.

const cmapFixture = "../../../fontbox/src/test/resources/cmap/"

// parseFixture parses one of the CMaps under the Java test resources.
func parseFixture(t *testing.T, parser *Parser, name string) *CMap {
	t.Helper()
	source, err := pdfio.OpenBufferedFile(cmapFixture + name)
	if err != nil {
		t.Fatalf("opening %s: %v", name, err)
	}
	cMap, err := parser.Parse(source)
	if err != nil {
		t.Fatalf("parsing %s: %v", name, err)
	}
	return cMap
}

// TestParserLookup checks whether the parser and the resulting mapping is
// working correct.
func TestParserLookup(t *testing.T) {
	cMap := parseFixture(t, NewParser(), "CMapTest")

	// char mappings
	charCases := []struct {
		bytes []byte
		want  string
		why   string
	}{
		{[]byte{0, 1}, "A", "bytes 00 01 from bfrange <0001> <0005> <0041>"},
		{[]byte{1, 0}, "0", "bytes 01 00 from bfrange <0100> <0109> <0030>"},
		{[]byte{1, 32}, "P", "bytes 01 00 from bfrange <0100> <0109> <0030>"},
		{[]byte{1, 33}, "R", "bytes 01 00 from bfrange <0100> <0109> <0030>"},
		{[]byte{0, 10}, "*", "bytes 00 0A from bfchar <000A> <002A>"},
		{[]byte{1, 10}, "+", "bytes 01 0A from bfchar <010A> <002B>"},
	}
	for _, c := range charCases {
		if got, _ := cMap.ToUnicodeBytes(c.bytes); got != c.want {
			t.Errorf("ToUnicode(%v) = %q, want %q -- %s", c.bytes, got, c.want, c.why)
		}
	}

	// CID mappings
	cidCases := []struct {
		bytes []byte
		want  int
		why   string
	}{
		{[]byte{0, 65}, 65, "CID 65 from cidrange <0000> <00ff> 0 "},
		{[]byte{1, 24}, 0x0118, "CID 280 from cidrange <0100> <01ff> 256"},
		{[]byte{2, 8}, 0x0208, "CID 520 from cidchar <0208> 520"},
		{[]byte{1, 0x2c}, 0x12C, "CID 300 from cidrange <0300> <0300> 300"},
	}
	for _, c := range cidCases {
		if got := cMap.ToCIDBytes(c.bytes); got != c.want {
			t.Errorf("ToCID(%v) = %d, want %d -- %s", c.bytes, got, c.want, c.why)
		}
	}
}

func TestIdentity(t *testing.T) {
	cMap, err := NewParser().ParsePredefined("Identity-H")
	if err != nil {
		t.Fatalf("ParsePredefined(Identity-H): %v", err)
	}
	cases := []struct {
		bytes []byte
		want  int
		why   string
	}{
		{[]byte{0, 65}, 65, "Indentity-H CID 65"},
		{[]byte{0x30, 0x39}, 12345, "Indentity-H CID 12345"},
		{[]byte{0xFF, 0xFF}, 0xFFFF, "Indentity-H CID 0xFFFF"},
	}
	for _, c := range cases {
		if got := cMap.ToCIDBytes(c.bytes); got != c.want {
			t.Errorf("ToCID(%v) = %d, want %d -- %s", c.bytes, got, c.want, c.why)
		}
	}
}

func TestUniJISUTF16H(t *testing.T) {
	cMap, err := NewParser().ParsePredefined("UniJIS-UTF16-H")
	if err != nil {
		t.Fatalf("ParsePredefined(UniJIS-UTF16-H): %v", err)
	}

	// the next 3 cases demonstrate the issue of possible false result values
	// of CMap.toCID(int code)
	if got := cMap.ToCID(0xb1); got != 694 {
		t.Errorf("ToCID(0xb1) = %d, want 694 -- UniJIS-UTF16-H CID 0xb1 -> 694", got)
	}
	if got := cMap.ToCIDLength(0xb1, 1); got == 694 {
		t.Error("ToCID(0xb1, 1) = 694, want anything else -- UniJIS-UTF16-H CID 0xb1 -> 694")
	}
	if got := cMap.ToCIDLength(0xb1, 2); got != 694 {
		t.Errorf("ToCID(0xb1, 2) = %d, want 694 -- UniJIS-UTF16-H CID 0x00b1 -> 694", got)
	}

	cases := []struct {
		bytes []byte
		want  int
		why   string
	}{
		// 1:1 cid char mapping
		{[]byte{0x00, 0xb1}, 694, "UniJIS-UTF16-H CID 0x00b1 -> 694"},
		{[]byte{0xd8, 0x50, 0xdc, 0x4b}, 20168, "UniJIS-UTF16-H CID 0xd850dc4b -> 20168"},
		// cid range mapping
		{[]byte{0x54, 0x34}, 19223, "UniJIS-UTF16-H CID 0x5434 -> 19223"},
		{[]byte{0xd8, 0x3c, 0xdd, 0x12}, 10006, "UniJIS-UTF16-H CID 0xd83cdd12 -> 10006"},
	}
	for _, c := range cases {
		if got := cMap.ToCIDBytes(c.bytes); got != c.want {
			t.Errorf("ToCID(%v) = %d, want %d -- %s", c.bytes, got, c.want, c.why)
		}
	}
}

func TestUniJISUCS2H(t *testing.T) {
	cMap, err := NewParser().ParsePredefined("UniJIS-UCS2-H")
	if err != nil {
		t.Fatalf("ParsePredefined(UniJIS-UCS2-H): %v", err)
	}
	if got := cMap.ToCIDBytes([]byte{0, 65}); got != 34 {
		t.Errorf("ToCID([0 65]) = %d, want 34 -- UniJIS-UCS2-H CID 65 -> 34", got)
	}
}

func TestAdobeGB1UCS2(t *testing.T) {
	cMap, err := NewParser().ParsePredefined("Adobe-GB1-UCS2")
	if err != nil {
		t.Fatalf("ParsePredefined(Adobe-GB1-UCS2): %v", err)
	}
	if got, _ := cMap.ToUnicodeBytes([]byte{0, 0x11}); got != "0" {
		t.Errorf("ToUnicode([0 0x11]) = %q, want %q -- Adobe-GB1-UCS2 CID 0x11 maps to zero",
			got, "0")
	}
}

// TestParserWithPoorWhitespace tests the parser against a valid, but poorly
// formatted CMap file.
func TestParserWithPoorWhitespace(t *testing.T) {
	if cMap := parseFixture(t, NewParser(), "CMapNoWhitespace"); cMap == nil {
		t.Error("Failed to parse nasty CMap file")
	}
}

func TestParserWithMalformedbfrange1(t *testing.T) {
	cMap := parseFixture(t, NewParser(), "CMapMalformedbfrange1")
	if cMap == nil {
		t.Fatal("Failed to parse malformed CMap file")
	}

	if got, _ := cMap.ToUnicodeBytes([]byte{0, 1}); got != "A" {
		t.Errorf("ToUnicode([0 1]) = %q, want %q -- bytes 00 01 from bfrange <0001> <0009> <0041>",
			got, "A")
	}
	if got, ok := cMap.ToUnicodeBytes([]byte{1, 0}); ok {
		t.Errorf("ToUnicode([1 0]) = %q, want no mapping", got)
	}
}

func TestParserWithMalformedbfrange2(t *testing.T) {
	cMap := parseFixture(t, NewParser(), "CMapMalformedbfrange2")
	if cMap == nil {
		t.Fatal("Failed to parse malformed CMap file")
	}

	if got, _ := cMap.ToUnicodeBytes([]byte{0, 1}); got != "0" {
		t.Errorf("ToUnicode([0 1]) = %q, want %q -- bytes 00 01 from bfrange <0001> <0009> <0030>",
			got, "0")
	}
	if got, _ := cMap.ToUnicodeBytes([]byte{2, 0x32}); got != "A" {
		t.Errorf("ToUnicode([2 0x32]) = %q, want %q -- bytes 02 32 from bfrange <0232> <0432> <0041>",
			got, "A")
	}

	// check border values for non strict mode
	if _, ok := cMap.ToUnicodeBytes([]byte{2, 0xF0}); !ok {
		t.Error("ToUnicode([2 0xF0]) has no mapping, want one")
	}
	if _, ok := cMap.ToUnicodeBytes([]byte{2, 0xF1}); !ok {
		t.Error("ToUnicode([2 0xF1]) has no mapping, want one")
	}

	// use strict mode
	cMap = parseFixture(t, NewParserStrict(true), "CMapMalformedbfrange2")
	// check border values for strict mode
	if _, ok := cMap.ToUnicodeBytes([]byte{2, 0xF0}); !ok {
		t.Error("in strict mode ToUnicode([2 0xF0]) has no mapping, want one")
	}
	if got, ok := cMap.ToUnicodeBytes([]byte{2, 0xF1}); ok {
		t.Errorf("in strict mode ToUnicode([2 0xF1]) = %q, want no mapping", got)
	}
}

func TestPredefinedMap(t *testing.T) {
	cMap, err := NewParser().ParsePredefined("Adobe-Korea1-UCS2")
	if err != nil {
		t.Fatalf("Failed to parse predefined CMap Adobe-Korea1-UCS2: %v", err)
	}

	if got := cMap.Name(); got != "Adobe-Korea1-UCS2" {
		t.Errorf("wrong CMap name: %q", got)
	}
	if got := cMap.WMode(); got != 0 {
		t.Errorf("wrong WMode: %d", got)
	}
	if cMap.HasCIDMappings() {
		t.Error("HasCIDMappings() = true, want false")
	}
	if !cMap.HasUnicodeMappings() {
		t.Error("HasUnicodeMappings() = false, want true")
	}

	if _, err := NewParser().ParsePredefined("Identity-V"); err != nil {
		t.Errorf("Failed to parse predefined CMap Identity-V: %v", err)
	}
}

func TestIdentitybfrange(t *testing.T) {
	// use strict mode
	cMap := parseFixture(t, NewParserStrict(true), "Identitybfrange")
	if got := cMap.Name(); got != "Adobe-Identity-UCS" {
		t.Errorf("wrong CMap name: %q", got)
	}

	cases := []struct {
		bytes []byte
		why   string
	}{
		{[]byte{0, 65}, "Indentity 0x0048"},
		{[]byte{0x30, 0x39}, "Indentity 0x3039"},
		// check border values for strict mode
		{[]byte{0x30, 0xFF}, "Indentity 0x30FF"},
		{[]byte{0x31, 0x00}, "Indentity 0x3100"},
		{[]byte{0xFF, 0xFF}, "Indentity 0xFFFF"},
	}
	for _, c := range cases {
		want := decodeUTF16BE(c.bytes)
		if got, _ := cMap.ToUnicodeBytes(c.bytes); got != want {
			t.Errorf("ToUnicode(%v) = %q, want %q -- %s", c.bytes, got, want, c.why)
		}
	}
}

// TestBadIncrement checks that parsing a CMap with empty byte arrays in bfrange
// does not fail. Empty hex strings produce zero-length byte arrays, causing
// increment to be called with position -1.
func TestBadIncrement(t *testing.T) {
	cmapData := []byte("1 beginbfrange\n<> <> <2223>\nendbfrange")
	cmap, err := NewParser().Parse(pdfio.NewReadBufferBytes(cmapData))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if cmap == nil {
		t.Error("Parse returned no CMap")
	}
}

// assertEqualsInt is JUnit's assertEquals(expected, actual, message).
func assertEqualsInt(t *testing.T, expected, actual int, message string) {
	t.Helper()
	if actual != expected {
		t.Errorf("%s: expected <%d> but was <%d>", message, expected, actual)
	}
}

// parsePredefined parses one of the predefined CMaps with a parser of its own,
// as the Java tests do with `new CMapParser().parsePredefined(name)`.
func parsePredefined(t *testing.T, name string) *CMap {
	t.Helper()
	cMap, err := NewParser().ParsePredefined(name)
	if err != nil {
		t.Fatalf("Failed to parse predefined CMap %s: %v", name, err)
	}
	return cMap
}

// TestUseCmapOwnMappingsWin checks that a CMap that redefines a code it
// inherits through usecmap wins over the CMap it uses.
//
// ETenms-B5-H exists only to do that: it uses ETen-B5-H and then remaps
// 0x20-0x7E to the proportional latin CIDs 1-95, where the parent maps them to
// the full width forms at 13648+.
func TestUseCmapOwnMappingsWin(t *testing.T) {
	parent := parsePredefined(t, "ETen-B5-H")
	assertEqualsInt(t, 13681, parent.ToCIDLength(0x41, 1), "ETen-B5-H maps 0x41 to the full width form")

	cMap := parsePredefined(t, "ETenms-B5-H")
	assertEqualsInt(t, 34, cMap.ToCIDLength(0x41, 1), "ETenms-B5-H overrides 0x41 to the proportional form")
	assertEqualsInt(t, 1, cMap.ToCIDLength(0x20, 1), "ETenms-B5-H overrides 0x20 to the proportional form")

	// codes the CMap does not redefine still come from the one it uses
	assertEqualsInt(t, parent.ToCIDBytes([]byte{0xA1, 0x40}),
		cMap.ToCIDBytes([]byte{0xA1, 0x40}), "an inherited code is unaffected")

	// the byte[] overload repeats the lookup order of the int one, so check the
	// override there too
	assertEqualsInt(t, 13681, parent.ToCIDBytes([]byte{0x41}), "parent.toCID(new byte[] { 0x41 })")
	assertEqualsInt(t, 34, cMap.ToCIDBytes([]byte{0x41}),
		"the byte[] overload has to prefer the CMap's own mapping as well")

	// UniJIS-UCS2-HW-H likewise overrides its parent's proportional latin with
	// the half width forms
	halfWidth := parsePredefined(t, "UniJIS-UCS2-HW-H")
	assertEqualsInt(t, 34, parsePredefined(t, "UniJIS-UCS2-H").ToCIDLength(0x41, 2),
		"UniJIS-UCS2-H maps 0x0041 to the proportional form")
	assertEqualsInt(t, 264, halfWidth.ToCIDLength(0x41, 2),
		"UniJIS-UCS2-HW-H overrides 0x0041 to the half width form")
}

// TestUseCmapChainKeepsNearestMapping checks that the override survives a chain
// of usecmap: ETenms-B5-V uses ETenms-B5-H, which in turn uses ETen-B5-H. A code
// that only the middle CMap redefines has to keep that redefinition.
func TestUseCmapChainKeepsNearestMapping(t *testing.T) {
	cMap := parsePredefined(t, "ETenms-B5-V")

	assertEqualsInt(t, 1, cMap.WMode(), "ETenms-B5-V is vertical")
	assertEqualsInt(t, 34, cMap.ToCIDLength(0x41, 1),
		"ETenms-B5-V inherits the proportional override from ETenms-B5-H, not ETen-B5-H")
}

// TestUseCmapOwnMappingsBeatInheritedRanges checks that both kinds of mapping a
// CMap declares beat the ranges it inherits. ETenms-B5-V declares six cidchars
// and twelve cidranges for the punctuation whose vertical form differs, on top
// of the horizontal forms it inherits from ETenms-B5-H and ETen-B5-H.
//
// The cidchars were already resolved correctly before this was fixed, a cidchar
// being consulted ahead of any range either way, so they are here as a guard
// rather than as a second reproducer.
func TestUseCmapOwnMappingsBeatInheritedRanges(t *testing.T) {
	horizontal := parsePredefined(t, "ETenms-B5-H")
	vertical := parsePredefined(t, "ETenms-B5-V")

	// the horizontal forms come from an inherited range in both CMaps
	assertEqualsInt(t, 110, horizontal.ToCIDLength(0xA14B, 2), "ETenms-B5-H 0xA14B")
	assertEqualsInt(t, 111, horizontal.ToCIDLength(0xA14C, 2), "ETenms-B5-H 0xA14C")
	assertEqualsInt(t, 121, horizontal.ToCIDLength(0xA156, 2), "ETenms-B5-H 0xA156")

	// ETenms-B5-V's own cidchars replace them with the vertical forms
	assertEqualsInt(t, 13646, vertical.ToCIDLength(0xA14B, 2), "own cidchar has to beat the inherited range")
	assertEqualsInt(t, 109, vertical.ToCIDLength(0xA14C, 2), "own cidchar has to beat the inherited range")
	assertEqualsInt(t, 312, vertical.ToCIDLength(0xA156, 2), "own cidchar has to beat the inherited range")

	// and its own cidranges likewise, two usecmap levels down
	assertEqualsInt(t, 128, horizontal.ToCIDLength(0xA15D, 2), "ETenms-B5-H 0xA15D")
	assertEqualsInt(t, 130, vertical.ToCIDLength(0xA15D, 2), "own cidrange has to beat the inherited range")
}

// TestUseCmapOnlyInheritedMappings checks Identity-V, the one predefined CMap
// that declares no cid mappings at all, it only uses Identity-H. Every lookup
// it answers is therefore an inherited one, which also makes it the case that
// proves hasCIDMappings has to account for what a CMap inherited.
func TestUseCmapOnlyInheritedMappings(t *testing.T) {
	cMap := parsePredefined(t, "Identity-V")

	assertEqualsInt(t, 1, cMap.WMode(), "Identity-V is vertical")
	if !cMap.HasCIDMappings() {
		t.Error("Identity-V has cid mappings, all of them inherited")
	}

	assertEqualsInt(t, 65, cMap.ToCIDBytes([]byte{0, 65}), "Identity-V CID 65")
	assertEqualsInt(t, 12345, cMap.ToCIDBytes([]byte{0x30, 0x39}), "Identity-V CID 12345")
	assertEqualsInt(t, 0xFFFF, cMap.ToCIDBytes([]byte{0xFF, 0xFF}), "Identity-V CID 0xFFFF")
	assertEqualsInt(t, 12345, cMap.ToCIDLength(0x3039, 2), "Identity-V CID 12345")
}

// TestUseCmapDoesNotShareMappingsWithTheUsedCMap checks that a CMap holds on to
// the CMaps it uses rather than copying their mappings, so it must never write
// into one: adding a mapping to the importing CMap must not reach back into the
// used one.
func TestUseCmapDoesNotShareMappingsWithTheUsedCMap(t *testing.T) {
	used := newCMap()
	used.addCIDMapping([]byte{0x41}, 100)
	used.addCIDRange([]byte{0x50}, []byte{0x5F}, 200)

	cMap := newCMap()
	cMap.useCmap(used)
	assertEqualsInt(t, 100, cMap.ToCIDLength(0x41, 1), "the mapping is inherited")
	assertEqualsInt(t, 205, cMap.ToCIDLength(0x55, 1), "the range is inherited")

	cMap.addCIDMapping([]byte{0x41}, 300)
	cMap.addCIDRange([]byte{0x50}, []byte{0x5F}, 400)

	assertEqualsInt(t, 300, cMap.ToCIDLength(0x41, 1), "the CMap's own mapping wins")
	assertEqualsInt(t, 405, cMap.ToCIDLength(0x55, 1), "the CMap's own range wins")
	assertEqualsInt(t, 100, used.ToCIDLength(0x41, 1), "the used CMap must not have been modified")
	assertEqualsInt(t, 205, used.ToCIDLength(0x55, 1), "the used CMap must not have been modified")
}

// TestUseCmapOwnRangeBeatsInheritedChar checks that everything a CMap declares
// outranks everything it inherits, so a cidrange of its own has to beat an
// inherited cidchar too, not just an inherited cidrange. No predefined CMap
// pairs the two that way round, hence the hand built pair here.
func TestUseCmapOwnRangeBeatsInheritedChar(t *testing.T) {
	used := newCMap()
	used.addCIDMapping([]byte{0x41}, 100)

	cMap := newCMap()
	cMap.useCmap(used)
	cMap.addCIDRange([]byte{0x40}, []byte{0x4F}, 200)

	assertEqualsInt(t, 201, cMap.ToCIDLength(0x41, 1), "the CMap's own range has to beat the inherited char")
	assertEqualsInt(t, 200, cMap.ToCIDLength(0x40, 1), "a code the used CMap says nothing about")
	assertEqualsInt(t, 100, used.ToCIDLength(0x41, 1), "the used CMap must not have been modified")
}

// TestUseCmapNearerCMapWins checks that a usecmap chain is resolved nearest
// first: a CMap is asked for its own mappings, and only if it has none for the
// code does it pass the question on to the CMap it uses. So a range in the
// nearer CMap outranks a cidchar in the one behind it, even though a cidchar
// outranks a range within a single CMap.
func TestUseCmapNearerCMapWins(t *testing.T) {
	far := newCMap()
	far.addCIDMapping([]byte{0x41}, 100)

	near := newCMap()
	near.useCmap(far)
	near.addCIDRange([]byte{0x40}, []byte{0x4F}, 200)

	cMap := newCMap()
	cMap.useCmap(near)

	assertEqualsInt(t, 201, cMap.ToCIDLength(0x41, 1),
		"the nearer CMap's range has to beat the farther CMap's cidchar")
	assertEqualsInt(t, 100, far.ToCIDLength(0x41, 1), "a used CMap answers for itself unchanged")
}

// TestUseCmapNestedToFiveLevels checks that "CMap files can be nested to five
// levels", so a redefinition has to survive that depth, and each level has to be
// able to redefine what the level below it declared.
func TestUseCmapNestedToFiveLevels(t *testing.T) {
	cMap := newCMap()
	cMap.addCIDMapping([]byte{0x01}, 10)
	for level := 2; level <= 5; level++ {
		nested := newCMap()
		nested.useCmap(cMap)
		// redefine the code the level below just defined, and add one of its own
		nested.addCIDMapping([]byte{byte(level - 1)}, 10*level)
		nested.addCIDMapping([]byte{byte(level)}, 10*level)
		cMap = nested
	}

	if !cMap.HasCIDMappings() {
		t.Error("HasCIDMappings() = false, want true")
	}
	// every code but the last was redefined one level up, the last one wasn't
	assertEqualsInt(t, 20, cMap.ToCIDLength(0x01, 1), "code 0x01")
	assertEqualsInt(t, 30, cMap.ToCIDLength(0x02, 1), "code 0x02")
	assertEqualsInt(t, 40, cMap.ToCIDLength(0x03, 1), "code 0x03")
	assertEqualsInt(t, 50, cMap.ToCIDLength(0x04, 1), "code 0x04")
	assertEqualsInt(t, 50, cMap.ToCIDLength(0x05, 1), "code 0x05")
}

// TestUseCmapPassesThroughEmptyLevels checks that a CMap with no cid mappings of
// its own answers with the ones of the CMap it uses, five levels down if need
// be. Identity-V is the predefined case of this, TestUseCmapOnlyInheritedMappings
// covers that one.
func TestUseCmapPassesThroughEmptyLevels(t *testing.T) {
	cMap := newCMap()
	cMap.addCIDMapping([]byte{0x41}, 100)
	for level := 2; level <= 5; level++ {
		nested := newCMap()
		nested.useCmap(cMap)
		cMap = nested
	}

	if !cMap.HasCIDMappings() {
		t.Error("the mappings are five levels down but they are there")
	}
	assertEqualsInt(t, 100, cMap.ToCIDLength(0x41, 1), "code 0x41")
	assertEqualsInt(t, 0, cMap.ToCIDLength(0x42, 1), "a code no level in the chain maps")
}

// TestUseCmapSeveralUsedCMaps checks that, the specification giving a CMap one
// usecmap, nothing breaks if a file carries more than one. Every used CMap is
// kept, and they are asked in the order they were declared.
func TestUseCmapSeveralUsedCMaps(t *testing.T) {
	first := newCMap()
	first.addCIDMapping([]byte{0x41}, 100)
	first.addCIDMapping([]byte{0x42}, 101)

	second := newCMap()
	second.addCIDMapping([]byte{0x42}, 200)
	second.addCIDMapping([]byte{0x43}, 201)

	cMap := newCMap()
	cMap.useCmap(first)
	cMap.useCmap(second)
	cMap.addCIDMapping([]byte{0x41}, 300)

	assertEqualsInt(t, 300, cMap.ToCIDLength(0x41, 1), "the CMap's own mapping beats both")
	assertEqualsInt(t, 101, cMap.ToCIDLength(0x42, 1), "a code both used CMaps map comes from the first")
	assertEqualsInt(t, 201, cMap.ToCIDLength(0x43, 1), "a code only the second maps still resolves")
	assertEqualsInt(t, 0, cMap.ToCIDLength(0x44, 1), "a code none of them maps")
}

// TestUseCmapOwnMappingToCidZeroIsNotAFallthrough checks that CID 0, the
// .notdef glyph, which a CMap may map a code to deliberately, is a mapping and
// not the absence of one, so it has to outrank whatever the CMap it uses says
// about the code.
func TestUseCmapOwnMappingToCidZeroIsNotAFallthrough(t *testing.T) {
	used := newCMap()
	used.addCIDRange([]byte{0x00}, []byte{0xFF}, 500)

	cMap := newCMap()
	cMap.useCmap(used)
	cMap.addCIDRange([]byte{0x41}, []byte{0x41}, 0)

	assertEqualsInt(t, 0, cMap.ToCIDLength(0x41, 1), "the CMap's own .notdef has to win")
	assertEqualsInt(t, 0, cMap.ToCIDBytes([]byte{0x41}), "the byte[] overload as well")
	assertEqualsInt(t, 566, cMap.ToCIDLength(0x42, 1), "a code it doesn't redefine still comes from the parent")
	assertEqualsInt(t, 565, used.ToCIDLength(0x41, 1), "the used CMap answers for itself unchanged")
}

// TestToCidZeroAtShortestLengthStopsTheLengthProbing checks that the length
// guessing overload probes the code lengths shortest first. A code mapped to CID
// 0 at the shortest length is mapped, so the probing stops there rather than
// running on to a longer length that happens to map the same value to something
// else.
func TestToCidZeroAtShortestLengthStopsTheLengthProbing(t *testing.T) {
	cMap := newCMap()
	cMap.addCIDMapping([]byte{0x41}, 0)
	cMap.addCIDMapping([]byte{0x00, 0x41}, 700)

	assertEqualsInt(t, 0, cMap.ToCIDLength(0x41, 1), "the one byte code maps to .notdef")
	assertEqualsInt(t, 700, cMap.ToCIDLength(0x41, 2), "the two byte code maps to 700")
	assertEqualsInt(t, 0, cMap.ToCID(0x41), "the shortest length maps the code, so that is the answer")
}

// TestUseCmapOwnRangeBeatsInheritedCharOfTwoBytes is not in TestCMapParser.java.
// It is TestUseCmapOwnRangeBeatsInheritedChar with two byte codes: the parent
// has `begincidchar <0041> 7`, the CMap using it `begincidrange <0000> <00FF>
// 100`. The expected values are what Java's CMap answers on the same calls,
// read by running it.
func TestUseCmapOwnRangeBeatsInheritedCharOfTwoBytes(t *testing.T) {
	parent := newCMap()
	parent.addCIDMapping([]byte{0x00, 0x41}, 7)

	cMap := newCMap()
	cMap.useCmap(parent)
	cMap.addCIDRange([]byte{0x00, 0x00}, []byte{0x00, 0xFF}, 100)

	assertEqualsInt(t, 165, cMap.ToCIDLength(0x41, 2), "toCID(int, int)")
	assertEqualsInt(t, 165, cMap.ToCID(0x41), "toCID(int)")
	assertEqualsInt(t, 165, cMap.ToCIDBytes([]byte{0x00, 0x41}), "toCID(byte[])")
	assertEqualsInt(t, 7, parent.ToCIDLength(0x41, 2), "the used CMap answers for itself unchanged")
}

// TestUseCmapInheritedCodeLengthsAreProbed is not in TestCMapParser.java. A CMap
// whose only mappings are inherited has to probe the code lengths of the CMap it
// uses, which toCID(int) does through the lengths the two CMaps share. The
// expected values are what Java's CMap answers on the same calls, read by
// running it.
func TestUseCmapInheritedCodeLengthsAreProbed(t *testing.T) {
	parent := newCMap()
	parent.addCIDMapping([]byte{0x00, 0x41}, 7)

	cMap := newCMap()
	if cMap.HasCIDMappings() {
		t.Error("an empty CMap has cid mappings")
	}
	assertEqualsInt(t, 0, cMap.ToCID(0x41), "an empty CMap answers 0")

	cMap.useCmap(parent)
	if !cMap.HasCIDMappings() {
		t.Error("a CMap that uses one with cid mappings has none")
	}
	assertEqualsInt(t, 7, cMap.ToCID(0x41), "toCID(int)")
	assertEqualsInt(t, 7, cMap.ToCIDBytes([]byte{0x00, 0x41}), "toCID(byte[])")
}

// TestHugeBfrange checks that a single bfrange entry must not span more than
// 65536 codes, otherwise an entry spanning the whole 4-byte code space would
// create billions of mappings.
func TestHugeBfrange(t *testing.T) {
	cmapData := []byte("1 beginbfrange\n<00000000> <0001ffff> <00000041>\nendbfrange")
	cMap, err := NewParser().Parse(pdfio.NewReadBufferBytes(cmapData))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if _, ok := cMap.ToUnicodeBytes([]byte{0, 0, 0, 0}); !ok {
		t.Error("ToUnicode([0 0 0 0]) has no mapping, want one")
	}
	if _, ok := cMap.ToUnicodeBytes([]byte{0, 0, 0xFF, 0xFF}); !ok {
		t.Error("ToUnicode([0 0 255 255]) has no mapping, want one")
	}
	if got, ok := cMap.ToUnicodeBytes([]byte{0, 1, 0, 0}); ok {
		t.Errorf("ToUnicode([0 1 0 0]) = %q, want no mapping", got)
	}
}

// TestManyLargeBfranges checks that many large bfrange entries must not add up
// to an unlimited number of mappings.
func TestManyLargeBfranges(t *testing.T) {
	var cmapData strings.Builder
	cmapData.WriteString("5 beginbfrange\n")
	for i := 0; i < 5; i++ {
		fmt.Fprintf(&cmapData, "<000%d0000> <000%dffff> <0000>\n", i, i)
	}
	cmapData.WriteString("endbfrange")
	cMap, err := NewParser().Parse(pdfio.NewReadBufferBytes([]byte(cmapData.String())))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if _, ok := cMap.ToUnicodeBytes([]byte{0, 3, 0xFF, 0xFF}); !ok {
		t.Error("ToUnicode([0 3 255 255]) has no mapping, want one")
	}
	if got, ok := cMap.ToUnicodeBytes([]byte{0, 4, 0, 0}); ok {
		t.Errorf("ToUnicode([0 4 0 0]) = %q, want no mapping", got)
	}
}

// TestBfrangeSingleByteDestinationOverflow checks that a single byte destination
// must end the bfrange entry when it overflows instead of starting again at 0.
func TestBfrangeSingleByteDestinationOverflow(t *testing.T) {
	cmapData := []byte("1 beginbfrange\n<00> <ff> <f0>\nendbfrange")
	cMap, err := NewParser().Parse(pdfio.NewReadBufferBytes(cmapData))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if _, ok := cMap.ToUnicodeBytes([]byte{0x0F}); !ok {
		t.Error("ToUnicode([15]) has no mapping, want one")
	}
	if got, ok := cMap.ToUnicodeBytes([]byte{0x10}); ok {
		t.Errorf("ToUnicode([16]) = %q, want no mapping", got)
	}
}

// TestToCidZeroAtLengthOneIsNotOverriddenByLengthTwo is not in TestCMapParser.java.
// It is TestToCidZeroAtShortestLengthStopsTheLengthProbing with the numbers of
// the audit input that found the difference: the code 0x41 maps to CID 0 at
// one byte and to CID 5 at two. The expected values are what Java's CMap
// answers on the same calls, read by running it.
func TestToCidZeroAtLengthOneIsNotOverriddenByLengthTwo(t *testing.T) {
	cMap := newCMap()
	cMap.addCIDMapping([]byte{0x41}, 0)
	cMap.addCIDMapping([]byte{0x00, 0x41}, 5)

	assertEqualsInt(t, 0, cMap.ToCID(0x41), "the shortest length maps the code, so that is the answer")
	assertEqualsInt(t, 0, cMap.ToCIDLength(0x41, 1), "the one byte code maps to .notdef")
	assertEqualsInt(t, 5, cMap.ToCIDLength(0x41, 2), "the two byte code maps to 5")
}
