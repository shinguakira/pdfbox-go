package ttf

// Java has no test for TrueTypeFont.parseUniName, which is private, nor for the
// uniXXXX names nameToGID reads through it. The expected values here are what
// the Java answers, read by running it (JDK 11): a verbatim copy of
// parseUniName for the first test, and TrueTypeFont.nameToGID on
// LiberationSans-Regular.ttf for the second.

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfio"
)

// TestParseUniName checks that a uniXXXX name is read the way Java reads it.
//
// Java counts the UTF-16 units of the name, so the length that has to be seven
// is not the number of bytes. Its Integer.parseInt takes a sign, and every digit
// Character.digit takes: the decimal digits of other scripts, and the fullwidth
// Latin letters. A negative value is cast to a char, which keeps its low 16 bits,
// so the one that `-` makes is a code point of the private use and specials
// blocks rather than the replacement character.
func TestParseUniName(t *testing.T) {
	cases := []struct {
		name string
		want int
		why  string
	}{
		{"uni0041", 0x41, ""},
		{"uni0061", 0x61, ""},
		{"uni00A0", 0xA0, ""},
		{"uni0000", 0, ""},
		{"uniABCD", 0xABCD, ""},
		{"uniE000", 0xE000, "the first code after the surrogates"},
		{"uniFFFF", 0xFFFF, ""},
		{"uniD800", -1, "a surrogate is not taken"},
		{"uniDFFF", -1, "a surrogate is not taken"},
		{"uni+041", 0x41, "parseInt takes a plus sign"},
		{"uni+000", 0, ""},
		{"uni-000", 0, "minus zero is zero"},
		{"uni-041", 0xFFBF, "-0x41 as a char is 0xFFBF"},
		{"uni-4FF", 0xFB01, "-0x4FF as a char is 0xFB01"},
		{"uni-FFF", 0xF001, "-0xFFF as a char is 0xF001"},
		{"uni-003", 0xFFFD, "-3 as a char is 0xFFFD, by the cast and not as the replacement"},
		{"uni-001", 0xFFFF, "-1 as a char is 0xFFFF"},
		{"uni--41", -1, ""},
		{"uni+-41", -1, ""},
		{"uni-FFFF", -1, "eight units"},
		{"uni\uFF10\uFF10\uFF14\uFF11", 0x41, "fullwidth digits"},
		{"uni\uFF10\uFF10\uFF14\uFF21", 0x4A, "a fullwidth capital letter"},
		{"uni\uFF10\uFF10\uFF14\uFF41", 0x4A, "a fullwidth small letter"},
		{"uni\uFF10\uFF10\uFF14\uFF38", -1, "a fullwidth X is not a digit of radix 16"},
		{"uni\u0660\u0660\u0664\u0661", 0x41, "Arabic-Indic digits"},
		{"uni\u0663\u0662\u0661\u0660", 0x3210, "Arabic-Indic digits"},
		{"uni\u0966\u0966\u096A\u0967", 0x41, "Devanagari digits"},
		{"uni00\uFF141", 0x41, "one fullwidth digit among ASCII ones"},
		{"uni\U0001D7CE\U0001D7CE", -1, "four UTF-16 units, but surrogates are no digits"},
		{"uni00\u00E91", -1, "seven units, and an e with an acute accent is no digit"},
		{"unia\u0301bc", -1, "seven units, and a combining accent is no digit"},
		{"uni004G", -1, ""},
		{"uni004", -1, "six units"},
		{"uni00410", -1, "eight units"},
		{"Uni0041", -1, "the prefix is lower case"},
		{"unicode", -1, ""},
		{"uni 041", -1, ""},
		{"uni0 41", -1, ""},
		{"uni0x41", -1, ""},
		{"uni004_", -1, ""},
		{"uni", -1, ""},
		{"", -1, ""},
	}
	for _, c := range cases {
		if got := parseUniName(c.name); got != c.want {
			t.Errorf("parseUniName(%+q) = %#x, want %#x -- %s", c.name, got, c.want, c.why)
		}
	}
}

// TestNameToGIDOfUniNames checks the glyphs of LiberationSans that the uniXXXX
// names resolve to, through the cmap.
func TestNameToGIDOfUniNames(t *testing.T) {
	source, err := pdfio.OpenBufferedFile(ttfFixture + "LiberationSans-Regular.ttf")
	if err != nil {
		t.Fatalf("open font: %v", err)
	}
	font, err := NewParser().Parse(source)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	defer font.Close()

	cases := []struct {
		name string
		want int
		why  string
	}{
		{"uni0041", 36, ""},
		{"uni00A0", 98, ""},
		{"uni+041", 36, "parseInt takes a plus sign"},
		{"uni-4FF", 2277, "-0x4FF as a char is 0xFB01, the fi ligature"},
		{"uni-041", 0, "-0x41 as a char is 0xFFBF, which the font does not have"},
		{"uni\uFF10\uFF10\uFF14\uFF11", 36, "fullwidth digits"},
		{"uni\uFF10\uFF10\uFF14\uFF21", 45, "a fullwidth capital letter"},
		{"uni\uFF10\uFF10\uFF14\uFF41", 45, "a fullwidth small letter"},
		{"uni\u0660\u0660\u0664\u0661", 36, "Arabic-Indic digits"},
		{"uni\u0966\u0966\u096A\u0967", 36, "Devanagari digits"},
		{"uni00\uFF141", 36, "one fullwidth digit among ASCII ones"},
		{"uni\uFF10\uFF10\uFF14\uFF38", 0, "a fullwidth X is not a digit of radix 16"},
		{"uniD800", 0, "a surrogate is not taken"},
		{"uni00410", 0, "eight units"},
	}
	for _, c := range cases {
		got, err := font.NameToGID(c.name)
		if err != nil {
			t.Errorf("NameToGID(%+q): %v", c.name, err)
			continue
		}
		if got != c.want {
			t.Errorf("NameToGID(%+q) = %d, want %d -- %s", c.name, got, c.want, c.why)
		}
	}
}
