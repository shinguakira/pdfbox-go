package text_test

// The two tests PDFBOX-6353 (a691def8b) added to Java as
// pdfbox/src/test/java/org/apache/pdfbox/text/PDFMarkedContentExtractorTest.java:
// one PDFMarkedContentExtractor walking several pages. Both documents and every
// expected value are the Java's.
//
// What they pin is the two lines dc5fbb31a put at the top of processPage:
// the overlapping text filter is cleared, because its positions are page
// coordinates, and so is the stack of open marked content, because marked
// content can't span pages.

import (
	"strings"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/documentinterchange/markedcontent"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/font"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/text"
)

// TestSameTextOnSeveralPagesWithReusedInstance is testSameTextOnSeveralPagesWithReusedInstance:
// text at the same position as identical text on an earlier page must not be
// suppressed as an overlapping duplicate when one extractor instance processes
// several pages.
func TestSameTextOnSeveralPagesWithReusedInstance(t *testing.T) {
	doc := pdmodel.NewPDDocument()
	defer doc.Close()
	addTestPage(t, doc, "Header", true)
	addTestPage(t, doc, "Header", true)

	extractor := text.NewPDFMarkedContentExtractor()
	for page := range doc.Pages().All {
		if err := extractor.ProcessPage(page); err != nil {
			t.Fatalf("ProcessPage: %v", err)
		}
	}

	markedContents := extractor.MarkedContents()
	if len(markedContents) != 2 {
		t.Fatalf("the extractor collected %d marked contents, want 2", len(markedContents))
	}
	if got := markedContentText(markedContents[0]); got != "Header" {
		t.Errorf("the text of the first marked content is %q, want %q", got, "Header")
	}
	if got := markedContentText(markedContents[1]); got != "Header" {
		t.Errorf("the text of the second marked content is %q, want %q", got, "Header")
	}
}

// TestUnclosedMarkedContentDoesNotSpanPages is testUnclosedMarkedContentDoesNotSpanPages:
// marked content left open at the end of a page must not swallow the marked
// content of the next page when one extractor instance processes several pages.
func TestUnclosedMarkedContentDoesNotSpanPages(t *testing.T) {
	doc := pdmodel.NewPDDocument()
	defer doc.Close()
	addTestPage(t, doc, "First", false)
	addTestPage(t, doc, "Second", true)

	extractor := text.NewPDFMarkedContentExtractor()
	for page := range doc.Pages().All {
		if err := extractor.ProcessPage(page); err != nil {
			t.Fatalf("ProcessPage: %v", err)
		}
	}

	markedContents := extractor.MarkedContents()
	if len(markedContents) != 2 {
		t.Fatalf("the extractor collected %d marked contents, want 2", len(markedContents))
	}
	if got := markedContentText(markedContents[0]); got != "First" {
		t.Errorf("the text of the first marked content is %q, want %q", got, "First")
	}
	if got := markedContentText(markedContents[1]); got != "Second" {
		t.Errorf("the text of the second marked content is %q, want %q", got, "Second")
	}
}

// addTestPage is addPage: a page with the given text in a /P marked content,
// which is closed or left open.
func addTestPage(t *testing.T, doc *pdmodel.PDDocument, content string, closeMarkedContent bool) {
	t.Helper()
	page := pdmodel.NewPDPage()
	doc.AddPage(page)

	cs, err := pdmodel.NewPDPageContentStream(doc, page)
	if err != nil {
		t.Fatalf("NewPDPageContentStream: %v", err)
	}
	helvetica, err := font.NewPDType1FontStandard14(font.Helvetica)
	if err != nil {
		t.Fatalf("NewPDType1FontStandard14: %v", err)
	}
	steps := []func() error{
		func() error { return cs.BeginMarkedContent(cos.P) },
		cs.BeginText,
		func() error { return cs.SetFont(helvetica, 12) },
		func() error { return cs.NewLineAtOffset(100, 700) },
		func() error { return cs.ShowText(content) },
		cs.EndText,
	}
	if closeMarkedContent {
		steps = append(steps, cs.EndMarkedContent)
	}
	for _, step := range steps {
		if err := step(); err != nil {
			t.Fatalf("writing the page: %v", err)
		}
	}
	if err := cs.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

// markedContentText is getText: the text of a marked content and of the marked
// content nested in it.
func markedContentText(markedContent *markedcontent.PDMarkedContent) string {
	var sb strings.Builder
	for _, content := range markedContent.Contents() {
		switch content := content.(type) {
		case *text.TextPosition:
			sb.WriteString(content.Unicode())
		case *markedcontent.PDMarkedContent:
			sb.WriteString(markedContentText(content))
		}
	}
	return sb.String()
}
