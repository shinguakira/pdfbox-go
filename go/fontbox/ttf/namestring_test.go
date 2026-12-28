package ttf

// Java has no test for how the strings of a name record are decoded when the
// UTF-16 in them is malformed. The expected values are what Java answers for
// new String(bytes, StandardCharsets.UTF_16) and new String(bytes,
// StandardCharsets.UTF_16BE), read by running it. U+FFFE is left out: Java 11
// turns it into U+FFFD, later JDKs keep it, and the port keeps it.

import (
	"encoding/hex"
	"testing"
	"unicode/utf16"
)

// TestDecodeStringUTF16 checks the replacement of malformed input and the
// reading of the byte order mark, for the UTF_16 charset of the Unicode and
// Windows platforms and for the UTF_16BE one of the ISO platform.
func TestDecodeStringUTF16(t *testing.T) {
	cases := []struct {
		charset int
		bytes   string // hex
		want    []uint16
		why     string
	}{
		{charsetUTF16, "", nil, "nothing in, nothing out"},
		{charsetUTF16, "00", []uint16{0xFFFD}, "one byte is half a unit"},
		{charsetUTF16, "FE", []uint16{0xFFFD}, "half a byte order mark"},
		{charsetUTF16, "0041", []uint16{0x41}, "big endian without a byte order mark"},
		{charsetUTF16, "004142", []uint16{0x41, 0xFFFD}, "the odd byte at the end"},
		{charsetUTF16, "FEFF", nil, "a byte order mark alone"},
		{charsetUTF16, "FFFE", nil, "a reversed byte order mark alone"},
		{charsetUTF16, "FEFF0041", []uint16{0x41}, "the big endian mark is not part of the string"},
		{charsetUTF16, "FFFE4100", []uint16{0x41}, "the little endian mark switches the order"},
		{charsetUTF16, "FEFF00", []uint16{0xFFFD}, "a mark and one byte"},
		{charsetUTF16, "FFFE41", []uint16{0xFFFD}, "a mark and one byte"},
		{charsetUTF16, "FEFF004142", []uint16{0x41, 0xFFFD}, "the odd byte after a mark"},
		{charsetUTF16, "FFFE410042", []uint16{0x41, 0xFFFD}, "the odd byte after a mark"},
		{charsetUTF16, "0041FEFF0042", []uint16{0x41, 0xFEFF, 0x42}, "a mark that is not first is a character"},
		{charsetUTF16, "FEFFFEFF0041", []uint16{0xFEFF, 0x41}, "only the first mark is read"},
		{charsetUTF16, "D83DDE00", []uint16{0xD83D, 0xDE00}, "a pair"},
		{charsetUTF16, "FFFE3DD800DE", []uint16{0xD83D, 0xDE00}, "a little endian pair"},
		{charsetUTF16, "D83DDE0041", []uint16{0xD83D, 0xDE00, 0xFFFD}, "a pair and an odd byte"},
		{charsetUTF16, "D800", []uint16{0xFFFD}, "a high surrogate alone"},
		{charsetUTF16, "DE00", []uint16{0xFFFD}, "a low surrogate alone"},
		{charsetUTF16, "D83D0041", []uint16{0xFFFD}, "a high surrogate takes the unit after it along"},
		{charsetUTF16, "D83D00410042", []uint16{0xFFFD, 0x42}, "a high surrogate takes the unit after it along"},
		{charsetUTF16, "0041D83D0042", []uint16{0x41, 0xFFFD}, "a high surrogate takes the unit after it along"},
		{charsetUTF16, "FEFFD83D0041", []uint16{0xFFFD}, "a high surrogate takes the unit after it along"},
		{charsetUTF16, "FFFE3DD84100", []uint16{0xFFFD}, "a little endian high surrogate takes the unit after it along"},
		{charsetUTF16, "FFFE3DD8004100", []uint16{0xFFFD, 0xFFFD}, "and the odd byte after that is one more"},
		{charsetUTF16, "0041D83D", []uint16{0x41, 0xFFFD}, "a high surrogate at the end"},
		{charsetUTF16, "D83D00", []uint16{0xFFFD}, "a high surrogate and one byte at the end make one"},
		{charsetUTF16, "FEFFD83D00", []uint16{0xFFFD}, "a high surrogate and one byte at the end make one"},
		{charsetUTF16, "FFFE3DD800", []uint16{0xFFFD}, "a high surrogate and one byte at the end make one"},
		{charsetUTF16, "FFFE3DD8", []uint16{0xFFFD}, "a high surrogate at the end"},
		{charsetUTF16, "FFFE3D", []uint16{0xFFFD}, "a mark and one byte"},

		{charsetUTF16BE, "FEFF0041", []uint16{0xFEFF, 0x41}, "UTF_16BE keeps a byte order mark"},
		{charsetUTF16BE, "004142", []uint16{0x41, 0xFFFD}, "the odd byte at the end"},
		{charsetUTF16BE, "D83D0041", []uint16{0xFFFD}, "a high surrogate takes the unit after it along"},
		{charsetUTF16BE, "D83D00", []uint16{0xFFFD}, "a high surrogate and one byte at the end make one"},
		{charsetUTF16BE, "D83DDE0041", []uint16{0xD83D, 0xDE00, 0xFFFD}, "a pair and an odd byte"},
	}
	for _, c := range cases {
		data, err := hex.DecodeString(c.bytes)
		if err != nil {
			t.Fatalf("bad test data %q: %v", c.bytes, err)
		}
		want := string(utf16.Decode(c.want))
		if got := decodeString(data, c.charset); got != want {
			t.Errorf("decodeString(%s, charset %d) = %U, want %U -- %s", c.bytes, c.charset, []rune(got), []rune(want), c.why)
		}
	}
}
