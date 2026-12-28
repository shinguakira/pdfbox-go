package common_test

// JAVA-BUGS.md 90: what `PDStream.Filters` answers for a filter name written as
// an indirect reference.
//
// Java's `getFilters` hands the array's entries out as they were parsed, cast to
// `List<COSName>` without checking, so a `COSObject` reaches the caller as a
// name and the caller's first `getName()` raises `ClassCastException`. A Go
// slice of `*cos.Name` cannot hold a `*cos.Object`, and the port answers the
// name the reference points at.
//
// The expected value here comes from the specification — `/Filter` may be an
// indirect reference — not from the Java.
//
// Apache f4a6e1163 closed the second half of the entry: the entries are
// filtered by `COSName` after `getObject`, so one that is not a name is left
// out rather than handed over. `pdfbox6321_test.go` holds that answer.

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common"
)

func TestFiltersResolveAnIndirectName(t *testing.T) {
	stream := cos.NewStream(nil)
	filters := cos.NewArray()
	filters.Add(cos.NewObject(cos.DCTDecode))
	stream.SetItem(cos.Filter, filters)

	names := common.NewPDStream(stream).Filters()
	if len(names) != 1 {
		t.Fatalf("Filters() answered %d names, want one", len(names))
	}
	if names[0] == nil {
		t.Fatal("Filters() answered no name for an indirect /DCTDecode")
	}
	if got := names[0].Name(); got != "DCTDecode" {
		t.Errorf("Filters() answered %q, want DCTDecode", got)
	}
}
