package common_test

// PDFBOX-6321, Apache f4a6e1163, and the second half of the entry that was
// JAVA-BUGS.md 90.
//
// PDStream.getFilters cast the whole /Filter array to List<COSName> without
// checking, so an entry that was not a name reached the caller as one and
// failed at the caller's first getName(). It reads each entry with
// getObject(i) now and keeps it only when it is a COSName, so such an entry is
// absent from the list rather than present and unusable:
//
//	COSBase base = filterArray.getObject(i);
//	if (base instanceof COSName)
//	{
//	    filterList.add((COSName) base);
//	}
//
// The port could not carry the unchecked cast -- a []*cos.Name cannot hold a
// *cos.Object -- and read each entry with GetObject already. What it did carry
// was the entry that is still not a name once the reference is followed: the
// failed assertion gave a nil *cos.Name and the port appended it. The counts
// below are the Java's.
//
// The decoding half of the entry, COSStream.getFilterList, is pinned in
// go/pdfbox/cos/pdfbox6321filter_test.go.

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common"
)

// TestFiltersLeaveOutAnEntryThatIsNotAName is /Filter [ /FlateDecode 3 ]. Java
// answers one name; the port answered two, the second of them nil.
func TestFiltersLeaveOutAnEntryThatIsNotAName(t *testing.T) {
	stream := cos.NewStream(nil)
	filters := cos.NewArray()
	filters.Add(cos.FlateDecode)
	filters.Add(cos.GetInteger(3))
	stream.SetItem(cos.Filter, filters)

	names := common.NewPDStream(stream).Filters()
	if len(names) != 1 {
		t.Fatalf("Filters() answered %d names, want one", len(names))
	}
	if got := names[0].Name(); got != "FlateDecode" {
		t.Errorf("Filters() answered %q, want FlateDecode", got)
	}
}

// TestFiltersLeaveOutAnIndirectEntryThatIsNotAName is the same thing behind a
// reference, which is the order the Java does it in: getObject first, then the
// instanceof. A reference to a name is kept, a reference to anything else is
// left out.
func TestFiltersLeaveOutAnIndirectEntryThatIsNotAName(t *testing.T) {
	stream := cos.NewStream(nil)
	filters := cos.NewArray()
	filters.Add(cos.NewObject(cos.ASCIIHexDecode))
	filters.Add(cos.NewObject(cos.GetInteger(3)))
	stream.SetItem(cos.Filter, filters)

	names := common.NewPDStream(stream).Filters()
	if len(names) != 1 {
		t.Fatalf("Filters() answered %d names, want one", len(names))
	}
	if got := names[0].Name(); got != "ASCIIHexDecode" {
		t.Errorf("Filters() answered %q, want ASCIIHexDecode", got)
	}
}
