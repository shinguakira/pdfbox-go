package digitalsignature_test

// PDFBOX-6321 (a034ce948): COSArray.toCOSNameStringList and
// toCOSStringStringList pass over an entry of the other type, where they threw
// ClassCastException. PDSeedValue's four array getters call them.

import (
	"slices"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/interactive/digitalsignature"
)

// TestSeedValueSubFilterSkipsWhatIsNotAName reads `[(x) /adbe.pkcs7.detached]`.
func TestSeedValueSubFilterSkipsWhatIsNotAName(t *testing.T) {
	seed := digitalsignature.NewPDSeedValue()
	subFilters := cos.NewArray()
	subFilters.Add(cos.NewStringObj("x"))
	subFilters.Add(cos.GetPDFName("adbe.pkcs7.detached"))
	seed.Dictionary().SetItem(cos.SubFilter, subFilters)

	want := []string{"adbe.pkcs7.detached"}
	if got := seed.SubFilter(); !slices.Equal(got, want) {
		t.Errorf("SubFilter() = %q, want %q", got, want)
	}
}

// TestSeedValueDigestMethodSkipsWhatIsNotAName reads `[/SHA256 (x) /SHA512]`.
func TestSeedValueDigestMethodSkipsWhatIsNotAName(t *testing.T) {
	seed := digitalsignature.NewPDSeedValue()
	digests := cos.NewArray()
	digests.Add(cos.GetPDFName("SHA256"))
	digests.Add(cos.NewStringObj("x"))
	digests.Add(cos.GetPDFName("SHA512"))
	seed.Dictionary().SetItem(cos.DigestMethod, digests)

	want := []string{"SHA256", "SHA512"}
	if got := seed.DigestMethod(); !slices.Equal(got, want) {
		t.Errorf("DigestMethod() = %q, want %q", got, want)
	}
}

// TestSeedValueReasonsSkipsWhatIsNotAString reads `[/x (A) 3 (B)]`, and the same
// for /LegalAttestation.
func TestSeedValueReasonsSkipsWhatIsNotAString(t *testing.T) {
	seed := digitalsignature.NewPDSeedValue()
	entries := func() *cos.Array {
		a := cos.NewArray()
		a.Add(cos.GetPDFName("x"))
		a.Add(cos.NewStringObj("A"))
		a.Add(cos.IntegerThree)
		a.Add(cos.NewStringObj("B"))
		return a
	}
	seed.Dictionary().SetItem(cos.Reasons, entries())
	seed.Dictionary().SetItem(cos.LegalAttestation, entries())

	want := []string{"A", "B"}
	if got := seed.Reasons(); !slices.Equal(got, want) {
		t.Errorf("Reasons() = %q, want %q", got, want)
	}
	if got := seed.LegalAttestation(); !slices.Equal(got, want) {
		t.Errorf("LegalAttestation() = %q, want %q", got, want)
	}
}
