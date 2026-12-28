package filter

// JAVA-BUGS 32: `ASCII85InputStream.read()` resets `index` to 0 before it
// reads a group and returns -1 from inside the group loop when the stream ends
// part way through one, leaving `n` at the previous group's 4; the next read
// finds `index < n` and hands that group out a second time.

import (
	"bytes"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
)

// TestASCII85TruncatedStreamDoesNotRepeatItsLastGroup is the defect.
//
// The expected value is a prefix of the original: a stream that stops part way
// through a group has decoded everything before that group and nothing after
// it, so what comes back is what the complete groups held. Java answers those
// bytes and then the last four of them again.
func TestASCII85TruncatedStreamDoesNotRepeatItsLastGroup(t *testing.T) {
	original := bytes.Repeat([]byte("the quick brown fox jumps over the lazy dog. "), 30)

	var encoded bytes.Buffer
	if err := (ASCII85{}).Encode(&encoded, bytes.NewReader(original),
		cos.NewDictionary()); err != nil {
		t.Fatalf("Encode: %v", err)
	}

	truncated := encoded.Bytes()[:encoded.Len()/2]
	var decoded bytes.Buffer
	_, _ = (ASCII85{}).Decode(&decoded, bytes.NewReader(truncated), cos.NewDictionary(), 0)

	got := decoded.Bytes()
	if len(got) == 0 {
		t.Fatal("a truncated stream yielded nothing; partial data must survive")
	}
	if !bytes.HasPrefix(original, got) {
		// name the repeat, since that is the shape the failure takes
		t.Errorf("the decoded %d bytes are not a prefix of the original; "+
			"the tail is %q", len(got), got[max(0, len(got)-8):])
	}
}

// TestASCII85WholeStreamIsUnchanged keeps the end that is not truncation: a
// stream that ends on a group boundary, with the terminator, decodes to all of
// its bytes and no fewer.
func TestASCII85WholeStreamIsUnchanged(t *testing.T) {
	original := []byte("the quick brown fox jumps over the lazy dog.")

	var encoded bytes.Buffer
	if err := (ASCII85{}).Encode(&encoded, bytes.NewReader(original),
		cos.NewDictionary()); err != nil {
		t.Fatalf("Encode: %v", err)
	}
	var decoded bytes.Buffer
	if _, err := (ASCII85{}).Decode(&decoded, bytes.NewReader(encoded.Bytes()),
		cos.NewDictionary(), 0); err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if !bytes.Equal(decoded.Bytes(), original) {
		t.Errorf("the round trip gave %q, want %q", decoded.Bytes(), original)
	}
}

// TestASCII85WithoutAnEndMarker is ASCII85InputStreamTest.testPDFBOX6317: a
// stream that has no end of data marker ends its last group the way ~> does,
// whether that group is whole, cut short, or the single character z.
func TestASCII85WithoutAnEndMarker(t *testing.T) {
	const endMarker = "~>"
	const s1 = `87cURD]i,"Ebo80`
	const s2 = "87cURD]i"
	const s3 = "z"
	for _, c := range []struct {
		encoded string
		want    string
	}{
		{s1 + endMarker, "Hello World!"},
		{s1, "Hello World!"},
		{s2 + endMarker, "Hello "},
		{s2, "Hello "},
		{s3, "\000\000\000\000"},
	} {
		var decoded bytes.Buffer
		if _, err := (ASCII85{}).Decode(&decoded, bytes.NewReader([]byte(c.encoded)),
			cos.NewDictionary(), 0); err != nil {
			t.Errorf("decoding %q: %v", c.encoded, err)
			continue
		}
		if decoded.String() != c.want {
			t.Errorf("decoding %q gave %q, want %q", c.encoded, decoded.String(), c.want)
		}
	}
}
