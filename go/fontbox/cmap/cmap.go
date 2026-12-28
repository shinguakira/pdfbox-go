package cmap

import (
	"bytes"
	"io"
	"log/slog"
)

// space is the Unicode mapping whose code CMap remembers separately.
const space = " "

// CMap represents a CMap file.
//
// Port of org.apache.fontbox.cmap.CMap.
//
// Java returns null from every lookup that misses, so each of those is a
// comma-ok method here: the second result is false where Java returns null.
type CMap struct {
	wmode       int
	cmapName    string
	cmapVersion string
	cmapType    int

	registry   string
	ordering   string
	supplement int

	minCodeLength int
	maxCodeLength int

	minCidLength int
	maxCidLength int

	// code lengths
	codespaceRanges []*CodespaceRange

	// Unicode mappings
	//
	// The values are pointers because the Java maps hold null, which
	// CMapParser.createStringFromBytes answers for a value of no bytes: a nil
	// pointer is that null. See addCharMapping.
	//
	// one byte input values
	charToUnicodeOneByte map[int]*string
	// two byte input values
	charToUnicodeTwoBytes map[int]*string
	// 3 / 4 byte input values
	charToUnicodeMoreBytes map[int]*string

	// CID mappings
	// map with all code to cid mappings organized by the origin byte length of
	// the input value
	codeToCid       map[int]map[int]int
	codeToCidRanges []*cidRange

	// the CMaps this one inherits from through the usecmap operator, see useCmap
	parentCMaps []*CMap

	// inverted map
	unicodeToByteCodes map[string][]byte

	spaceMapping int
}

// newCMap creates a new instance of CMap.
func newCMap() *CMap {
	return &CMap{
		cmapType:               -1,
		minCodeLength:          4,
		minCidLength:           4,
		charToUnicodeOneByte:   map[int]*string{},
		charToUnicodeTwoBytes:  map[int]*string{},
		charToUnicodeMoreBytes: map[int]*string{},
		codeToCid:              map[int]map[int]int{},
		unicodeToByteCodes:     map[string][]byte{},
		spaceMapping:           -1,
	}
}

// HasCIDMappings tells if this cmap has any CID mappings.
func (c *CMap) HasCIDMappings() bool {
	if len(c.codeToCid) != 0 || len(c.codeToCidRanges) != 0 {
		return true
	}
	for _, parentCMap := range c.parentCMaps {
		if parentCMap.HasCIDMappings() {
			return true
		}
	}
	return false
}

// HasUnicodeMappings tells if this cmap has any Unicode mappings.
func (c *CMap) HasUnicodeMappings() bool {
	return len(c.charToUnicodeOneByte) != 0 || len(c.charToUnicodeTwoBytes) != 0 ||
		len(c.charToUnicodeMoreBytes) != 0
}

// ToUnicode returns the sequence of Unicode characters for the given character
// code -- more than one, for an "fi" ligature say -- the second result being
// false where there is no mapping.
//
// This method exists for convenience. It may return false values as the origin
// byte length of the input value is unknown and the mapping for some input
// values aren't unique.
//
// Example: the two byte value 0x00, 0x65 maps to 0x20. An input value of 0x65
// always returns 0x20 even if the value has an origin byte length of 1.
func (c *CMap) ToUnicode(code int) (string, bool) {
	if code < 256 {
		if unicode, ok := c.ToUnicodeLength(code, 1); ok {
			return unicode, true
		}
	}
	if code <= 0xFFFF {
		return c.ToUnicodeLength(code, 2)
	}
	if code <= 0xFFFFFF {
		return c.ToUnicodeLength(code, 3)
	}
	return c.ToUnicodeLength(code, 4)
}

// ToUnicodeLength returns the sequence of Unicode characters for the given
// character code of the given length.
func (c *CMap) ToUnicodeLength(code, length int) (string, bool) {
	if length == 1 {
		return unicodeOf(c.charToUnicodeOneByte[code])
	}
	if length == 2 {
		return unicodeOf(c.charToUnicodeTwoBytes[code])
	}
	return unicodeOf(c.charToUnicodeMoreBytes[code])
}

// unicodeOf is what Java's `map.get(code)` answers over one of the three
// tables: null for a code that is not in the table and for one that is, with a
// null value. The second result is false for both.
func unicodeOf(unicode *string) (string, bool) {
	if unicode == nil {
		return "", false
	}
	return *unicode, true
}

// ToUnicodeBytes returns the sequence of Unicode characters for the given
// character code.
func (c *CMap) ToUnicodeBytes(code []byte) (string, bool) {
	return c.ToUnicodeLength(ToInt(code), len(code))
}

// ReadCode reads a character code from a string in the content stream.
//
// See "CMap Mapping" and "Handling Undefined Characters" in PDF32000 for more
// details.
func (c *CMap) ReadCode(in *bytes.Reader) (int, error) {
	buf := make([]byte, c.maxCodeLength)
	// Java ignores the count this returns, leaving the untouched bytes zero.
	_, _ = in.Read(buf[0:c.minCodeLength])
	// Java marks the stream here, so that the reset below comes back to just
	// after the initial read.
	mark, err := in.Seek(0, io.SeekCurrent)
	if err != nil {
		return 0, err
	}
	for i := c.minCodeLength - 1; i < c.maxCodeLength; i++ {
		byteCount := i + 1
		for _, r := range c.codespaceRanges {
			if r.IsFullMatch(buf, byteCount) {
				return ToIntLen(buf, byteCount), nil
			}
		}
		if byteCount < c.maxCodeLength {
			// Java reads a single byte and casts it, so EOF -- which reads as
			// -1 -- becomes 0xFF.
			next, err := in.ReadByte()
			if err != nil {
				next = 0xFF
			}
			buf[byteCount] = next
		}
	}
	slog.Warn("Invalid character code sequence in CMap",
		"code", buf, "cmap", c.cmapName)
	// PDFBOX-4811 reposition to where we were after initial read
	if _, err := in.Seek(mark, io.SeekStart); err != nil {
		return 0, err
	}
	return ToIntLen(buf, c.minCodeLength), nil // Adobe Reader behavior
}

// ToCIDBytes returns the CID for the given character code.
func (c *CMap) ToCIDBytes(code []byte) int {
	return c.ToCIDLength(ToInt(code), len(code))
}

// ToCID returns the CID for the given character code.
//
// This method exists for convenience. It may return false values as the origin
// byte length of the input value is unknown and the mapping for some input
// values aren't unique.
//
// Example: the two byte value 0x00, 0x65 maps to 0x20. An input value of 0x65
// always returns 0x20 even if the value has an origin byte length of 1.
func (c *CMap) ToCID(code int) int {
	for length := c.minCidLength; length <= c.maxCidLength; length++ {
		if cid := c.findCID(code, length); cid != -1 {
			return cid
		}
	}
	return 0
}

// ToCIDLength returns the CID for the given character code, length being the
// origin byte length of the code.
func (c *CMap) ToCIDLength(code, length int) int {
	if cid := c.findCID(code, length); cid != -1 {
		return cid
	}
	return 0
}

// findCID returns the CID this CMap, or one of the CMaps it inherits from, maps
// the given character code to, or -1 if none of them maps it. CID 0 is the
// .notdef glyph and a CMap may map a code to it deliberately, so "mapped to 0"
// has to be told apart from "not mapped" while the usecmap chain is walked. The
// public methods report both as 0.
//
// length is the origin byte length of the code.
func (c *CMap) findCID(code, length int) int {
	if length < c.minCidLength || length > c.maxCidLength {
		return -1
	}
	if codeToCidMap, ok := c.codeToCid[length]; ok {
		if cid, ok := codeToCidMap[code]; ok {
			return cid
		}
	}
	if cidFromRange := c.toCIDFromRanges(code, length); cidFromRange != -1 {
		return cidFromRange
	}
	// this CMap doesn't map the code itself, so ask the ones it inherits from
	for _, parentCMap := range c.parentCMaps {
		if parentCid := parentCMap.findCID(code, length); parentCid != -1 {
			return parentCid
		}
	}
	return -1
}

// toCIDFromRanges returns the CID the CID ranges of this CMap map the given
// character code to, or -1 if no range covers the code.
func (c *CMap) toCIDFromRanges(code, length int) int {
	for _, r := range c.codeToCidRanges {
		if ch := r.Map(code, length); ch != -1 {
			return ch
		}
	}
	return -1
}

// addCharMapping adds a character code to Unicode character sequence mapping.
//
// The Unicode characters are a pointer because Java's is a String that may be
// null: CMapParser.createStringFromBytes answers null for a value of no bytes,
// and the parser passes it on. The code is entered with that null as its value.
func (c *CMap) addCharMapping(codes []byte, unicode *string) {
	switch len(codes) {
	case 1:
		index, _ := GetIndexValue(codes)
		c.charToUnicodeOneByte[index] = unicode
		c.putByteCodes(unicode, GetByteValue(codes))
	case 2:
		index, _ := GetIndexValue(codes)
		c.charToUnicodeTwoBytes[index] = unicode
		c.putByteCodes(unicode, GetByteValue(codes))
	case 3, 4:
		c.charToUnicodeMoreBytes[ToInt(codes)] = unicode
		clone := make([]byte, len(codes))
		copy(clone, codes)
		c.putByteCodes(unicode, clone)
	default:
		slog.Warn("Mappings with more than 4 bytes aren't supported yet",
			"length", len(codes))
	}
	// fixme: ugly little hack
	if unicode != nil && *unicode == space {
		c.spaceMapping = ToInt(codes)
	}
}

// putByteCodes is Java's `unicodeToByteCodes.put(unicode, codes)`. A HashMap
// takes a null key and the Go map cannot, so the entry a null value would make
// is left out: the lookup that could ask for it takes a string, and a string is
// never null.
func (c *CMap) putByteCodes(unicode *string, codes []byte) {
	if unicode != nil {
		c.unicodeToByteCodes[*unicode] = codes
	}
}

// GetCodesFromUnicode returns the code bytes for a unicode string, the second
// result being false if there is none.
func (c *CMap) GetCodesFromUnicode(unicode string) ([]byte, bool) {
	codes, ok := c.unicodeToByteCodes[unicode]
	return codes, ok
}

// addCIDMapping adds a CID mapping.
func (c *CMap) addCIDMapping(code []byte, cid int) {
	codeToCidMap, ok := c.codeToCid[len(code)]
	if !ok {
		codeToCidMap = map[int]int{}
		c.codeToCid[len(code)] = codeToCidMap
		c.minCidLength = min(c.minCidLength, len(code))
		c.maxCidLength = max(c.maxCidLength, len(code))
	}
	codeToCidMap[ToInt(code)] = cid
}

// addCIDRange adds a CID range, from being the starting character of the range,
// to the ending one, and cid the CID to be started with.
func (c *CMap) addCIDRange(from, to []byte, cid int) {
	c.addCIDRangeInts(ToInt(from), ToInt(to), cid, len(from))
}

func (c *CMap) addCIDRangeInts(from, to, cid, length int) {
	var lastRange *cidRange
	if len(c.codeToCidRanges) != 0 {
		lastRange = c.codeToCidRanges[len(c.codeToCidRanges)-1]
	}
	if lastRange == nil || !lastRange.Extend(from, to, cid, length) {
		c.codeToCidRanges = append(c.codeToCidRanges, newCIDRange(from, to, cid, length))
		c.minCidLength = min(c.minCidLength, length)
		c.maxCidLength = max(c.maxCidLength, length)
	}
}

// addCodespaceRange adds a single codespace range.
func (c *CMap) addCodespaceRange(r *CodespaceRange) {
	c.codespaceRanges = append(c.codespaceRanges, r)
	c.maxCodeLength = max(c.maxCodeLength, r.CodeLength())
	c.minCodeLength = min(c.minCodeLength, r.CodeLength())
}

// useCmap is the implementation of the usecmap operator. This will copy the
// codespace ranges and the Unicode mappings of one cmap to another. The CID
// mappings are not copied: the cmap is kept as a parent, which findCID asks for
// the codes this CMap doesn't map itself.
func (c *CMap) useCmap(cmap *CMap) {
	for _, r := range cmap.codespaceRanges {
		c.addCodespaceRange(r)
	}
	for k, v := range cmap.charToUnicodeOneByte {
		c.charToUnicodeOneByte[k] = v
	}
	for k, v := range cmap.charToUnicodeTwoBytes {
		c.charToUnicodeTwoBytes[k] = v
	}
	for k, v := range cmap.charToUnicodeMoreBytes {
		c.charToUnicodeMoreBytes[k] = v
	}
	for k, v := range cmap.charToUnicodeOneByte {
		// Java masks with k & 0xFF here since PDFBOX-6325, as the two branches
		// beside it do. It wrote k % 0xFF before, so the one code 255 came back
		// out as 0.
		c.putByteCodes(v, []byte{byte(k & 0xFF)})
	}
	for k, v := range cmap.charToUnicodeTwoBytes {
		c.putByteCodes(v, []byte{
			byte((uint32(k) >> 8) & 0xFF), byte(k & 0xFF),
		})
	}
	for k, v := range cmap.charToUnicodeMoreBytes {
		var bar []byte
		if k <= 0xFFFFFF {
			// 3 bytes
			bar = []byte{
				byte((uint32(k) >> 16) & 0xFF), byte((uint32(k) >> 8) & 0xFF),
				byte(k & 0xFF),
			}
		} else {
			// 4 bytes
			bar = []byte{
				byte((uint32(k) >> 24) & 0xFF), byte((uint32(k) >> 16) & 0xFF),
				byte((uint32(k) >> 8) & 0xFF), byte(k & 0xFF),
			}
		}
		c.putByteCodes(v, bar)
	}
	// The parent is kept, not merged: it is asked only for codes this CMap
	// doesn't map itself, so this CMap's own mappings win and a usecmap chain
	// resolves nearest-first. See ToCIDLength.
	c.parentCMaps = append(c.parentCMaps, cmap)
	c.maxCodeLength = max(c.maxCodeLength, cmap.maxCodeLength)
	c.minCodeLength = min(c.minCodeLength, cmap.minCodeLength)
	c.maxCidLength = max(c.maxCidLength, cmap.maxCidLength)
	c.minCidLength = min(c.minCidLength, cmap.minCidLength)
}

// WMode returns the WMode of a CMap, 0 representing a horizontal and 1 a
// vertical orientation.
func (c *CMap) WMode() int { return c.wmode }

// SetWMode sets the WMode of a CMap.
func (c *CMap) SetWMode(newWMode int) { c.wmode = newWMode }

// Name returns the name of the CMap.
func (c *CMap) Name() string { return c.cmapName }

// SetName sets the name of the CMap.
func (c *CMap) SetName(name string) { c.cmapName = name }

// Version returns the version of the CMap.
func (c *CMap) Version() string { return c.cmapVersion }

// SetVersion sets the version of the CMap.
func (c *CMap) SetVersion(version string) { c.cmapVersion = version }

// Type returns the type of the CMap.
func (c *CMap) Type() int { return c.cmapType }

// SetType sets the type of the CMap.
func (c *CMap) SetType(cmapType int) { c.cmapType = cmapType }

// Registry returns the registry of the CIDSystemInfo.
func (c *CMap) Registry() string { return c.registry }

// SetRegistry sets the registry of the CIDSystemInfo.
func (c *CMap) SetRegistry(newRegistry string) { c.registry = newRegistry }

// Ordering returns the ordering of the CIDSystemInfo.
func (c *CMap) Ordering() string { return c.ordering }

// SetOrdering sets the ordering of the CIDSystemInfo.
func (c *CMap) SetOrdering(newOrdering string) { c.ordering = newOrdering }

// Supplement returns the supplement of the CIDSystemInfo.
func (c *CMap) Supplement() int { return c.supplement }

// SetSupplement sets the supplement of the CIDSystemInfo.
func (c *CMap) SetSupplement(newSupplement int) { c.supplement = newSupplement }

// SpaceMapping returns the mapped code for the space character.
func (c *CMap) SpaceMapping() int { return c.spaceMapping }

// String returns the name of the CMap.
func (c *CMap) String() string { return c.cmapName }
