package multipdf_test

// Ported from
// pdfbox/src/test/java/org/apache/pdfbox/multipdf/PageExtractorTest.java.

import (
	"math"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/multipdf"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel"
)

const inputFixture = "../../../pdfbox/src/test/resources/input/"

// closeDoc is the helper of the same name in the Java test: a close whose
// failure is swallowed.
func closeDoc(doc *pdmodel.PDDocument) {
	if doc != nil {
		_ = doc.Close() /* Can't do much about this... */
	}
}

// TestExtract is testExtract: test of extract method, of class
// org.apache.pdfbox.util.PageExtractor.
func TestExtract(t *testing.T) {
	// this should work for most users
	sourcePdf, err := pdfbox.LoadPDF(inputFixture + "cweb.pdf")
	if err != nil {
		t.Fatalf("LoadPDF: %v", err)
	}
	defer closeDoc(sourcePdf)

	extract := func(instance *multipdf.PageExtractor) *pdmodel.PDDocument {
		t.Helper()
		result, err := instance.Extract()
		if err != nil {
			t.Fatalf("Extract: %v", err)
		}
		return result
	}
	assertPages := func(want int, result *pdmodel.PDDocument) {
		t.Helper()
		if got := result.NumberOfPages(); got != want {
			t.Errorf("NumberOfPages() = %d, want %d", got, want)
		}
	}

	instance := multipdf.NewPageExtractor(sourcePdf)
	result := extract(instance)
	assertPages(sourcePdf.NumberOfPages(), result)
	closeDoc(result)

	instance = multipdf.NewPageExtractorOfRange(sourcePdf, 1, 1)
	result = extract(instance)
	assertPages(1, result)
	closeDoc(result)

	instance = multipdf.NewPageExtractorOfRange(sourcePdf, 1, 5)
	result = extract(instance)
	assertPages(5, result)
	closeDoc(result)

	instance = multipdf.NewPageExtractorOfRange(sourcePdf, 5, 10)
	result = extract(instance)
	assertPages(6, result)
	closeDoc(result)

	instance = multipdf.NewPageExtractorOfRange(sourcePdf, 2, 1)
	result = extract(instance)
	assertPages(0, result)
	closeDoc(result)

	instance = multipdf.NewPageExtractorOfRange(sourcePdf, 0, 1)
	result = extract(instance)
	assertPages(1, result)
	closeDoc(result)

	instance = multipdf.NewPageExtractorOfRange(sourcePdf, 99, 1)
	result = extract(instance)
	assertPages(0, result)
	closeDoc(result)

	instance = multipdf.NewPageExtractorOfRange(sourcePdf, 99, 100)
	result = extract(instance)
	assertPages(0, result)
	closeDoc(result)
}

// TestExtractCountsInThirtyTwoBits is the guard at the top of extract(), which
// Java evaluates in int. For an end page of Integer.MAX_VALUE and a start page
// of 0, `endPage - startPage + 1` is 2147483648, which an int cannot hold: it
// wraps to Integer.MIN_VALUE, is not above zero, and the answer is the blank
// document for a range that plainly holds the whole source. That looks wrong,
// and it is the Java's, so it is carried.
//
// Both expected values are the wrapped 32 bit sums, worked out from the Java
// source: 2147483647 - 0 + 1 is -2147483648, and 5 - (-2147483648) + 1 is
// 2147483654, which is -2147483642 once it wraps.
func TestExtractCountsInThirtyTwoBits(t *testing.T) {
	sourcePdf, err := pdfbox.LoadPDF(inputFixture + "cweb.pdf")
	if err != nil {
		t.Fatalf("LoadPDF: %v", err)
	}
	defer closeDoc(sourcePdf)

	for _, c := range []struct {
		name       string
		start, end int
	}{
		{"end page of Integer.MAX_VALUE from page 0", 0, math.MaxInt32},
		{"start page of Integer.MIN_VALUE", math.MinInt32, 5},
	} {
		result, err := multipdf.NewPageExtractorOfRange(sourcePdf, c.start, c.end).Extract()
		if err != nil {
			t.Fatalf("%s: Extract: %v", c.name, err)
		}
		if got := result.NumberOfPages(); got != 0 {
			t.Errorf("%s: NumberOfPages() = %d, want the blank document", c.name, got)
		}
		closeDoc(result)
	}
}
