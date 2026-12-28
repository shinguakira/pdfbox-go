package cmap

import "unicode/utf16"

// The cached mappings, built when the package loads.
//
// Port of org.apache.fontbox.cmap.CMapStrings, whose static initialiser says
// it creates all mappings when loading the class to avoid concurrency issues.
var (
	twoByteMappings [256 * 256]string
	oneByteMappings [256]string
	indexValues     [256 * 256]int
	oneByteValues   [256][]byte
	twoByteValues   [256 * 256][]byte
)

func init() {
	fillMappings()
}

func fillMappings() {
	for i := 0; i < 256; i++ {
		for j := 0; j < 256; j++ {
			bytes := []byte{byte(i), byte(j)}
			index := i*256 + j
			twoByteMappings[index] = decodeUTF16BE(bytes)
			twoByteValues[index] = bytes
			indexValues[index] = index
		}
	}
	for i := 0; i < 256; i++ {
		bytes := []byte{byte(i)}
		oneByteMappings[i] = decodeLatin1(bytes)
		oneByteValues[i] = bytes
	}
}

// decodeUTF16BE decodes big-endian UTF-16, as new String(bytes, UTF_16BE) does,
// with U+FFFD where the input is malformed:
//
//   - a low surrogate that no high surrogate precedes is one U+FFFD;
//   - a high surrogate that no low surrogate follows is one U+FFFD, and it takes
//     the unit after it along, so that unit is lost;
//   - what is left at the end, a high surrogate with at most one byte after it,
//     or one byte that is half a unit, is one U+FFFD.
//
// utf16.Decode does none of that last two. Java 11 also turns U+FFFE into
// U+FFFD, which later JDKs don't; this keeps it, as they do.
func decodeUTF16BE(data []byte) string {
	runes := make([]rune, 0, len(data)/2+1)
	i := 0
	for len(data)-i >= 2 {
		c := rune(data[i])<<8 | rune(data[i+1])
		switch {
		case c >= 0xD800 && c <= 0xDBFF: // high surrogate
			if len(data)-i < 4 {
				// nothing, or one byte, after it: it stays in the input, and the
				// end of the input finds it malformed
				runes = append(runes, 0xFFFD)
				return string(runes)
			}
			c2 := rune(data[i+2])<<8 | rune(data[i+3])
			if c2 < 0xDC00 || c2 > 0xDFFF {
				runes = append(runes, 0xFFFD)
			} else {
				runes = append(runes, utf16.DecodeRune(c, c2))
			}
			i += 4
		case c >= 0xDC00 && c <= 0xDFFF: // low surrogate with no high one before it
			runes = append(runes, 0xFFFD)
			i += 2
		default:
			runes = append(runes, c)
			i += 2
		}
	}
	if i < len(data) { // one byte that is half a unit
		runes = append(runes, 0xFFFD)
	}
	return string(runes)
}

// decodeLatin1 decodes ISO-8859-1, where every byte is the code point of the
// same value.
func decodeLatin1(data []byte) string {
	runes := make([]rune, len(data))
	for i, b := range data {
		runes[i] = rune(b)
	}
	return string(runes)
}

// GetMapping returns the cached string for a one or two byte code, or the empty
// string where the code is longer than two bytes and nothing is cached.
//
// Java returns null there, and its callers null-check.
//
// Java's switch answers null for every length but one and two since
// PDFBOX-6327. It chose with a ternary that had two arms for three cases
// before, so a zero-length code fell into the two-byte arm and came back as
// U+0000 rather than as nothing.
func GetMapping(bytes []byte) (string, bool) {
	switch len(bytes) {
	case 1:
		return oneByteMappings[ToInt(bytes)], true
	case 2:
		return twoByteMappings[ToInt(bytes)], true
	default:
		return "", false
	}
}

// GetIndexValue returns the cached index for a one or two byte code. The second
// result is false for a longer code, which Java reports with null.
func GetIndexValue(bytes []byte) (int, bool) {
	if len(bytes) > 2 {
		return 0, false
	}
	return indexValues[ToInt(bytes)], true
}

// GetByteValue returns the cached copy of a one or two byte code, or nil for a
// longer one.
//
// The copy is shared: every call for the same code hands back the same slice,
// which is the point of the cache. It must not be written to.
func GetByteValue(bytes []byte) []byte {
	if len(bytes) > 2 {
		return nil
	}
	if len(bytes) == 1 {
		return oneByteValues[ToInt(bytes)]
	}
	return twoByteValues[ToInt(bytes)]
}

// ToInt reads a code as a big-endian integer.
//
// Port of the package-private CMap.toInt.
func ToInt(data []byte) int {
	return ToIntLen(data, len(data))
}

// ToIntLen reads the first dataLen bytes of a code as a big-endian integer.
//
// Java accumulates in an int, which is 32 bits, so a four-byte code whose first
// byte is 0x80 or more comes out negative; a Go int is 64 bits and would keep
// it positive. The width is observable: CMap.toUnicode(int) tests the code
// against 256, 0xFFFF and 0xFFFFFF to decide how many bytes it had, and a
// negative code takes the two-byte branch. The port narrows to match.
func ToIntLen(data []byte, dataLen int) int {
	var code int32
	for i := 0; i < dataLen; i++ {
		code <<= 8
		code |= int32(data[i]) & 0xFF
	}
	return int(code)
}
