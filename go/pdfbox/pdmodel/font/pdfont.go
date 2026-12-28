package font

import (
	"bytes"
	"fmt"
	"log/slog"
	"strings"

	"github.com/shinguakira/pdfbox-go/go/awt/geom"
	"github.com/shinguakira/pdfbox-go/go/fontbox/afm"
	"github.com/shinguakira/pdfbox-go/go/fontbox/cmap"
	fontutil "github.com/shinguakira/pdfbox-go/go/fontbox/util"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/font/encoding"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/util"
	"github.com/shinguakira/pdfbox-go/go/pdfio"
)

// PDFontLike is what everything that behaves like a font offers, whether it is
// a font in its own right or one CIDFont inside a Type 0 font.
//
// Port of org.apache.pdfbox.pdmodel.font.PDFontLike.
type PDFontLike interface {
	// Name returns the name of the font as the PDF gives it.
	Name() string

	// FontDescriptor returns what the PDF says about the font, or nil where it
	// says nothing.
	FontDescriptor() *PDFontDescriptor

	// FontMatrix returns the transform from glyph space to text space.
	FontMatrix() *util.Matrix

	// BoundingBox returns the box every glyph of the font fits in.
	BoundingBox() (*fontutil.BoundingBox, error)

	// PositionVector returns where a vertically set glyph sits relative to its
	// origin.
	PositionVector(code int) util.Vector

	// Height returns how tall the given glyph is.
	//
	// Deprecated: Java marks this deprecated without saying what to use
	// instead.
	Height(code int) (float32, error)

	// Width returns how far the pen moves after the given glyph.
	Width(code int) (float32, error)

	// HasExplicitWidth reports whether the PDF gives a width for the glyph
	// itself, rather than leaving it to the font program.
	HasExplicitWidth(code int) (bool, error)

	// WidthFromFont returns the width the font program gives for the glyph.
	WidthFromFont(code int) (float32, error)

	// IsEmbedded reports whether the font program is inside the PDF.
	IsEmbedded() bool

	// IsDamaged reports whether the font program could not be read.
	IsDamaged() bool

	// AverageFontWidth returns the average width of the glyphs.
	//
	// todo: this method is highly suspicious, the average glyph width is not
	// usually a good metric
	AverageFontWidth() float32
}

// PDVectorFont is a font whose glyphs are outlines.
//
// Port of org.apache.pdfbox.pdmodel.font.PDVectorFont. Rendering an outline
// needs the glyph renderers, which a later slice ports; the interface is here
// because the font classes name it. See migration/STATUS.md.
type PDVectorFont interface {
	// GetPath returns the outline of the given glyph, in glyph space.
	GetPath(code int) (*geom.Path2D, error)

	// GetNormalizedPath returns the outline of the given glyph, scaled so that
	// the font matrix is the default one.
	GetNormalizedPath(code int) (*geom.Path2D, error)

	// HasGlyphForCode reports whether the font has an outline for the glyph.
	HasGlyphForCode(code int) (bool, error)
}

// PDFont is a font of a PDF document.
//
// Port of the abstract org.apache.pdfbox.pdmodel.font.PDFont. Java has the
// concrete fonts extend it; the port keeps the shared state in pdFont, which
// each of them embeds, and puts what varies behind this interface.
type PDFont interface {
	PDFontLike

	// COSObject returns the font dictionary.
	COSObject() cos.Base

	// Dictionary returns the font dictionary, typed.
	Dictionary() *cos.Dictionary

	// Equals reports whether the other font is written by the same dictionary.
	Equals(other PDFontLike) bool

	// Displacement returns how far the pen moves after the given glyph, in
	// text space.
	Displacement(code int) (util.Vector, error)

	// Encode returns the bytes that draw the given text with this font.
	Encode(text string) ([]byte, error)

	// StringWidth returns how wide the given text is in this font.
	StringWidth(text string) (float32, error)

	// ReadCode reads one character code from the stream.
	ReadCode(in *bytes.Reader) (int, error)

	// ToUnicode returns what the given character code stands for, or the empty
	// string where the font cannot say. Java returns null there.
	ToUnicode(code int) (string, error)

	// ToUnicodeWithGlyphList returns what the given character code stands for,
	// reading unknown glyph names through the given list.
	ToUnicodeWithGlyphList(code int, customGlyphList *encoding.GlyphList) (string, error)

	// Type returns the /Type entry of the font dictionary.
	Type() string

	// SubType returns the /Subtype entry of the font dictionary.
	SubType() string

	// SpaceWidth returns how wide a space is in this font.
	SpaceWidth() float32

	// IsVertical reports whether the font is set vertically.
	IsVertical() bool

	// IsStandard14 reports whether the font is one of the fourteen every
	// reader has.
	IsStandard14() bool

	// WillBeSubset reports whether this font will be subset when the document
	// is saved.
	WillBeSubset() bool

	// AddToSubset keeps the given code point when the font is subset.
	AddToSubset(codePoint int)

	// Subset writes the font, subsetting it to the code points kept so far.
	Subset() error

	// standard14Width returns the width the metrics of a standard 14 font give
	// for the glyph. Java's protected abstract getStandard14Width.
	standard14Width(code int) float32

	// encodeCodePoint returns the bytes that draw the given code point. Java's
	// protected abstract encode(int).
	encodeCodePoint(unicode int) ([]byte, error)

	// isEncodedViaSubstitute reports whether encodeCodePoint derives codes
	// from a substitute font program rather than from this font's encoding, so
	// that the codes need not exist in the PDF. Java's protected
	// isEncodedViaSubstitute (PDFBOX-6292).
	isEncodedViaSubstitute() bool

	// base returns the shared part, which is how the concrete fonts reach it.
	base() *pdFont
}

// type0Font is what PDType0Font answers to, standing for Java's
// `this instanceof PDType0Font` in toUnicode.
type type0Font interface {
	isType0()
}

// defaultFontMatrix is the transform a font uses unless it says otherwise.
var defaultFontMatrix = util.NewMatrixOf(0.001, 0, 0, 0.001, 0, 0)

// pdFont is the state every font carries.
type pdFont struct {
	dict *cos.Dictionary

	// self is the font this state belongs to, which is how the shared methods
	// reach the ones each font implements. Java gets this from virtual
	// dispatch; Go embedding does not, so the font hands itself over.
	self PDFont

	afmStandard14    *afm.FontMetrics
	fontDescriptor   *PDFontDescriptor
	toUnicodeCMap    *cmap.CMap
	widths           []*float32
	widthsRead       bool
	avgFontWidth     float32
	fontWidthOfSpace float32
	codeToWidthMap   *cacheMap[float32]

	// codepointToEncodingMap holds the bytes encode(int) has answered for a code
	// point, and codepointToWidthMap the width getStringWidth has measured for
	// one. Java's PDFont holds both, protected, for every kind of font.
	codepointToEncodingMap *cacheMap[[]byte]
	codepointToWidthMap    *cacheMap[float32]
}

// newPDFont returns the state of a font built from nothing, which is what a
// font being written from scratch starts with.
func newPDFont() pdFont {
	dict := cos.NewDictionary()
	dict.SetItem(cos.Type, cos.Font)
	return pdFont{
		dict:                   dict,
		fontWidthOfSpace:       -1,
		codeToWidthMap:         newCacheMap[float32](false),
		codepointToEncodingMap: newCacheMap[[]byte](false),
		codepointToWidthMap:    newCacheMap[float32](false),
	}
}

// newPDFontStandard14 returns the state of one of the fourteen standard fonts.
func newPDFontStandard14(baseFont FontName) (pdFont, error) {
	dict := cos.NewDictionary()
	dict.SetItem(cos.Type, cos.Font)
	afmStandard14 := GetAFM(baseFont.Name())
	if afmStandard14 == nil {
		return pdFont{}, fmt.Errorf("font: No AFM for font %s", baseFont)
	}
	return pdFont{
		dict:             dict,
		afmStandard14:    afmStandard14,
		fontDescriptor:   buildFontDescriptor(afmStandard14),
		fontWidthOfSpace: -1,
		// standard 14 fonts may be accessed concurrently, as they are
		// singletons
		codeToWidthMap:         newCacheMap[float32](true),
		codepointToEncodingMap: newCacheMap[[]byte](true),
		codepointToWidthMap:    newCacheMap[float32](true),
	}, nil
}

// newPDFontFromDictionary returns the state of a font read out of a PDF.
//
// The concrete font sets self and then calls initFromDictionary: Java does the
// whole of this in one constructor, which can call the abstract getName because
// Java dispatches virtually from a constructor and Go does not.
func newPDFontFromDictionary(fontDictionary *cos.Dictionary) pdFont {
	return pdFont{
		dict:                   fontDictionary,
		fontWidthOfSpace:       -1,
		codeToWidthMap:         newCacheMap[float32](false),
		codepointToEncodingMap: newCacheMap[[]byte](false),
		codepointToWidthMap:    newCacheMap[float32](false),
	}
}

// initFromDictionary finishes what newPDFontFromDictionary starts, once self is
// set.
func (f *pdFont) initFromDictionary(resourceCache ResourceCache) {
	// standard 14 fonts use an AFM
	f.afmStandard14 = GetAFM(f.self.Name()) // may be nil (it usually is)
	f.fontDescriptor = f.loadFontDescriptor(resourceCache)
	f.toUnicodeCMap = f.loadUnicodeCmap()
}

// loadUnicodeCmap reads the /ToUnicode CMap, or nil where the font has none or
// it could not be read.
func (f *pdFont) loadUnicodeCmap() *cmap.CMap {
	toUnicode := f.dict.GetDictionaryObject(cos.ToUnicode)
	if toUnicode == nil {
		return nil
	}
	cmapValue, err := f.readCMap(toUnicode)
	if err != nil {
		slog.Error("Could not read ToUnicode CMap in font", "font", f.self.Name(), "err", err)
		return cmapValue
	}
	if cmapValue == nil || cmapValue.HasUnicodeMappings() {
		return cmapValue
	}
	slog.Warn("Invalid ToUnicode CMap in font", "font", f.self.Name())
	cmapName := cmapValue.Name()
	ordering := cmapValue.Ordering()
	encodingName := f.dict.GetCOSName(cos.Encoding)
	if !strings.Contains(cmapName, "Identity") &&
		!strings.Contains(ordering, "Identity") &&
		encodingName != cos.IdentityH && encodingName != cos.IdentityV {
		return cmapValue
	}
	encodingDict := f.dict.GetCOSDictionary(cos.Encoding)
	if encodingDict != nil && encodingDict.ContainsKey(cos.Differences) {
		return cmapValue
	}
	// assume that if encoding is identity, then the reverse is also true
	identity, err := GetPredefinedCMap(cos.IdentityH.Name())
	if err != nil {
		slog.Error("Could not read ToUnicode CMap in font", "font", f.self.Name(), "err", err)
		return cmapValue
	}
	slog.Warn("Using predefined identity CMap instead")
	return identity
}

// loadFontDescriptor reads the font descriptor, through the cache where there
// is one.
func (f *pdFont) loadFontDescriptor(resourceCache ResourceCache) *PDFontDescriptor {
	fdIndirectObject := f.dict.GetCOSObject(cos.FontDescriptor)
	if fdIndirectObject != nil && resourceCache != nil {
		if pdFontDescriptor := resourceCache.GetFontDescriptor(fdIndirectObject); pdFontDescriptor != nil {
			return pdFontDescriptor
		}
	}
	fd := f.dict.GetCOSDictionary(cos.FontDescriptor)
	if fd != nil {
		pdFontDescriptor := NewPDFontDescriptorFromDictionary(fd)
		if resourceCache != nil && fdIndirectObject != nil {
			resourceCache.PutFontDescriptor(fdIndirectObject, pdFontDescriptor)
		}
		return pdFontDescriptor
	} else if f.afmStandard14 != nil {
		// build font descriptor from the AFM
		return buildFontDescriptor(f.afmStandard14)
	}
	return nil
}

// standard14AFM returns the metrics of the standard 14 font this font is, or
// nil where it is not one.
func (f *pdFont) standard14AFM() *afm.FontMetrics { return f.afmStandard14 }

// FontDescriptor returns what the PDF says about the font.
func (f *pdFont) FontDescriptor() *PDFontDescriptor { return f.fontDescriptor }

// setFontDescriptor sets what the PDF says about the font.
func (f *pdFont) setFontDescriptor(fontDescriptor *PDFontDescriptor) {
	f.fontDescriptor = fontDescriptor
}

// COSObject returns the font dictionary.
func (f *pdFont) COSObject() cos.Base { return f.dict }

// Dictionary returns the font dictionary, typed.
func (f *pdFont) Dictionary() *cos.Dictionary { return f.dict }

// Equals reports whether the other font is written by the same dictionary.
//
// Port of PDFont.equals, which compares the COS objects by identity. Java also
// overrides hashCode to that of the dictionary; Go has no hash to override.
func (f *pdFont) Equals(other PDFontLike) bool {
	otherFont, isFont := other.(PDFont)
	return isFont && otherFont.COSObject() == cos.Base(f.dict)
}

// base returns the shared part of the font.
func (f *pdFont) base() *pdFont { return f }

// isEncodedViaSubstitute is false unless a font says otherwise: encode answers
// from the font's own encoding. Only a Type 0 font over a substitute reads the
// codes out of that substitute instead.
//
// Port of PDFont.isEncodedViaSubstitute (PDFBOX-6292).
func (f *pdFont) isEncodedViaSubstitute() bool { return false }

// PositionVector panics: a horizontally set font has no position vector.
func (f *pdFont) PositionVector(code int) util.Vector {
	panic("Horizontal fonts have no position vector")
}

// Displacement returns how far the pen moves after the given glyph.
func (f *pdFont) Displacement(code int) (util.Vector, error) {
	// Through self: Java's getWidth here is a virtual call, and for a Type 0
	// font it is the descendant's /W and /DW, not this lookup.
	width, err := f.self.Width(code)
	if err != nil {
		return util.Vector{}, err
	}
	return util.NewVector(width/1000, 0), nil
}

// Width returns how far the pen moves after the given glyph.
func (f *pdFont) Width(code int) (float32, error) {
	if width, ok := f.codeToWidthMap.get(code); ok {
		return width, nil
	}

	// Acrobat overrides the widths in the font program on the conforming
	// reader's system with the widths specified in the font dictionary."
	// (Adobe Supplement to the ISO 32000)
	//
	// Note: The Adobe Supplement says that the override happens "If the font
	// program is not embedded", however PDFBOX-427 shows that it also applies
	// to embedded fonts.

	// Type1, Type1C, Type3
	if f.dict.GetDictionaryObject(cos.Widths) != nil || f.dict.ContainsKey(cos.MissingWidth) {
		firstChar := f.dict.GetIntDefault(cos.FirstChar, -1)
		lastChar := f.dict.GetIntDefault(cos.LastChar, -1)
		siz := len(f.getWidths())
		idx := code - firstChar
		if siz > 0 && code >= firstChar && code <= lastChar && idx < siz {
			var width float32
			if w := f.getWidths()[idx]; w != nil {
				width = *w
			}
			f.codeToWidthMap.put(code, width)
			return width, nil
		}
		if fd := f.self.FontDescriptor(); fd != nil {
			// get entry from /MissingWidth entry
			width := fd.MissingWidth()
			f.codeToWidthMap.put(code, width)
			return width, nil
		}
	}

	// standard 14 font widths are specified by an AFM
	if f.self.IsStandard14() {
		width := f.self.standard14Width(code)
		f.codeToWidthMap.put(code, width)
		return width, nil
	}

	// if there's nothing to override with, then obviously we fall back to the
	// font
	width, err := f.self.WidthFromFont(code)
	if err != nil {
		return 0, err
	}
	f.codeToWidthMap.put(code, width)
	return width, nil
}

// Encode returns the bytes that draw the given text with this font.
func (f *pdFont) Encode(text string) ([]byte, error) {
	var out bytes.Buffer
	out.Grow(max(32, len(text)))
	for _, codePoint := range text {
		// multi-byte encoding with 1 to 4 bytes
		b, err := f.self.encodeCodePoint(int(codePoint))
		if err != nil {
			return nil, err
		}
		out.Write(b)
	}
	return out.Bytes(), nil
}

// StringWidth returns how wide the given text is in this font.
func (f *pdFont) StringWidth(text string) (float32, error) {
	var width float32
	for _, r := range text {
		codePoint := int(r)
		codePointWidth, ok := f.codepointToWidthMap.get(codePoint)
		if !ok {
			encoded, err := f.self.encodeCodePoint(codePoint)
			if err != nil {
				return 0, err
			}
			for _, value := range encoded {
				// skip ReadCode as it simply reads the next int value in most
				// cases
				w, err := f.self.Width(int(value))
				if err != nil {
					return 0, err
				}
				codePointWidth += w
			}
			f.codepointToWidthMap.put(codePoint, codePointWidth)
		}
		width += codePointWidth
	}
	return width, nil
}

// ReadCode reads one character code from the stream. It is the next byte, or -1
// at the end of the stream, which is what Java's InputStream.read returns
// without throwing. Only a Type 0 font reads its codes any other way.
func (f *pdFont) ReadCode(in *bytes.Reader) (int, error) {
	// implementation that works for most of the different kind of fonts
	b, err := in.ReadByte()
	if err != nil {
		return -1, nil
	}
	return int(b), nil
}

// AverageFontWidth returns the average width of the glyphs.
func (f *pdFont) AverageFontWidth() float32 {
	// todo: this method is highly suspicious, the average glyph width is not
	// usually a good metric
	if f.avgFontWidth != 0 {
		return f.avgFontWidth
	}
	var totalWidth float32
	var characterCount float32
	widths := f.dict.GetCOSArray(cos.Widths)
	if widths != nil {
		for i := 0; i < widths.Size(); i++ {
			if fontWidth, ok := widths.GetObject(i).(cos.Number); ok {
				floatValue := fontWidth.FloatValue()
				if floatValue > 0 {
					totalWidth += floatValue
					characterCount++
				}
			}
		}
	}
	var average float32
	if totalWidth > 0 {
		average = totalWidth / characterCount
	}
	f.avgFontWidth = average
	return average
}

// ToUnicodeWithGlyphList returns what the given character code stands for.
func (f *pdFont) ToUnicodeWithGlyphList(code int, customGlyphList *encoding.GlyphList) (string, error) {
	return f.self.ToUnicode(code)
}

// ToUnicode returns what the given character code stands for, or the empty
// string where the font cannot say.
func (f *pdFont) ToUnicode(code int) (string, error) {
	// if the font dictionary containsName a ToUnicode CMap, use that CMap
	if f.toUnicodeCMap != nil {
		if strings.HasPrefix(f.toUnicodeCMap.Name(), "Identity-") &&
			(f.dict.GetCOSName(cos.ToUnicode) != nil || !f.toUnicodeCMap.HasUnicodeMappings()) {
			// handle the undocumented case of using Identity-H/V as a ToUnicode
			// CMap, this isn't actually valid as the Identity-x CMaps are
			// code->CID maps, not code->Unicode maps. See
			// sample_fonts_solidconvertor.pdf for an example.
			// PDFBOX-3123: do this only if the /ToUnicode entry is a name
			// PDFBOX-4322: identity streams are OK too
			//
			// Java casts the code to a char, so anything past 0xFFFF wraps into
			// the basic plane and a value in the surrogate range comes out as an
			// unpaired half.
			return string(rune(uint16(code))), nil
		}
		if _, isType0 := f.self.(type0Font); code < 256 && !isType0 {
			encodingName := f.dict.GetCOSName(cos.Encoding)
			if encodingName != nil && !strings.HasPrefix(encodingName.Name(), "Identity") {
				// due to the conversion to an int it is no longer possible to
				// determine if the code is based on a one or two byte value. We
				// should consider to refactor that part of the code.
				// However, simple fonts with a predefined encoding are using one
				// byte codes so that we can limit the CMap mappings to one byte
				// codes by passing the origin length
				unicode, _ := f.toUnicodeCMap.ToUnicodeLength(code, 1)
				return unicode, nil
			}
		}
		unicode, _ := f.toUnicodeCMap.ToUnicode(code)
		return unicode, nil
	}

	// if no value has been produced, there is no way to obtain Unicode for the
	// character. this behaviour can be overridden in the concrete fonts, but
	// this method *must* return nothing here
	return "", nil
}

// Type returns the /Type entry of the font dictionary.
func (f *pdFont) Type() string { return f.dict.GetNameAsString(cos.Type, "") }

// SubType returns the /Subtype entry of the font dictionary.
func (f *pdFont) SubType() string { return f.dict.GetNameAsString(cos.Subtype, "") }

// getWidths returns the /Widths array, read once.
func (f *pdFont) getWidths() []*float32 {
	if !f.widthsRead {
		if array := f.dict.GetCOSArray(cos.Widths); array != nil {
			f.widths = array.ToNumberFloatList()
		} else {
			f.widths = nil
		}
		f.widthsRead = true
	}
	return f.widths
}

// FontMatrix returns the transform from glyph space to text space.
func (f *pdFont) FontMatrix() *util.Matrix { return defaultFontMatrix }

// SpaceWidth returns how wide a space is in this font.
func (f *pdFont) SpaceWidth() float32 {
	if f.fontWidthOfSpace != -1 {
		return f.fontWidthOfSpace
	}
	// Java catches every exception here and falls back to 250; the port does
	// the same with the errors that stand in for them.
	if f.toUnicodeCMap != nil && f.dict.ContainsKey(cos.ToUnicode) {
		spaceMapping := f.toUnicodeCMap.SpaceMapping()
		if spaceMapping > -1 {
			width, err := f.self.Width(spaceMapping)
			if err != nil {
				f.fontWidthOfSpace = 250
				return f.fontWidthOfSpace
			}
			f.fontWidthOfSpace = width
		}
	} else {
		// Java catches IllegalArgumentException and UnsupportedOperationException
		// round this one call -- "Happens if space is not available in the font
		// or if encoding isn't implemented". A Type 3 font's encode throws the
		// second outright, so the recover is not an edge case: it is the
		// ordinary path for every Type 3 font.
		//
		// PDFBOX-6292: not where encode answers with the glyph indexes of a
		// substitute, which say nothing about which code of the PDF is a space.
		if !f.self.isEncodedViaSubstitute() {
			if width, err := f.stringWidthOfSpace(); err == nil {
				// PDFBOX-5920: try with encoding, which gets the correct code
				f.fontWidthOfSpace = width
			}
		}
		if f.fontWidthOfSpace <= 0 {
			width, err := f.self.Width(32)
			if err != nil {
				f.fontWidthOfSpace = 250
				return f.fontWidthOfSpace
			}
			f.fontWidthOfSpace = width
		}
	}
	// try to get it from the font itself
	if f.fontWidthOfSpace <= 0 {
		width, err := f.self.WidthFromFont(32)
		if err != nil {
			f.fontWidthOfSpace = 250
			return f.fontWidthOfSpace
		}
		f.fontWidthOfSpace = width
		// use the average font width as fall back
		if f.fontWidthOfSpace <= 0 {
			f.fontWidthOfSpace = f.self.AverageFontWidth()
		}
	}
	return f.fontWidthOfSpace
}

// IsStandard14 reports whether the font is one of the fourteen every reader
// has.
func (f *pdFont) IsStandard14() bool {
	// this logic is based on Acrobat's behaviour, see PDFBOX-2372
	// embedded fonts never get special treatment
	if f.self.IsEmbedded() {
		return false
	}
	// if the name matches, this is a Standard 14 font
	return Standard14ContainsName(f.self.Name())
}

// String returns the font written out, as Java's toString does.
func (f *pdFont) String() string {
	return fmt.Sprintf("%T %s", f.self, f.self.Name())
}

// readCMap reads a CMap from the given object, which is either the name of a
// predefined CMap or a stream holding an embedded one.
func (f *pdFont) readCMap(base cos.Base) (*cmap.CMap, error) {
	if name, ok := base.(*cos.Name); ok {
		// predefined CMap
		return GetPredefinedCMap(name.Name())
	}
	if stream, ok := base.(*cos.Stream); ok {
		// embedded CMap
		input, err := stream.CreateView()
		if err != nil {
			return nil, err
		}
		defer pdfio.CloseQuietly(input)
		return ParseCMap(input)
	}
	return nil, errExpectedNameOrStream
}

// buildFontDescriptor builds a font descriptor out of AFM metrics, which is how
// a standard 14 font gets one.
//
// Port of org.apache.pdfbox.pdmodel.font.PDType1FontEmbedder.buildFontDescriptor.
// The rest of that class writes a font into a document, which a later slice
// ports; see migration/STATUS.md.
func buildFontDescriptor(metrics *afm.FontMetrics) *PDFontDescriptor {
	isSymbolic := metrics.EncodingScheme() == "FontSpecific"

	fd := NewPDFontDescriptor()
	fd.SetFontName(metrics.FontName())
	fd.SetFontFamily(metrics.FamilyName())
	fd.SetNonSymbolic(!isSymbolic)
	fd.SetSymbolic(isSymbolic)
	fd.SetFontBoundingBox(common.NewPDRectangleOfBoundingBox(metrics.FontBBox()))
	fd.SetItalicAngle(metrics.ItalicAngle())
	fd.SetAscent(metrics.Ascender())
	fd.SetDescent(metrics.Descender())
	fd.SetCapHeight(metrics.CapHeight())
	fd.SetXHeight(metrics.XHeight())
	fd.SetAverageWidth(metrics.AverageCharacterWidth())
	fd.SetCharacterSet(metrics.CharacterSet())
	fd.SetStemV(0) // for PDF/A
	return fd
}

// stringWidthOfSpace measures a single space, turning the panic a font that
// cannot encode one raises into an error.
//
// Java writes this as a try/catch round getStringWidth(" ") inside
// getSpaceWidth, catching IllegalArgumentException and
// UnsupportedOperationException. Both are unchecked, which this port maps to a
// panic, so the catch maps to a recover.
func (f *pdFont) stringWidthOfSpace() (width float32, err error) {
	defer func() {
		if r := recover(); r != nil {
			width = 0
			err = fmt.Errorf("font: %v", r)
		}
	}()
	return f.self.StringWidth(" ")
}
