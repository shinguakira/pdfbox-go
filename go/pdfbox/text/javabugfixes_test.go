package text_test

// JAVA-BUGS 15: `PDFTextStripper.handleDirection` reverses a right-to-left run
// with `word.charAt(end)` counting down, which walks UTF-16 code units. A
// character outside the basic multilingual plane is two of them, so its
// surrogates come out in the wrong order, no longer pair, and the character is
// destroyed.

import (
	"bytes"
	"testing"

	pdfbox "github.com/shinguakira/pdfbox-go/go/pdfbox"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/font"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/text"
)

// TestHandleDirectionReversesByCodePoint walks a right-to-left run holding a
// character outside the basic plane.
//
// The expected value is the run reversed by character, which is what visual
// ordering means: the last character of the logical run is drawn first. It is
// not read off the Java, whose `charAt` loop answers the surrogates swapped;
// `StringBuilder.reverse`, which the same class's `TextPosition
// .getVisuallyOrderedUnicode` uses for the same job, documents that "if there
// are any surrogate pairs included in the sequence, these are treated as
// single characters" and answers this.
func TestHandleDirectionReversesByCodePoint(t *testing.T) {
	// ALEF, ARABIC MATHEMATICAL ALEF (U+1EE00, bidi class AL and outside the
	// basic plane), BEH -- one right-to-left run.
	word := "\u0627\U0001EE00\u0628"

	// the three characters in the reverse order, each one whole
	want := "\u0628\U0001EE00\u0627"

	if got := text.HandleDirectionForTest(word); got != want {
		t.Errorf("handleDirection(%q) = %q, want %q -- reversing the run must not "+
			"split a character outside the basic plane", word, got, want)
	}
}

// TestHandleDirectionStillMirrors keeps the mirroring the reversal carries.
//
// A bracket in a right-to-left run is drawn as the bracket that mirrors it, so
// the run reads correctly right to left. The fix moves the loop from code
// units to code points; every mirrored character is inside the basic plane and
// one unit long, so this must be unchanged.
func TestHandleDirectionStillMirrors(t *testing.T) {
	// ALEF, LEFT PARENTHESIS, BEH -- the parenthesis takes the run's direction
	word := "\u0627(\u0628"

	// reversed, and the parenthesis mirrored on the way
	want := "\u0628)\u0627"

	if got := text.HandleDirectionForTest(word); got != want {
		t.Errorf("handleDirection(%q) = %q, want %q", word, got, want)
	}
}

// TestSurrogatePairInRightToLeftText is TestTextStripper
// .testSurrogatePairInRightToLeftText (PDFBOX-6339): a surrogate pair, here an
// emoji, in a right-to-left run keeps the order of its high and low surrogate
// when the run is reversed.
//
// The page shows "abc" in Helvetica, and a ToUnicode CMap maps those three
// codes to Hebrew alef, U+1F600 and Hebrew bet. The expected text is Java's
// assertion, unchanged.
func TestSurrogatePairInRightToLeftText(t *testing.T) {
	var saved bytes.Buffer
	func() {
		document := pdmodel.NewPDDocument()
		defer document.Close()
		helvetica, err := font.NewPDType1FontStandard14(font.Helvetica)
		if err != nil {
			t.Fatalf("NewPDType1FontStandard14: %v", err)
		}
		page := pdmodel.NewPDPage()
		stream, err := pdmodel.NewPDPageContentStream(document, page)
		if err != nil {
			t.Fatalf("NewPDPageContentStream: %v", err)
		}
		if err := stream.BeginText(); err != nil {
			t.Fatal(err)
		}
		if err := stream.SetFont(helvetica, 12); err != nil {
			t.Fatal(err)
		}
		if err := stream.NewLineAtOffset(50, 700); err != nil {
			t.Fatal(err)
		}
		if err := stream.ShowText("abc"); err != nil {
			t.Fatal(err)
		}
		if err := stream.EndText(); err != nil {
			t.Fatal(err)
		}
		if err := stream.Close(); err != nil {
			t.Fatal(err)
		}
		document.AddPage(page)

		// map "abc" to Hebrew alef, an emoji (U+1F600) and Hebrew bet, in visual
		// order
		cmap := "/CIDInit /ProcSet findresource begin\n" +
			"12 dict begin\n" +
			"begincmap\n" +
			"/CMapName /Test def\n" +
			"1 begincodespacerange <00> <FF> endcodespacerange\n" +
			"3 beginbfchar\n" +
			"<61> <05D0>\n" +
			"<62> <D83DDE00>\n" +
			"<63> <05D1>\n" +
			"endbfchar\n" +
			"endcmap\n" +
			"CMapName currentdict /CMap defineresource pop\n" +
			"end\n" +
			"end\n"
		toUnicode := document.Document().CreateStream()
		writer, err := toUnicode.CreateWriter()
		if err != nil {
			t.Fatalf("CreateWriter: %v", err)
		}
		if _, err := writer.Write([]byte(cmap)); err != nil {
			t.Fatalf("Write: %v", err)
		}
		if err := writer.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		helvetica.COSObject().(*cos.Dictionary).SetItem(cos.ToUnicode, toUnicode)
		if err := document.Save(&saved); err != nil {
			t.Fatalf("Save: %v", err)
		}
	}()

	// reload so that the font reads the ToUnicode CMap
	reloaded, err := pdfbox.LoadPDFBytes(saved.Bytes())
	if err != nil {
		t.Fatalf("LoadPDFBytes: %v", err)
	}
	defer reloaded.Close()
	stripper := text.NewPDFTextStripper()
	stripper.SetLineSeparator("\n")
	stripper.SetPageEnd("\n")
	got, err := stripper.GetText(reloaded)
	if err != nil {
		t.Fatalf("GetText: %v", err)
	}
	if want := "\u05D1\U0001F600\u05D0\n"; got != want {
		t.Errorf("GetText = %q, want %q", got, want)
	}
}
