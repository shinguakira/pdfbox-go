package encoding

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
)

// Port of org.apache.pdfbox.pdmodel.font.TestFontEncoding.
//
// testPDFBox3884 is not ported: it builds a document, saves it, loads it back
// and runs the text stripper over it, none of which this slice carries. See
// migration/tasks/slice-3-text-simple-fonts.md.

// TestAdd tests the add method of a font encoding.
func TestAdd(t *testing.T) {
	// see PDFDBOX-3332
	codeForSpace, ok := WinAnsiEncodingInstance.Code("space")
	if !ok {
		t.Fatal("WinAnsiEncoding has no code for space")
	}
	if codeForSpace != 32 {
		t.Errorf("WinAnsi code for space = %d, want 32", codeForSpace)
	}

	codeForSpace, ok = MacRomanEncodingInstance.Code("space")
	if !ok {
		t.Fatal("MacRomanEncoding has no code for space")
	}
	if codeForSpace != 32 {
		t.Errorf("MacRoman code for space = %d, want 32", codeForSpace)
	}
}

func TestOverwrite(t *testing.T) {
	// see PDFDBOX-3332
	dictEncodingDict := cos.NewDictionary()
	dictEncodingDict.SetItem(cos.Type, cos.Encoding)
	dictEncodingDict.SetItem(cos.BaseEncoding, cos.WinAnsiEncoding)
	differences := cos.NewArray()
	differences.Add(cos.GetInteger(32))
	differences.Add(cos.GetPDFName("a"))
	dictEncodingDict.SetItem(cos.Differences, differences)

	dictEncoding, err := NewDictionaryEncodingWithBuiltIn(dictEncodingDict, false, nil)
	if err != nil {
		t.Fatalf("new dictionary encoding: %v", err)
	}
	if _, ok := dictEncoding.Code("space"); ok {
		t.Error("space is still in the name to code map")
	}
	code, ok := dictEncoding.Code("a")
	if !ok {
		t.Fatal("a is not in the name to code map")
	}
	if code != 32 {
		t.Errorf("code for a = %d, want 32", code)
	}
}

// The tests below are not in the Java suite. PDFBOX-6287 (d59473bf9) adds
// Encoding.getCode, which answers inverted.get(name) and so is null for a name
// the encoding does not hold. Every wanted value is read off the tables in
// WinAnsiEncoding.java, MacRomanEncoding.java and MacOSRomanEncoding.java.

// TestCodeOfAnUnknownName is the null getCode answers.
func TestCodeOfAnUnknownName(t *testing.T) {
	if code, ok := WinAnsiEncodingInstance.Code("noSuchGlyphName"); ok {
		t.Errorf("WinAnsi code for an unknown name = %d, want none", code)
	}
}

// TestCodeKeepsTheFirstCodeOfAName: add keeps an existing reverse mapping.
// WinAnsiEncoding's table gives bullet 0225, and its constructor then adds
// bullet again for every unused code above 040, which must not move it.
func TestCodeKeepsTheFirstCodeOfAName(t *testing.T) {
	code, ok := WinAnsiEncodingInstance.Code("bullet")
	if !ok {
		t.Fatal("WinAnsiEncoding has no code for bullet")
	}
	if code != 0o225 {
		t.Errorf("WinAnsi code for bullet = %#o, want 0225", code)
	}
}

// TestMacOSRomanCodes: Mac OS Roman is Mac Roman plus sixteen rows, and its
// reverse mapping is Mac Roman's with those rows added. The row {0333, "Euro"}
// replaces {0333, "currency"} in the code to name map, but add never removes
// the reverse mapping of the name it replaces, so both names answer 0333.
func TestMacOSRomanCodes(t *testing.T) {
	cases := []struct {
		name string
		want int
	}{
		{"space", 0o40},
		{"notequal", 0o255}, // only in Mac OS Roman
		{"apple", 0o360},    // only in Mac OS Roman
		{"Euro", 0o333},     // Mac OS Roman's row for code 0333
		{"currency", 0o333}, // Mac Roman's row for code 0333, replaced above
	}
	for _, c := range cases {
		code, ok := MacOSRomanEncodingInstance.Code(c.name)
		if !ok {
			t.Errorf("MacOSRoman has no code for %s, want %#o", c.name, c.want)
			continue
		}
		if code != c.want {
			t.Errorf("MacOSRoman code for %s = %#o, want %#o", c.name, code, c.want)
		}
	}
	if got := MacOSRomanEncodingInstance.Name(0o333); got != "Euro" {
		t.Errorf("MacOSRoman name of 0333 = %q, want Euro", got)
	}

	// plain Mac Roman has the row Mac OS Roman replaces, and not the one it adds
	if code, ok := MacRomanEncodingInstance.Code("currency"); !ok || code != 0o333 {
		t.Errorf("MacRoman code for currency = %#o, %v, want 0333", code, ok)
	}
	if code, ok := MacRomanEncodingInstance.Code("Euro"); ok {
		t.Errorf("MacRoman code for Euro = %#o, want none", code)
	}
}
