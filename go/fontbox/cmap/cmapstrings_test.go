package cmap

import (
	"encoding/hex"
	"reflect"
	"testing"
	"unicode/utf16"
)

// Port of org.apache.fontbox.cmap.CMapStringsTest.
//
// Java's assertSame checks on the returned Strings and Integers are about
// interning: a Go string and a Go int are values with no observable identity,
// so those assertions collapse into the equality ones beside them. The
// assertSame checks on the byte arrays do carry over, and sameSlice makes them.

// sameSlice reports whether two slices share a backing array, which is what
// Java's assertSame asks of the cached byte arrays.
func sameSlice(a, b []byte) bool {
	return reflect.ValueOf(a).Pointer() == reflect.ValueOf(b).Pointer()
}

func TestGetNonCachedMappings(t *testing.T) {
	// arrays consisting of more than 2 bytes aren't cached.
	if _, ok := GetMapping([]byte{0, 0, 0}); ok {
		t.Error("a three-byte code was cached")
	}
	if _, ok := GetMapping([]byte{0, 0, 0, 0}); ok {
		t.Error("a four-byte code was cached")
	}
}

func TestGetMappingOneByte(t *testing.T) {
	cases := []struct {
		code []byte
		want string
	}{
		{[]byte{0}, "\x00"},
		{[]byte{0xff}, "ÿ"}, // ISO-8859-1 0xFF is U+00FF
		{[]byte{98}, "b"},
	}
	for _, c := range cases {
		got, ok := GetMapping(c.code)
		if !ok {
			t.Errorf("GetMapping(%v) was not cached", c.code)
			continue
		}
		if got != c.want {
			t.Errorf("GetMapping(%v) = %q, want %q", c.code, got, c.want)
		}
		// the same value every time
		again, _ := GetMapping(c.code)
		if again != got {
			t.Errorf("GetMapping(%v) gave %q then %q", c.code, got, again)
		}
	}
}

func TestGetMappingTwoByte(t *testing.T) {
	cases := []struct {
		code []byte
		want string
	}{
		{[]byte{0, 0}, "\x00"},    // UTF-16BE 0000 is U+0000
		{[]byte{0xff, 0xff}, "￿"}, // UTF-16BE FFFF is U+FFFF
		{[]byte{0x62, 0x43}, "扃"},
		{[]byte{0xff, 0x43}, "ｃ"},
		{[]byte{0x38, 0xff}, "㣿"},
	}
	for _, c := range cases {
		got, ok := GetMapping(c.code)
		if !ok {
			t.Errorf("GetMapping(%v) was not cached", c.code)
			continue
		}
		if got != c.want {
			t.Errorf("GetMapping(%v) = %q, want %q", c.code, got, c.want)
		}
		again, _ := GetMapping(c.code)
		if again != got {
			t.Errorf("GetMapping(%v) gave %q then %q", c.code, got, again)
		}
	}
}

func TestGetByteValuesOneByte(t *testing.T) {
	for _, code := range [][]byte{{0}, {0xff}, {98}} {
		first := GetByteValue(code)
		second := GetByteValue(code)
		if first == nil {
			t.Errorf("GetByteValue(%v) was not cached", code)
			continue
		}
		// the given values are the same objects
		if !sameSlice(first, second) {
			t.Errorf("GetByteValue(%v) gave two different slices", code)
		}
		// the cached value isn't the same object than the given one
		if sameSlice(code, first) {
			t.Errorf("GetByteValue(%v) handed back the caller's own slice", code)
		}
		if len(first) != len(code) || first[0] != code[0] {
			t.Errorf("GetByteValue(%v) = %v, want the same bytes", code, first)
		}
	}
}

func TestGetByteValuesTwoByte(t *testing.T) {
	for _, code := range [][]byte{{0, 0}, {0xff, 0xff}, {0x62, 0x43}, {0xff, 0x43}, {0x38, 0xff}} {
		first := GetByteValue(code)
		second := GetByteValue(code)
		if first == nil {
			t.Errorf("GetByteValue(%v) was not cached", code)
			continue
		}
		if !sameSlice(first, second) {
			t.Errorf("GetByteValue(%v) gave two different slices", code)
		}
		if sameSlice(code, first) {
			t.Errorf("GetByteValue(%v) handed back the caller's own slice", code)
		}
		if len(first) != len(code) || first[0] != code[0] || first[1] != code[1] {
			t.Errorf("GetByteValue(%v) = %v, want the same bytes", code, first)
		}
	}
}

func TestGetNonCachedByteValues(t *testing.T) {
	// arrays consisting of more than 2 bytes aren't cached.
	if GetByteValue([]byte{0, 0, 0}) != nil {
		t.Error("a three-byte code was cached")
	}
	if GetByteValue([]byte{0, 0, 0, 0}) != nil {
		t.Error("a four-byte code was cached")
	}
}

func TestGetIndexValues(t *testing.T) {
	cases := []struct {
		code []byte
		want int
	}{
		{[]byte{0}, 0},
		{[]byte{0xff}, 0xff},
		{[]byte{0, 0}, 0},
		{[]byte{0xff, 0xff}, 0xffff},
		{[]byte{0x62, 0x43}, 0x6243},
	}
	for _, c := range cases {
		got, ok := GetIndexValue(c.code)
		if !ok {
			t.Errorf("GetIndexValue(%v) was not cached", c.code)
			continue
		}
		if got != c.want {
			t.Errorf("GetIndexValue(%v) = %d, want %d", c.code, got, c.want)
		}
	}
	if _, ok := GetIndexValue([]byte{0, 0, 0}); ok {
		t.Error("a three-byte code was cached")
	}
}

// TestDecodeUTF16BEMalformedInput is not in CMapStringsTest.java. Java builds
// the strings of a CMap with new String(bytes, StandardCharsets.UTF_16BE), which
// puts U+FFFD where the input is malformed, and does so in a way that
// utf16.Decode does not:
//
//   - a byte that has no partner, the last of an odd number, is one U+FFFD;
//   - a high surrogate that is not followed by a low surrogate takes the unit
//     after it along, and the two make one U+FFFD;
//   - a high surrogate with nothing, or one byte, after it makes one U+FFFD.
//
// The expected values are what Java answers, read by running it. U+FFFE is
// left out: the JDKs differ on it, Java 11 turns it into U+FFFD and Java 17
// keeps it, and the port keeps it.
func TestDecodeUTF16BEMalformedInput(t *testing.T) {
	cases := []struct {
		bytes string // hex
		want  []uint16
		why   string
	}{
		{"", nil, "nothing in, nothing out"},
		{"41", []uint16{0xFFFD}, "one byte is half a unit"},
		{"0041", []uint16{0x41}, ""},
		{"00410042", []uint16{0x41, 0x42}, ""},
		{"004142", []uint16{0x41, 0xFFFD}, "the odd byte at the end"},
		{"0041004200", []uint16{0x41, 0x42, 0xFFFD}, "the odd byte at the end"},
		{"0000", []uint16{0}, ""},
		{"FFFF", []uint16{0xFFFF}, "U+FFFF is kept"},
		{"FEFF0041", []uint16{0xFEFF, 0x41}, "a byte order mark is kept"},
		{"D800", []uint16{0xFFFD}, "a high surrogate alone"},
		{"DBFF", []uint16{0xFFFD}, "a high surrogate alone"},
		{"DC00", []uint16{0xFFFD}, "a low surrogate alone"},
		{"DFFF", []uint16{0xFFFD}, "a low surrogate alone"},
		{"D83DDE00", []uint16{0xD83D, 0xDE00}, "a pair"},
		{"D83DDE00D83DDE00", []uint16{0xD83D, 0xDE00, 0xD83D, 0xDE00}, "two pairs"},
		{"0041D800DC00", []uint16{0x41, 0xD800, 0xDC00}, "a pair after a character"},
		{"D83DDE0041", []uint16{0xD83D, 0xDE00, 0xFFFD}, "a pair and an odd byte"},
		{"D83D0041", []uint16{0xFFFD}, "a high surrogate takes the unit after it along"},
		{"D83D00410042", []uint16{0xFFFD, 0x42}, "a high surrogate takes the unit after it along"},
		{"0041D83D0042", []uint16{0x41, 0xFFFD}, "a high surrogate takes the unit after it along"},
		{"D83DD83DDE00", []uint16{0xFFFD, 0xFFFD}, "the second high surrogate is taken, the low one is alone"},
		{"D800D800DC00", []uint16{0xFFFD, 0xFFFD}, "the second high surrogate is taken, the low one is alone"},
		{"DE00D83D", []uint16{0xFFFD, 0xFFFD}, "a low surrogate, then a high one at the end"},
		{"DE00DE00", []uint16{0xFFFD, 0xFFFD}, "two low surrogates"},
		{"0041D83D", []uint16{0x41, 0xFFFD}, "a high surrogate at the end"},
		{"D83D00", []uint16{0xFFFD}, "a high surrogate and one byte at the end"},
	}
	for _, c := range cases {
		code, err := hex.DecodeString(c.bytes)
		if err != nil {
			t.Fatalf("bad test data %q: %v", c.bytes, err)
		}
		want := string(utf16.Decode(c.want))
		if got := decodeUTF16BE(code); got != want {
			t.Errorf("decodeUTF16BE(%s) = %U, want %U -- %s", c.bytes, []rune(got), []rune(want), c.why)
		}
	}
}
