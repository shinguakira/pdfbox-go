package cmap

// JAVA-BUGS 23: `CMapStrings.getMapping` reads a zero-length code as the
// two-byte code 0.

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfio"
)

// TestGetMappingOfAnEmptyCode is the defect.
//
// The ternary has two arms for three cases: one byte, two bytes, and no bytes
// at all. A zero-length code falls into the two-byte arm and comes back as
// U+0000, where the caller's other arm — the one for a code longer than two
// bytes — answers null.
//
// The expected value is what a mapping of no bytes is: nothing. Not the
// character whose code is zero.
func TestGetMappingOfAnEmptyCode(t *testing.T) {
	got, found := GetMapping(nil)
	if found && got != "" {
		t.Errorf("GetMapping(nil) is %q, want nothing: no bytes is not the code 0", got)
	}

	// The one and two byte codes still answer what they held.
	if got, found := GetMapping([]byte{0x41}); !found || got != "A" {
		t.Errorf("GetMapping([0x41]) is %q, %v, want \"A\", true", got, found)
	}
	if got, found := GetMapping([]byte{0x00, 0x41}); !found || got != "A" {
		t.Errorf("GetMapping([0x00 0x41]) is %q, %v, want \"A\", true", got, found)
	}
}

// parseToUnicodeCMap parses the text of a ToUnicode CMap whose body is the
// given mappings.
func parseToUnicodeCMap(t *testing.T, mappings string) *CMap {
	t.Helper()
	const head = "/CIDInit /ProcSet findresource begin\n12 dict begin\nbegincmap\n" +
		"/CMapName /Adobe-Identity-UCS def\n/CMapType 2 def\n" +
		"1 begincodespacerange\n<0000> <FFFF>\nendcodespacerange\n"
	const tail = "endcmap\nend\nend\n"
	cMap, err := NewParser().Parse(pdfio.NewReadBufferBytes([]byte(head + mappings + tail)))
	if err != nil {
		t.Fatalf("parsing the CMap: %v", err)
	}
	return cMap
}

// TestABfcharOfAnEmptyValueMapsToNothing is the caller's half of the entry.
//
// CMapParser.createStringFromBytes hands a value of no bytes to getMapping,
// which answers null for it, and the parser passes that null on to
// addCharMapping. The code is entered in the one byte table with a null value:
// a lookup answers null for it as it does for a code never mapped, the table
// is not empty, and the entry replaces whatever the code held before it.
//
// So the one byte lookup of 0x41 finds nothing, and toUnicode(int) goes on to
// the two byte table, where the second bfchar maps 0x0041 to X. An empty string
// in the one byte table, which is what the port had, answers first.
func TestABfcharOfAnEmptyValueMapsToNothing(t *testing.T) {
	cMap := parseToUnicodeCMap(t, "1 beginbfchar\n<41> <>\nendbfchar\n")
	if got, found := cMap.ToUnicode(0x41); found {
		t.Errorf("ToUnicode(0x41) is %q, want nothing: the value is null", got)
	}
	if got, found := cMap.ToUnicodeBytes([]byte{0x41}); found {
		t.Errorf("ToUnicodeBytes([0x41]) is %q, want nothing: the value is null", got)
	}
	if !cMap.HasUnicodeMappings() {
		t.Error("HasUnicodeMappings() is false, but the one byte table holds an entry")
	}

	cMap = parseToUnicodeCMap(t,
		"1 beginbfchar\n<41> <>\nendbfchar\n1 beginbfchar\n<0041> <0058>\nendbfchar\n")
	if got, found := cMap.ToUnicode(0x41); !found || got != "X" {
		t.Errorf("ToUnicode(0x41) is %q, %v, want \"X\", true: the null one byte value "+
			"falls through to the two byte table", got, found)
	}
}
