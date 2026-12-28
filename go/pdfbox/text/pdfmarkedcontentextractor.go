package text

import (
	markedcontentpr "github.com/shinguakira/pdfbox-go/go/pdfbox/contentstream/operator/markedcontent"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/documentinterchange/markedcontent"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/font"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/graphics/form"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/interactive/annotation"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/util"
)

// PDFMarkedContentExtractor collects the marked content of a page, with the
// text of each sequence in it.
//
// Since PDFBOX-6303 every sequence it collects carries the StructParent of the
// page, form or annotation it is drawn in, which is the key of its entry in
// the /ParentTree; it is -1 where that has none, and for what a Type 3 glyph
// procedure draws.
//
// An extractor is not safe for concurrent use: it keeps what it has collected
// and the StructParent being applied between calls.
//
// Port of org.apache.pdfbox.text.PDFMarkedContentExtractor.
type PDFMarkedContentExtractor struct {
	*LegacyPDFStreamEngine

	suppressDuplicateOverlappingText bool
	markedContents                   []*markedcontent.PDMarkedContent
	currentMarkedContents            []*markedcontent.PDMarkedContent
	overlappingTextFilter            *overlappingTextFilter
	currentStructParent              int
}

// NewPDFMarkedContentExtractor returns an extractor with nothing collected yet.
func NewPDFMarkedContentExtractor() *PDFMarkedContentExtractor {
	e := &PDFMarkedContentExtractor{
		LegacyPDFStreamEngine:            NewLegacyPDFStreamEngine(),
		suppressDuplicateOverlappingText: true,
		overlappingTextFilter:            newOverlappingTextFilter(),
		currentStructParent:              -1,
	}
	e.SetOverrides(e)
	e.SetProcessTextPosition(e.ProcessTextPosition)
	// Java registers the five marked content operators and its own DrawObject.
	// The legacy engine above has already registered the five.
	e.AddOperator(markedcontentpr.NewDrawObject(e.PDFStreamEngine))
	return e
}

// IsSuppressDuplicateOverlappingText reports whether text drawn twice in one
// place is collected once.
func (e *PDFMarkedContentExtractor) IsSuppressDuplicateOverlappingText() bool {
	return e.suppressDuplicateOverlappingText
}

// SetSuppressDuplicateOverlappingText sets whether text drawn twice in one
// place is collected once.
func (e *PDFMarkedContentExtractor) SetSuppressDuplicateOverlappingText(value bool) {
	e.suppressDuplicateOverlappingText = value
}

// BeginMarkedContentSequence handles the BDC and BMC operators, opening a
// sequence.
func (e *PDFMarkedContentExtractor) BeginMarkedContentSequence(tag *cos.Name, properties *cos.Dictionary) {
	content := markedcontent.Create(tag, properties)
	content.SetStructParent(e.currentStructParent)
	if len(e.currentMarkedContents) == 0 {
		e.markedContents = append(e.markedContents, content)
	} else {
		currentMarkedContent := e.currentMarkedContents[len(e.currentMarkedContents)-1]
		currentMarkedContent.AddMarkedContent(content)
	}
	e.currentMarkedContents = append(e.currentMarkedContents, content)
}

// EndMarkedContentSequence handles the EMC operator, closing a sequence.
func (e *PDFMarkedContentExtractor) EndMarkedContentSequence() {
	if n := len(e.currentMarkedContents); n != 0 {
		e.currentMarkedContents = e.currentMarkedContents[:n-1]
	}
}

// MarkedContentPoint handles the MP and DP operators.
func (e *PDFMarkedContentExtractor) MarkedContentPoint(tag *cos.Name, properties *cos.Dictionary) {
	// Nothing happens here yet. If you know anything useful that should happen,
	// please tell us.
	e.LegacyPDFStreamEngine.MarkedContentPoint(tag, properties)
}

// XObject adds an XObject to the sequence being collected.
func (e *PDFMarkedContentExtractor) XObject(xobject any) {
	if n := len(e.currentMarkedContents); n != 0 {
		e.currentMarkedContents[n-1].AddXObject(xobject)
	}
}

// ProcessTextPosition adds the position to the sequence being collected,
// dropping it where it duplicates one already there.
//
// Whether it duplicates one is the question PDFTextStripper asks, and the
// extractor puts it to the same overlappingTextFilter. Until PDFBOX-6353 it
// carried a copy of that check, which kept a list for each string, read the
// whole list for every position, and was not emptied when a page ended.
func (e *PDFMarkedContentExtractor) ProcessTextPosition(text *TextPosition) error {
	showCharacter := !e.suppressDuplicateOverlappingText ||
		e.overlappingTextFilter.accept(text)
	if showCharacter && len(e.currentMarkedContents) != 0 {
		e.currentMarkedContents[len(e.currentMarkedContents)-1].AddText(text)
	}
	return nil
}

// MarkedContents returns the sequences the extractor has collected.
func (e *PDFMarkedContentExtractor) MarkedContents() []*markedcontent.PDMarkedContent {
	return e.markedContents
}

// ShowForm shows a form XObject, the sequences of which belong to the form's
// /StructParents, and puts the value that was current back afterwards.
//
// Port of the showForm PDFBOX-6303 added; its finally is the defer.
func (e *PDFMarkedContentExtractor) ShowForm(f *form.PDFormXObject) error {
	savedStructParent := e.currentStructParent
	e.currentStructParent = f.StructParents()
	defer func() { e.currentStructParent = savedStructParent }()
	return e.LegacyPDFStreamEngine.ShowForm(f)
}

// ShowTransparencyGroup shows a transparency group, which is a form in Java
// and gets the same treatment as one.
//
// Port of the showTransparencyGroup PDFBOX-6303 added.
func (e *PDFMarkedContentExtractor) ShowTransparencyGroup(group *form.PDTransparencyGroup) error {
	savedStructParent := e.currentStructParent
	e.currentStructParent = group.StructParents()
	defer func() { e.currentStructParent = savedStructParent }()
	return e.LegacyPDFStreamEngine.ShowTransparencyGroup(group)
}

// ProcessPage collects the marked content of a page, the sequences of its own
// content stream belonging to its /StructParents.
//
// Port of the processPage PDFBOX-6303 added. PDFBOX-6353 made it start the page
// with nothing left of the one before: the filter's positions are page
// coordinates, so text at the same place on the next page is not a duplicate of
// it, and marked content can't span pages, so a sequence the last page left open
// does not take the next page's sequences as its children.
func (e *PDFMarkedContentExtractor) ProcessPage(page *pdmodel.PDPage) error {
	e.currentStructParent = page.StructParents()
	// positions are page coordinates, and marked content can't span pages
	e.overlappingTextFilter.clear()
	e.currentMarkedContents = nil
	return e.LegacyPDFStreamEngine.ProcessPage(page)
}

// ShowAnnotation shows the appearance of an annotation, the sequences of which
// belong to the annotation's /StructParent.
//
// Java overrides processAnnotation, which showAnnotation calls once it has the
// appearance. Go embedding does not dispatch, and processAnnotation here is
// not one of the hooks the engine calls through, so the override is on the
// caller instead and repeats its two lines: the appearance, and the call.
//
// Java puts back "int savedStructParent = -1" and not the value that was
// current before, so a stream processed after an annotation is stamped with -1
// where the page's value was. That looks like a slip, since the other three
// overrides save the value they replace; it is ported as it is, and the Go
// tests say so.
func (e *PDFMarkedContentExtractor) ShowAnnotation(a annotation.PDAnnotation) error {
	appearance := e.Overrides().Appearance(a)
	if appearance == nil {
		return nil
	}
	savedStructParent := -1
	e.currentStructParent = a.COSObject().(*cos.Dictionary).GetInt(cos.StructParent)
	defer func() { e.currentStructParent = savedStructParent }()
	return e.ProcessAnnotation(a, appearance)
}

// ShowType3Glyph shows one glyph of a Type 3 font. What its procedure draws has
// no StructParent of its own, so it is -1 there, and the value that was
// current comes back afterwards.
//
// Java overrides processType3Stream, which showType3Glyph calls after the
// recursion check PDFBOX-6266 put in front of it. The port has no hook for
// processType3Stream, so this wraps the caller; the only difference is that
// a glyph skipped for being nested too deep sees -1 as well, and it draws
// nothing.
func (e *PDFMarkedContentExtractor) ShowType3Glyph(textRenderingMatrix *util.Matrix,
	f *font.PDType3Font, code int, displacement util.Vector) error {
	savedStructParent := e.currentStructParent
	e.currentStructParent = -1
	defer func() { e.currentStructParent = savedStructParent }()
	return e.LegacyPDFStreamEngine.ShowType3Glyph(textRenderingMatrix, f, code, displacement)
}
