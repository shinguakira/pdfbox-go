package encryption_test

// JAVA-BUGS 25: `getRecipientsLength` casts a missing /Recipients to a COSArray
// and dereferences it.

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/encryption"
)

// TestRecipientsLengthOfADictionaryWithNone is the defect.
//
// `getItem` is documented to answer null for a key that is not there, and the
// method casts and calls `size()` on it. Every other accessor on this class
// answers a default for a missing entry.
//
// The expected value is what a count of nothing is.
func TestRecipientsLengthOfADictionaryWithNone(t *testing.T) {
	enc := encryption.NewPDEncryption()
	if got := enc.RecipientsLength(); got != 0 {
		t.Errorf("RecipientsLength() is %d for a dictionary with no /Recipients, want 0", got)
	}
}

// TestRecipientsLengthOfAnIndirectArray is the other half of the fix.
//
// Java reads /Recipients with `getCOSArray`, which goes through
// `getDictionaryObject` and so resolves an indirect reference; the count is the
// size of the array the reference points at.
//
// The expected value is the array's size, which is what `size()` answers.
func TestRecipientsLengthOfAnIndirectArray(t *testing.T) {
	recipients := cos.NewArray()
	recipients.Add(cos.NewStringObjBytes([]byte("one")))
	recipients.Add(cos.NewStringObjBytes([]byte("two")))

	dictionary := cos.NewDictionary()
	dictionary.SetItem(cos.Recipients, cos.NewObject(recipients))

	enc := encryption.NewPDEncryptionOf(dictionary)
	if got := enc.RecipientsLength(); got != 2 {
		t.Errorf("RecipientsLength() is %d for an indirect /Recipients of two, want 2", got)
	}
}
