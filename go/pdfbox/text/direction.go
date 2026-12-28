package text

import (
	"strings"
	"unicode/utf8"

	"github.com/shinguakira/pdfbox-go/go/javatext/bidi"
)

// handleDirection puts a word into visual order, reversing each right to left
// run and swapping its mirrored characters.
//
// Port of org.apache.pdfbox.text.PDFTextStripper.handleDirection, on
// go/javatext/bidi, the port of the java.text.Bidi the Java asks. It used to
// ask golang.org/x/text/unicode/bidi, which answers the runs of a word in
// logical order and not their levels, so a word with runs at more than two
// levels -- a number inside a right-to-left line -- came out with its runs in
// the wrong order; iText's kernel/parser/BidiTextExtractionTest/in02.pdf read
// from the middle of each line. See TestHandleDirectionPutsRunsInVisualOrder.
func handleDirection(word string) string {
	paragraph := bidi.NewParagraph(word, bidi.DirectionDefaultLeftToRight)

	// if there is pure LTR text no need to process further
	if !paragraph.IsMixed() && paragraph.BaseLevel() == bidi.DirectionLeftToRight {
		return word
	}

	// collect individual bidi information
	runCount := paragraph.RunCount()
	levels := make([]int, runCount)
	runs := make([]int, runCount)
	for i := 0; i < runCount; i++ {
		levels[i] = paragraph.RunLevel(i)
		runs[i] = i
	}

	// reorder individual parts based on their levels
	bidi.ReorderVisually(levels, runs)

	// collect the parts based on the direction within the run
	var result strings.Builder
	for i := 0; i < runCount; i++ {
		index := runs[i]
		start := paragraph.RunStart(index)
		end := paragraph.RunLimit(index)

		level := levels[index]

		if level&1 != 0 {
			// The run is walked from its end. Java steps back by code point since
			// PDFBOX-6339; it stepped by UTF-16 code unit with charAt before, which
			// broke a character outside the basic plane.
			run := paragraph.Text(start, end)
			for len(run) > 0 {
				// step back by code point to keep the order of surrogate pairs
				codePoint, size := utf8.DecodeLastRuneInString(run)
				run = run[:len(run)-size]
				// MIRRORING_CHAR_MAP has only BMP characters. Java also asks
				// isBmpCodePoint and Character.isMirrored; every character the map
				// holds, from BidiMirroring 8.0.0, is a mirrored BMP character in the
				// Unicode the running JDK carries, so the map alone answers the same.
				if mirrored, ok := mirroringCharMap[codePoint]; ok {
					result.WriteRune(mirrored)
				} else {
					result.WriteRune(codePoint)
				}
			}
		} else {
			result.WriteString(paragraph.Text(start, end))
		}
	}
	return result.String()
}
