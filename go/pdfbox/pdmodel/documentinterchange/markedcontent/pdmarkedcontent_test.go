package markedcontent_test

// The StructParent PDFBOX-6303 (8dea3513b) put on PDMarkedContent. The Java has
// no test of it of its own: PDFMergerUtilityTest.checkWithNumberTree reads it
// back. These are what the three members do, read off the Java source.

import (
	"strings"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/documentinterchange/markedcontent"
)

// TestStructParentIsMinusOneUntilSet is `private int structParent = -1`: "the
// StructParents key to which this content was associated (a page or form
// XObject), or -1 if none".
func TestStructParentIsMinusOneUntilSet(t *testing.T) {
	properties := cos.NewDictionary()
	properties.SetInt(cos.MCID, 3)

	for name, content := range map[string]*markedcontent.PDMarkedContent{
		"NewPDMarkedContent": markedcontent.NewPDMarkedContent(cos.GetPDFName("Span"), properties),
		"Create":             markedcontent.Create(cos.GetPDFName("Span"), properties),
		"Create of artifact": markedcontent.Create(cos.Artifact, nil),
		"no tag":             markedcontent.NewPDMarkedContent(nil, nil),
	} {
		if got := content.StructParent(); got != -1 {
			t.Errorf("%s: getStructParent() is %d before it is set, want -1", name, got)
		}
	}
}

// TestSetStructParent is the setter and the getter.
func TestSetStructParent(t *testing.T) {
	content := markedcontent.NewPDMarkedContent(cos.GetPDFName("P"), nil)
	content.SetStructParent(12)
	if got := content.StructParent(); got != 12 {
		t.Errorf("getStructParent() is %d after setStructParent(12), want 12", got)
	}
	content.SetStructParent(-1)
	if got := content.StructParent(); got != -1 {
		t.Errorf("getStructParent() is %d after setStructParent(-1), want -1", got)
	}
}

// TestStringEndsWithStructParent is toString, which now appends `", structParent="
// + this.structParent` after the contents.
func TestStringEndsWithStructParent(t *testing.T) {
	content := markedcontent.NewPDMarkedContent(cos.GetPDFName("P"), nil)
	if got := content.String(); !strings.HasSuffix(got, ", structParent=-1") {
		t.Errorf("String() is %q, want it to end with \", structParent=-1\"", got)
	}
	content.SetStructParent(5)
	if got := content.String(); !strings.HasSuffix(got, ", structParent=5") {
		t.Errorf("String() is %q, want it to end with \", structParent=5\"", got)
	}
}
