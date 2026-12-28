package font

// PDFBOX-6287, Apache 84492c427: PDFont.readCode is no longer abstract. It is
// `return in.read()`, which PDTrueTypeFont, PDType1CFont, PDType1Font and
// PDType3Font each wrote out themselves and no longer do. PDType0Font keeps its
// own, which reads through the CMap.
//
// InputStream.read() answers the next byte as 0..255 and answers -1 at the end
// of the stream, without throwing. ReadCode answers what it answers and no
// error at the end.

import (
	"bytes"
	"testing"
)

func TestReadCodeIsTheNextByteAndMinusOneAtTheEnd(t *testing.T) {
	// ReadCode touches nothing of the font, so the zero value will do.
	fonts := []struct {
		name string
		font PDFont
	}{
		{"PDTrueTypeFont", &PDTrueTypeFont{}},
		{"PDType1CFont", &PDType1CFont{}},
		{"PDType1Font", &PDType1Font{}},
		{"PDType3Font", &PDType3Font{}},
	}
	for _, c := range fonts {
		in := bytes.NewReader([]byte{0x41, 0xFF})
		for i, want := range []int{0x41, 0xFF, -1, -1} {
			got, err := c.font.ReadCode(in)
			if err != nil {
				t.Errorf("%s: ReadCode #%d returned the error %v, want %d and no error", c.name, i, err, want)
				continue
			}
			if got != want {
				t.Errorf("%s: ReadCode #%d = %d, want %d", c.name, i, got, want)
			}
		}
	}
}

// TestType0ReadCodeStillAsksTheCMap: PDType0Font.readCode throws "required
// cmap is null" where it has no CMap, which the default does not do.
func TestType0ReadCodeStillAsksTheCMap(t *testing.T) {
	f := &PDType0Font{}
	if _, err := f.ReadCode(bytes.NewReader([]byte{0x41})); err == nil {
		t.Error("ReadCode on a Type 0 font without a CMap returned no error")
	}
}
