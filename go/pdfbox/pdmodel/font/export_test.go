package font

// What the tests of PDFBOX-6287 need of the unexported side of the package.
// This file is compiled for tests only.

// DropWindowsUnicodeCmap makes the font one that has a (1, 0) cmap and no
// (3, 1) one, which is how codeToGIDByName gets to its second lookup.
func (f *PDTrueTypeFont) DropWindowsUnicodeCmap() error {
	if err := f.extractCmapTable(); err != nil {
		return err
	}
	f.cmapWinUnicode = nil
	return nil
}

// CodeToGIDByName is the unexported codeToGIDByName.
func (f *PDTrueTypeFont) CodeToGIDByName(name string) (int, error) {
	return f.codeToGIDByName(name)
}

// CodepointToEncoding is what the font holds in PDFont.codepointToEncodingMap
// for the code point.
func CodepointToEncoding(f PDFont, codePoint int) ([]byte, bool) {
	return f.base().codepointToEncodingMap.get(codePoint)
}

// CodepointToWidth is what the font holds in PDFont.codepointToWidthMap for the
// code point.
func CodepointToWidth(f PDFont, codePoint int) (float32, bool) {
	return f.base().codepointToWidthMap.get(codePoint)
}

// CodeToWidth is what the CIDFont holds in PDCIDFont.codeToWidth for the code.
func CodeToWidth(f PDCIDFont, code int) (float32, bool) {
	width, ok := f.cid().codeToWidth[code]
	return width, ok
}
