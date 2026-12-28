package text

// OverlappingTextFilter, which PDFBOX-6353 (a691def8b, dc5fbb31a) split out of
// PDFTextStripper so that PDFMarkedContentExtractor could share it. Java has no
// test of the class on its own: PDFMarkedContentExtractorTest, which pdfbox6353_test.go
// ports, reaches it through the extractor. These say what its source and its
// javadoc say:
//
//   - accept rejects text that identical text accepted earlier is within a third
//     of the average character width of, in both x and y;
//   - accepted text is recorded, so that later duplicates of it are rejected, and
//     rejected text is not;
//   - text with no Unicode is kept: "no text to compare, and the tolerance below
//     would divide by zero", so it is returned before anything is recorded;
//   - clear forgets all positions seen so far.
//
// The page is 300 by 400 and not rotated, so a position's getX() is the x of
// its matrix, its getY() is 400 less the y of its matrix, and its getWidth() is
// the distance from the x of its matrix to endX.

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/util"
)

// positionAt returns a position of the given text whose X() is x, whose Y() is
// y and whose Width() is width.
func positionAt(unicode string, x, y, width float32) *TextPosition {
	matrix := util.NewMatrixOf(12, 0, 0, 12, x, 400-y)
	position := NewTextPosition(0, 300, 400, matrix, x+width, 400-y, 8, width, 4,
		unicode, []int{0}, nil, 12, 12)
	if position.X() != x || position.Y() != y || position.Width() != width {
		panic("positionAt does not make the position it says")
	}
	return position
}

func expectAccept(t *testing.T, filter *overlappingTextFilter, position *TextPosition, want bool) {
	t.Helper()
	if got := filter.accept(position); got != want {
		t.Errorf("accept(%q at x=%v, y=%v, width=%v) = %v, want %v",
			position.Unicode(), position.X(), position.Y(), position.Width(), got, want)
	}
}

// TestOverlappingTextFilterRejectsTextDrawnTwice: the tolerance of "a" of width
// 6 is 6 / 1 / 3 = 2, and subMap and subSet include the low end of their range
// and exclude the high one, so a recorded 10 is found from 10 - 2 + tiny to
// 10 + 2.
func TestOverlappingTextFilterRejectsTextDrawnTwice(t *testing.T) {
	filter := newOverlappingTextFilter()

	expectAccept(t, filter, positionAt("a", 10, 100, 6), true)
	// the same place
	expectAccept(t, filter, positionAt("a", 10, 100, 6), false)
	// within 2 of 10 in x and of 100 in y: the ranges are [9, 13) and [99, 103)
	expectAccept(t, filter, positionAt("a", 11, 101, 6), false)
	// other text has a list of its own
	expectAccept(t, filter, positionAt("b", 10, 100, 6), true)
	// far in x: the range is [18, 22)
	expectAccept(t, filter, positionAt("a", 20, 100, 6), true)
	// near in x and far in y: the range is [108, 112)
	expectAccept(t, filter, positionAt("a", 10, 110, 6), true)
}

// TestOverlappingTextFilterRecordsOnlyWhatItAccepts: "a" at 11.5 is rejected
// for 10 being in [9.5, 13.5), and is not recorded; "a" at 13.5 then finds
// nothing in [11.5, 15.5), where it would have found 11.5 had that been kept.
func TestOverlappingTextFilterRecordsOnlyWhatItAccepts(t *testing.T) {
	filter := newOverlappingTextFilter()

	expectAccept(t, filter, positionAt("a", 10, 100, 6), true)
	expectAccept(t, filter, positionAt("a", 11.5, 100, 6), false)
	expectAccept(t, filter, positionAt("a", 13.5, 100, 6), true)
	// and that one, accepted, is recorded: [12.5, 16.5) holds 13.5
	expectAccept(t, filter, positionAt("a", 14.5, 100, 6), false)
}

// TestOverlappingTextFilterKeepsTextWithNoUnicode: Java returns true before it
// records anything, so no number of empty texts, at one place or at many, is
// suppressed. It used to divide the width by a length of 0 and reject every
// empty text after the first for a tolerance of infinity.
func TestOverlappingTextFilterKeepsTextWithNoUnicode(t *testing.T) {
	filter := newOverlappingTextFilter()

	expectAccept(t, filter, positionAt("", 10, 100, 6), true)
	expectAccept(t, filter, positionAt("", 10, 100, 6), true)
	expectAccept(t, filter, positionAt("", 250, 30, 6), true)
	expectAccept(t, filter, positionAt("", 10, 100, 0), true)

	// and nothing was recorded under it: the text that has some is as before
	expectAccept(t, filter, positionAt("a", 10, 100, 6), true)
	expectAccept(t, filter, positionAt("a", 10, 100, 6), false)
}

// TestOverlappingTextFilterClear: clear forgets all text positions seen so far.
func TestOverlappingTextFilterClear(t *testing.T) {
	filter := newOverlappingTextFilter()

	expectAccept(t, filter, positionAt("a", 10, 100, 6), true)
	expectAccept(t, filter, positionAt("b", 30, 100, 6), true)
	expectAccept(t, filter, positionAt("a", 10, 100, 6), false)
	expectAccept(t, filter, positionAt("b", 30, 100, 6), false)

	filter.clear()

	expectAccept(t, filter, positionAt("a", 10, 100, 6), true)
	expectAccept(t, filter, positionAt("b", 30, 100, 6), true)
}

// TestOverlappingTextFilterMeasuresInUTF16Units: the average character width is
// the width over textCharacter.length(), which counts UTF-16 units, so a
// character outside the basic plane is 2 and its tolerance is 6 / 2 / 3 = 1,
// where counting runes would give 2. A recorded 10 is outside [10.5, 12.5) and
// would be inside [9.5, 13.5).
func TestOverlappingTextFilterMeasuresInUTF16Units(t *testing.T) {
	filter := newOverlappingTextFilter()
	const musicalSymbol = "\U0001D165"

	expectAccept(t, filter, positionAt(musicalSymbol, 10, 100, 6), true)
	expectAccept(t, filter, positionAt(musicalSymbol, 11.5, 100, 6), true)
	expectAccept(t, filter, positionAt(musicalSymbol, 11, 100, 6), false)
}

// TestStripperKeepsTextWithNoUnicode is the stripper's use of the filter:
// processTextPosition takes the filter's answer, so two empty texts at one
// place are both filed, where the second used to be dropped, and identical
// text there is filed once.
func TestStripperKeepsTextWithNoUnicode(t *testing.T) {
	stripper := NewPDFTextStripper()
	stripper.charactersByArticle.lists = [][]*TextPosition{nil}

	for _, position := range []*TextPosition{
		positionAt("", 10, 100, 6), positionAt("", 10, 100, 6),
		positionAt("a", 10, 100, 6), positionAt("a", 10, 100, 6),
	} {
		if err := stripper.ProcessTextPosition(position); err != nil {
			t.Fatalf("ProcessTextPosition: %v", err)
		}
	}

	var filed []string
	for _, position := range stripper.charactersByArticle.lists[0] {
		filed = append(filed, position.Unicode())
	}
	if len(filed) != 3 || filed[0] != "" || filed[1] != "" || filed[2] != "a" {
		t.Errorf("the stripper filed %q, want [\"\" \"\" \"a\"]", filed)
	}
}

// TestStripperClearsTheFilterForEachPage: processPage and resetEngine call
// clear, so what one page drew does not suppress the next.
func TestStripperClearsTheFilterForEachPage(t *testing.T) {
	stripper := NewPDFTextStripper()
	stripper.charactersByArticle.lists = [][]*TextPosition{nil}

	if err := stripper.ProcessTextPosition(positionAt("a", 10, 100, 6)); err != nil {
		t.Fatal(err)
	}
	if err := stripper.ProcessTextPosition(positionAt("a", 10, 100, 6)); err != nil {
		t.Fatal(err)
	}
	if got := len(stripper.charactersByArticle.lists[0]); got != 1 {
		t.Fatalf("the stripper filed %d texts for two of one place, want 1", got)
	}

	stripper.resetEngine()
	stripper.charactersByArticle.lists = [][]*TextPosition{nil}
	if err := stripper.ProcessTextPosition(positionAt("a", 10, 100, 6)); err != nil {
		t.Fatal(err)
	}
	if got := len(stripper.charactersByArticle.lists[0]); got != 1 {
		t.Errorf("after resetEngine the stripper filed %d texts, want 1", got)
	}
}

// TestExtractorKeepsTextWithNoUnicode is the extractor's use of the filter,
// which is the stripper's: processTextPosition shows the character where it
// does not suppress duplicates or where the filter accepts it.
func TestExtractorKeepsTextWithNoUnicode(t *testing.T) {
	extractor := NewPDFMarkedContentExtractor()
	extractor.BeginMarkedContentSequence(cos.P, nil)

	for _, position := range []*TextPosition{
		positionAt("", 10, 100, 6), positionAt("", 10, 100, 6),
		positionAt("a", 10, 100, 6), positionAt("a", 10, 100, 6),
	} {
		if err := extractor.ProcessTextPosition(position); err != nil {
			t.Fatalf("ProcessTextPosition: %v", err)
		}
	}

	contents := extractor.MarkedContents()[0].Contents()
	if len(contents) != 3 {
		t.Fatalf("the extractor collected %d texts, want 3", len(contents))
	}
}

// TestExtractorSuppressesDuplicatesOnlyIfItIsToDo: with the option off every
// text is shown, and the filter is not asked.
func TestExtractorSuppressesDuplicatesOnlyIfItIsToDo(t *testing.T) {
	extractor := NewPDFMarkedContentExtractor()
	extractor.SetSuppressDuplicateOverlappingText(false)
	extractor.BeginMarkedContentSequence(cos.P, nil)

	for i := 0; i < 3; i++ {
		if err := extractor.ProcessTextPosition(positionAt("a", 10, 100, 6)); err != nil {
			t.Fatalf("ProcessTextPosition: %v", err)
		}
	}
	if got := len(extractor.MarkedContents()[0].Contents()); got != 3 {
		t.Errorf("the extractor collected %d texts, want 3", got)
	}
}
