package common_test

// PDPageLabels, which PDFMergerUtility reads and writes since PDFBOX-6296
// (a24de341b). The Java has no test of this class that reaches the lines below;
// each expectation is read off the Java source, with the commit that put it
// there named.

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common"
)

// threePages is a PageCounter, which is all PDPageLabels asks of a document.
type threePages struct{}

func (threePages) NumberOfPages() int { return 3 }

// TestPageLabelsSkipNullValue is d889154ad (PDFBOX-6296, "prevent
// ClassCastException"): the constructor that reads a dictionary puts a value
// into the labels only `if (key >= 0 && pageLabelRange instanceof
// PDPageLabelRange)`. A null in /Nums is not an instance of anything, so it is
// skipped, and what is already there -- the range at index 0 the constructor
// seeds -- stays.
func TestPageLabelsSkipNullValue(t *testing.T) {
	zero := cos.NewDictionary()
	zero.SetName(cos.S, "D")
	nums := cos.NewArray()
	nums.Add(cos.GetInteger(0))
	nums.Add(zero)
	nums.Add(cos.GetInteger(2))
	nums.Add(cos.NullObject)
	labels := cos.NewDictionary()
	labels.SetItem(cos.Nums, nums)

	pageLabels, err := common.NewPDPageLabelsOf(threePages{}, labels)
	if err != nil {
		t.Fatalf("NewPDPageLabelsOf: %v", err)
	}
	if got := pageLabels.PageRangeCount(); got != 1 {
		t.Errorf("the labels hold %d ranges, want 1: the null at index 2 is skipped", got)
	}
	if pageLabels.PageLabelRange(2) != nil {
		t.Error("the null value at index 2 became a range")
	}
	if pageLabels.PageLabelRange(0) == nil {
		t.Error("the range at index 0 is gone")
	}
}

// TestPageLabelsSkipNegativeKey is the other half of the same condition:
// `key >= 0`.
func TestPageLabelsSkipNegativeKey(t *testing.T) {
	negative := cos.NewDictionary()
	negative.SetName(cos.S, "R")
	nums := cos.NewArray()
	nums.Add(cos.GetInteger(-1))
	nums.Add(negative)
	labels := cos.NewDictionary()
	labels.SetItem(cos.Nums, nums)

	pageLabels, err := common.NewPDPageLabelsOf(threePages{}, labels)
	if err != nil {
		t.Fatalf("NewPDPageLabelsOf: %v", err)
	}
	if got := pageLabels.PageRangeCount(); got != 1 {
		t.Errorf("the labels hold %d ranges, want only the seeded one at index 0", got)
	}
	if pageLabels.PageLabelRange(-1) != nil {
		t.Error("the range at index -1 was kept")
	}
}
