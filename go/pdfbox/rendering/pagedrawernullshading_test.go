package rendering

// Port of org.apache.pdfbox.rendering.PageDrawerTest, which has the one test
// that PDFBOX-6420 added: Apache ae0f57c63 "avoid NPE", with its tests b62d91e4b
// and d25bc0af0.
//
// A shading pattern without a /Shading entry is painted transparent, which
// getPaint says. intersectShadingBBox, which runs before the fill, asked that
// missing shading for its bounding box all the same, and Java threw a
// NullPointerException. Java's test only asks that rendering such a page does
// not throw, and so does this one; that the rectangle is filled, in the
// colour getPaint answers, is what `TRANSPARENT_PAINT = new Color(0, 0, 0, 0)`
// and the `fill` that follows it come to.

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel"
	gcolor "github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/graphics/color"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/graphics/pattern"
)

// TestNullShading is PageDrawerTest.testNullShading.
func TestNullShading(t *testing.T) {
	doc := pdmodel.NewPDDocument()
	defer doc.Close()
	page := pdmodel.NewPDPage()
	doc.AddPage(page)
	resources := pdmodel.NewPDResources()
	page.SetResources(resources)

	shadingPattern := pattern.NewPDShadingPattern()
	patternName := resources.AddPattern(shadingPattern)

	contentStream, err := pdmodel.NewPDPageContentStream(doc, page)
	if err != nil {
		t.Fatalf("NewPDPageContentStream: %v", err)
	}
	patternColorSpace := pattern.NewPDPattern(nil)
	if err := contentStream.SetNonStrokingColor(
		gcolor.NewPDColorOfPattern(patternName, patternColorSpace)); err != nil {
		t.Fatalf("SetNonStrokingColor: %v", err)
	}
	if err := contentStream.AddRect(100, 100, 200, 200); err != nil {
		t.Fatalf("AddRect: %v", err)
	}
	if err := contentStream.Fill(); err != nil {
		t.Fatalf("Fill: %v", err)
	}
	if err := contentStream.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	backend := newRecordingBackend()
	if err := NewPDFRenderer(doc).RenderPageToBackend(0, backend, 1, 1, Export); err != nil {
		t.Fatalf("rendering a page whose shading pattern has no shading: %v", err)
	}
	wantDrawn(t, backend, "fill [100.00 100.00 200.00 200.00] paint=color(0.000 0.000 0.000 0.000)")
}
