package cos_test

// PDFBOX-6321, Apache 2d4a953c4 and f4a6e1163, in the sync of 2026-12-12, and
// the entry that was JAVA-BUGS.md 90.
//
// A /Filter array may hold indirect references, like any array in a PDF.
// COSStream.getFilterList read it with get(i), which hands back the COSObject
// rather than what it points at, so the stream was refused with "Forbidden type
// in filter array" and the page it belonged to was lost. qpdf keeps three such
// files. Apache now reads it with getObject(i), so the reference is followed and
// only a genuinely wrong entry is refused.
//
// PDStream.getFilters had the same shape and was fixed beside it: it cast the
// whole array to List<COSName>, so a non-name entry only failed when it was
// read; it now leaves such an entry out.

import (
	"bytes"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
)

// TestFilterArrayFollowsAnIndirectReference is the decoding half. The filter
// name sits behind a reference, which is what the qpdf documents do.
func TestFilterArrayFollowsAnIndirectReference(t *testing.T) {
	input := []byte(streamTestInput)
	encoded := encodeData(t, input, cos.FlateDecode)

	s := newTestStream()
	w, err := s.CreateRawWriter()
	if err != nil {
		t.Fatalf("CreateRawWriter: %v", err)
	}
	if _, err := w.Write(encoded); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// /Filter [ 5 0 R ], the reference resolving to /FlateDecode
	array := cos.NewArray()
	array.Add(cos.NewObject(cos.FlateDecode))
	s.SetItem(cos.Filter, array)

	defer s.Close()
	r, err := s.CreateReader()
	if err != nil {
		t.Fatalf("CreateReader: %v", err)
	}
	var decoded bytes.Buffer
	if _, err := decoded.ReadFrom(r); err != nil {
		t.Fatalf("reading the stream: %v", err)
	}
	if !bytes.Equal(decoded.Bytes(), input) {
		t.Errorf("decoded %q, want %q", decoded.Bytes(), input)
	}
}

// TestFilterArrayStillRefusesAnEntryThatIsNotAName is the guard: following the
// reference must not make the refusal go away, only move it to the entry that
// deserves it. The Java keeps throwing "Forbidden type in filter array" for a
// dereferenced entry that is not a COSName.
func TestFilterArrayStillRefusesAnEntryThatIsNotAName(t *testing.T) {
	s := newTestStream()
	w, err := s.CreateRawWriter()
	if err != nil {
		t.Fatalf("CreateRawWriter: %v", err)
	}
	if _, err := w.Write([]byte("whatever")); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	array := cos.NewArray()
	array.Add(cos.GetInteger(3))
	s.SetItem(cos.Filter, array)

	defer s.Close()
	if _, err := s.CreateReader(); err == nil {
		t.Fatal("an integer in the filter array was accepted")
	}
}
