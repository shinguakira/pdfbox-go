package logicalstructure_test

// The elements of the /P of a user attribute object.
//
// PDUserAttributeObject.getOwnerUserProperties wraps every element of /P in
// `new PDUserProperty((COSDictionary) p.getObject(i), this)`. The cast passes a
// dictionary, a stream (COSStream extends COSDictionary) and the null object,
// which getObject answers as null, and it throws ClassCastException for an
// element of any other type. The port panics for those, as it does for the other
// casts Java makes without a check.
//
// Java has no test of it, so each expected value is what PDFBox answers, taken by
// running getOwnerUserProperties over the same /P.

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/documentinterchange/logicalstructure"
)

// userAttributeObjectWithP builds an object whose /P holds the given elements.
func userAttributeObjectWithP(elements ...cos.Base) *logicalstructure.PDUserAttributeObject {
	object := logicalstructure.NewPDUserAttributeObject()
	p := cos.NewArray()
	for _, element := range elements {
		p.Add(element)
	}
	object.Dictionary().SetItem(cos.P, p)
	return object
}

// TestOwnerUserPropertiesKeepsTheElementsTheCastPasses: a dictionary, a stream
// and the null object each give one property, and the null object gives a
// property over no dictionary at all.
func TestOwnerUserPropertiesKeepsTheElementsTheCastPasses(t *testing.T) {
	for _, c := range []struct {
		name    string
		element cos.Base
	}{
		{"a dictionary", cos.NewDictionary()},
		{"a stream", cos.NewStream(nil)},
		{"the null object", cos.NullObject},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := userAttributeObjectWithP(c.element).OwnerUserProperties()
			if len(got) != 1 {
				t.Fatalf("/P holds one element and the list has %d", len(got))
			}
			if got[0] == nil {
				t.Error("the property is nil")
			}
		})
	}
}

// TestOwnerUserPropertyIsOverTheElement: the property reads the element's own
// dictionary.
func TestOwnerUserPropertyIsOverTheElement(t *testing.T) {
	dictionary := cos.NewDictionary()
	dictionary.SetName(cos.N, "colour")

	got := userAttributeObjectWithP(dictionary).OwnerUserProperties()
	if len(got) != 1 {
		t.Fatalf("/P holds one element and the list has %d", len(got))
	}
	if name := got[0].Name(); name != "colour" {
		t.Errorf("the property is named %q, want %q", name, "colour")
	}
}

// TestOwnerUserPropertiesPanicsOnAnElementThatIsNotADictionary is the cast that
// fails. /P [1], /P [/A] and /P [<< >> (x)] each throw ClassCastException in
// Java, the last one at its second element, after the first has been wrapped.
func TestOwnerUserPropertiesPanicsOnAnElementThatIsNotADictionary(t *testing.T) {
	for _, c := range []struct {
		name     string
		elements []cos.Base
	}{
		{"an integer", []cos.Base{cos.GetInteger(1)}},
		{"a name", []cos.Base{cos.A}},
		{"a string after a dictionary", []cos.Base{cos.NewDictionary(), cos.NewStringObj("x")}},
	} {
		t.Run(c.name, func(t *testing.T) {
			object := userAttributeObjectWithP(c.elements...)
			defer func() {
				if recover() == nil {
					t.Error("OwnerUserProperties returned, and Java throws ClassCastException")
				}
			}()
			object.OwnerUserProperties()
		})
	}
}
