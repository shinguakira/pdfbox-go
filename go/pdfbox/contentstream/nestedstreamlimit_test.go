package contentstream_test

// Port of org.apache.pdfbox.contentstream.NestedStreamLimitTest: PDFBOX-6361,
// Apache f1cd30b8e, with its follow-up 9ca2e711f, which added the padding.
//
// Streams that call other streams several times multiply the work with each
// level, although the nesting depth is limited. Without a limit for the work,
// these documents don't finish. PDFStreamEngine now counts the operators it runs
// in streams called from within a stream called from the page, and stops
// running them once there are more than 100 for each operator above them, and
// at least ten million.
//
// Java's two tests only say that the document finishes within a minute. The
// last two tests are not Java's. They pin the numbers the limit is made of,
// which Java's commit has no test for.

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/contentstream"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/contentstream/operator"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/graphics/form"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/rendering"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/rendering/raster"
	pdftext "github.com/shinguakira/pdfbox-go/go/pdfbox/text"
)

const (
	nestedDepth  = 20
	nestedFanOut = "AAAA"
)

// nestedPadding is Java's PADDING, createPadding(200): cheap operators in each
// nested stream, so that the limit is reached after a few thousand glyphs or
// forms, and not only after millions of them, which takes long on slow machines.
var nestedPadding = strings.Repeat("1 w ", 200)

// finishesWithin is `@Timeout(value = 60, unit = SECONDS, threadMode =
// SEPARATE_THREAD)`: the work runs on a goroutine of its own, so that a stream
// that never ends fails the test instead of hanging it.
func finishesWithin(t *testing.T, limit time.Duration, work func() error) {
	t.Helper()
	done := make(chan error, 1)
	go func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				done <- fmt.Errorf("panicked: %v", recovered)
			}
		}()
		done <- work()
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(limit):
		t.Fatalf("did not finish within %v", limit)
	}
}

// TestType3GlyphFanOut: each glyph of a Type 3 font shows four glyphs of the
// next Type 3 font.
func TestType3GlyphFanOut(t *testing.T) {
	doc := pdmodel.NewPDDocument()
	defer doc.Close()
	page := pdmodel.NewPDPage()
	doc.AddPage(page)
	var font *cos.Dictionary
	for i := nestedDepth - 1; i >= 0; i-- {
		font = createType3Font(t, doc, font)
	}
	fonts := cos.NewDictionary()
	fonts.SetItem(cos.GetPDFName("F0"), font)
	resources := cos.NewDictionary()
	resources.SetItem(cos.Font, fonts)
	page.SetResources(pdmodel.NewPDResourcesOf(resources))
	page.SetContents(createStream(t, doc, "BT /F0 12 Tf (A) Tj ET"))

	finishesWithin(t, 60*time.Second, func() error {
		image, err := raster.RenderPageWithDPI(doc, 0, 10, rendering.RGB, false)
		if err != nil {
			return err
		}
		if image == nil {
			return errors.New("renderImageWithDPI answered no image")
		}
		return nil
	})
}

// TestFormFanOut: each form XObject draws the next form XObject four times.
func TestFormFanOut(t *testing.T) {
	doc := pdmodel.NewPDDocument()
	defer doc.Close()
	page := pdmodel.NewPDPage()
	doc.AddPage(page)
	var next *form.PDFormXObject
	for i := nestedDepth - 1; i >= 0; i-- {
		content := "/N Do /N Do /N Do /N Do"
		if next == nil {
			content = "0 0 1 1 re f"
		}
		outer := form.NewPDFormXObjectOfPDStream(createStream(t, doc, nestedPadding+content))
		outer.SetBBox(common.NewPDRectangleOfSize(10, 10))
		if next != nil {
			formResources := pdmodel.NewPDResources()
			formResources.PutXObject(cos.GetPDFName("N"), next)
			outer.SetResources(formResources)
		}
		next = outer
	}
	resources := pdmodel.NewPDResources()
	resources.PutXObject(cos.GetPDFName("X0"), next)
	page.SetResources(resources)
	page.SetContents(createStream(t, doc, "/X0 Do"))

	finishesWithin(t, 60*time.Second, func() error {
		_, err := pdftext.NewPDFTextStripper().GetText(doc)
		return err
	})
}

// createType3Font creates a Type 3 font with the glyph "A". The glyph shows four
// "A" of the given font, or fills a rectangle if there is none.
func createType3Font(t *testing.T, doc *pdmodel.PDDocument, nextFont *cos.Dictionary) *cos.Dictionary {
	t.Helper()
	font := cos.NewDictionary()
	font.SetItem(cos.Type, cos.Font)
	font.SetItem(cos.Subtype, cos.Type3)
	font.SetItem(cos.FontMatrix, createArray(0.001, 0, 0, 0.001, 0, 0))
	font.SetItem(cos.FontBBox, createArray(0, 0, 1000, 1000))
	font.SetInt(cos.FirstChar, 'A')
	font.SetInt(cos.LastChar, 'A')
	font.SetItem(cos.Widths, createArray(1000))

	differences := cos.NewArray()
	differences.Add(cos.GetInteger('A'))
	differences.Add(cos.A)
	encoding := cos.NewDictionary()
	encoding.SetItem(cos.Differences, differences)
	font.SetItem(cos.Encoding, encoding)

	glyph := "BT /N 1000 Tf (" + nestedFanOut + ") Tj ET"
	if nextFont == nil {
		glyph = "0 0 1000 1000 re f"
	}
	charProcs := cos.NewDictionary()
	charProcs.SetItem(cos.A, createStream(t, doc, "1000 0 0 0 1000 1000 d1 "+nestedPadding+glyph).COSObject())
	font.SetItem(cos.CharProcs, charProcs)

	if nextFont != nil {
		fonts := cos.NewDictionary()
		fonts.SetItem(cos.GetPDFName("N"), nextFont)
		resources := cos.NewDictionary()
		resources.SetItem(cos.Font, fonts)
		font.SetItem(cos.Resources, resources)
	}
	return font
}

func createArray(values ...float32) *cos.Array {
	array := cos.NewArray()
	for _, value := range values {
		array.Add(cos.NewFloat(value))
	}
	return array
}

func createStream(t *testing.T, doc *pdmodel.PDDocument, content string) *common.PDStream {
	t.Helper()
	stream := common.NewPDStreamOfDocument(doc)
	output, err := stream.CreateOutputStream()
	if err != nil {
		t.Fatalf("CreateOutputStream: %v", err)
	}
	if _, err := output.Write([]byte(content)); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if err := output.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	return stream
}

// nestedCounter is an engine that counts what it meets: the operators it has no
// processor for, which the streams below are padded with, and the forms it is
// asked to show. Do is the text extractor's, which walks into a form.
type nestedCounter struct {
	*contentstream.PDFStreamEngine
	pads  int
	forms int
}

func newNestedCounter() *nestedCounter {
	c := &nestedCounter{PDFStreamEngine: contentstream.NewPDFStreamEngine()}
	c.SetOverrides(c)
	c.AddOperator(contentstream.NewDrawObject(c.PDFStreamEngine))
	return c
}

func (c *nestedCounter) UnsupportedOperator(op *operator.Operator, operands []cos.Base) error {
	if op.Name() == "pad" {
		c.pads++
	}
	return nil
}

func (c *nestedCounter) ShowForm(f *form.PDFormXObject) error {
	c.forms++
	return c.PDFStreamEngine.ShowForm(f)
}

// nestedPage returns a page that draws the form X, which draws the form Y
// calls times, which holds pads operators of its own. The page itself starts
// with topLevel operators of its own.
//
// The page and X run at levels 0 and 1, which the limit counts as the page's
// own operators. Y runs at level 2, which it counts as nested.
func nestedPage(t *testing.T, doc *pdmodel.PDDocument, topLevel, calls, pads int) *pdmodel.PDPage {
	t.Helper()
	y := form.NewPDFormXObjectOfPDStream(createStream(t, doc, strings.Repeat("pad ", pads)))
	y.SetBBox(common.NewPDRectangleOfSize(10, 10))

	x := form.NewPDFormXObjectOfPDStream(createStream(t, doc, strings.Repeat("/Y Do ", calls)))
	x.SetBBox(common.NewPDRectangleOfSize(10, 10))
	xResources := pdmodel.NewPDResources()
	xResources.PutXObject(cos.GetPDFName("Y"), y)
	x.SetResources(xResources)

	page := pdmodel.NewPDPage()
	doc.AddPage(page)
	resources := pdmodel.NewPDResources()
	resources.PutXObject(cos.GetPDFName("X"), x)
	page.SetResources(resources)
	page.SetContents(createStream(t, doc, strings.Repeat("top ", topLevel)+"/X Do"))
	return page
}

// TestNestedOperatorsAreLimitedToTenMillion: the few thousand operators above
// the nested streams allow a few hundred thousand at a hundred for each, so the
// ten million that every page is allowed are the limit. The ten millionth
// operator is the last that runs; the form that comes next and every form after
// it are skipped, and the forms in the stream above are still drawn.
//
// The next page, on the same engine, starts over: the count and the limit
// belong to the page, which initPage sets up.
func TestNestedOperatorsAreLimitedToTenMillion(t *testing.T) {
	const calls, pads = 4000, 5000 // twenty million nested operators in all
	doc := pdmodel.NewPDDocument()
	defer doc.Close()
	counter := newNestedCounter()

	if err := counter.ProcessPage(nestedPage(t, doc, 0, calls, pads)); err != nil {
		t.Fatalf("ProcessPage: %v", err)
	}
	if want := 10_000_000; counter.pads != want {
		t.Errorf("%d nested operators ran, want %d", counter.pads, want)
	}
	if want := 1 + calls; counter.forms != want {
		t.Errorf("%d forms were shown, want %d: the stream above the limit "+
			"goes on drawing, the nested ones are skipped", counter.forms, want)
	}

	before := counter.pads
	if err := counter.ProcessPage(nestedPage(t, doc, 0, 3, 7)); err != nil {
		t.Fatalf("ProcessPage of the next page: %v", err)
	}
	if got, want := counter.pads-before, 3*7; got != want {
		t.Errorf("the next page ran %d nested operators, want %d: the limit "+
			"of the page before is still in force", got, want)
	}
}

// TestNestedOperatorsAreLimitedInProportionToThoseAbove: a page with many
// operators of its own is allowed more, a hundred nested operators for each.
func TestNestedOperatorsAreLimitedInProportionToThoseAbove(t *testing.T) {
	const topLevel, calls, pads = 110_000, 4000, 5000
	doc := pdmodel.NewPDDocument()
	defer doc.Close()
	counter := newNestedCounter()

	if err := counter.ProcessPage(nestedPage(t, doc, topLevel, calls, pads)); err != nil {
		t.Fatalf("ProcessPage: %v", err)
	}
	// The page has topLevel operators and the Do of X, and X has a Do for each
	// of the forms it started, so the limit is a hundred times one more than
	// those at the moment it is reached, and can not be more than a hundred
	// times all of them.
	if least := 100 * (topLevel + 1); counter.pads < least {
		t.Errorf("%d nested operators ran, want at least %d", counter.pads, least)
	}
	if most := 100 * (topLevel + 1 + calls); counter.pads > most {
		t.Errorf("%d nested operators ran, want at most %d", counter.pads, most)
	}
	if counter.pads <= 10_000_000 {
		t.Errorf("%d nested operators ran, want more than the ten million "+
			"that every page is allowed", counter.pads)
	}
}
