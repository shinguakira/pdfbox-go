package text

// overlappingTextFilter detects text that is drawn more than once at (almost)
// the same position, e.g. Word paints the same character several times with a
// small offset to make it look bold.
//
// The positions of all text seen so far are kept per Unicode string, sorted by
// x and y, so that each lookup is a range query and not a scan of all earlier
// positions. Positions are page coordinates, so call clear before processing a
// new page.
//
// Port of org.apache.pdfbox.text.OverlappingTextFilter, which is package-private
// in Java as it is here. PDFBOX-6353 took it out of PDFTextStripper so that
// PDFMarkedContentExtractor, which had its own copy of the same test with a list
// per string that it scanned from the start, could share it. Java keeps the
// positions of one string in a `TreeMap<Float, TreeSet<Float>>`; the port keeps
// them in a characterPositions, which is the same two ranges over a structure
// that is cheap to insert into in any order, and is described there.
type overlappingTextFilter struct {
	characterListMapping map[string]*characterPositions
}

// newOverlappingTextFilter returns a filter that has seen no text.
func newOverlappingTextFilter() *overlappingTextFilter {
	return &overlappingTextFilter{characterListMapping: map[string]*characterPositions{}}
}

// accept decides whether the given text is kept. Text is rejected if identical
// text was accepted earlier at about the same position. Accepted text is
// recorded, so that later duplicates of it are rejected.
//
// It answers true if the text is kept, and false if it duplicates earlier text
// and should be suppressed.
func (f *overlappingTextFilter) accept(text *TextPosition) bool {
	textCharacter := text.Unicode()
	if textCharacter == "" {
		// no text to compare, and the tolerance below would divide by zero
		return true
	}
	textX := text.X()
	textY := text.Y()
	sameTextCharacters, ok := f.characterListMapping[textCharacter]
	if !ok {
		sameTextCharacters = &characterPositions{}
		f.characterListMapping[textCharacter] = sameTextCharacters
	}
	// text counts as overlapping if it is within a third of the average
	// character width
	//
	// Java's String.length() counts UTF-16 units, which utf16Length does too,
	// and Java divides in float, first by the length and then by 3.
	tolerance := text.Width() / float32(utf16Length(textCharacter)) / 3.0

	// Java asks the TreeMap for subMap(textX - tolerance, textX + tolerance) and
	// each value in it for subSet(textY - tolerance, textY + tolerance), and
	// rejects the text if one of the sets holds anything. characterPositions is
	// that pair of ordered ranges.
	if sameTextCharacters.anyWithin(textX, textY, tolerance) {
		return false
	}
	sameTextCharacters.add(textX, textY)
	return true
}

// clear forgets all text positions seen so far.
func (f *overlappingTextFilter) clear() {
	f.characterListMapping = map[string]*characterPositions{}
}
