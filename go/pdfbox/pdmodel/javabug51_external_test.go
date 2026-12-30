package pdmodel_test

// JAVA-BUGS 51. PDColorSpace.create builds the underlying colour space of
// [/Pattern <colourspace>] with the one-argument create, which passes no
// resources on. A name in the page's /ColorSpace dictionary is therefore not
// found there, though the same name is found on its own. The entry is closed as
// not a bug and the Go does the same: createFromArray in graphics/color calls
// the one-argument Create, and these tests are what stops it being handed the
// resources.
//
// The Java suite has no test for this. PDFBox printed the following for these
// inputs, with /CS1 mapped to /DeviceRGB in the resources:
//
//   - [/Pattern /CS1]: MissingResourceException "Unknown color space: CS1",
//     with the resources and without them;
//   - [/Pattern /DeviceRGB]: a Pattern over DeviceRGB;
//   - /CS1 on its own: DeviceRGB.
//
// graphics/pattern has to be linked in, which is what makes /Pattern a colour
// space at all; see pdfbox6421_external_test.go.

import (
	"errors"
	"strings"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/graphics/color"
	_ "github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/graphics/pattern"
)

// assertMissingResource asserts that Create fails with a missing resource whose
// message ends with the one PDFBox's MissingResourceException carries.
func assertMissingResource(t *testing.T, what string, colorSpace cos.Base, r color.ResourcesLike,
	want string) {
	t.Helper()
	got, err := color.CreateOfResources(colorSpace, r)
	if err == nil {
		t.Errorf("%s: Create succeeded with %v, want a missing resource", what, got)
		return
	}
	if !errors.Is(err, color.ErrMissingResource) {
		t.Errorf("%s: Create error = %q, want a missing resource", what, err.Error())
	}
	if !strings.HasSuffix(err.Error(), want) {
		t.Errorf("%s: Create error = %q, want it to end in %q", what, err.Error(), want)
	}
}

// The resources hold /CS1, and the Pattern over it does not find it there.
func TestPatternUnderlyingNameIsNotLookedUpInTheResources(t *testing.T) {
	r := resources(cs1, cos.DeviceRGB)

	got := assertCreateSucceeds(t, "/CS1 on its own", cs1, r)
	if got != nil && got.Name() != "DeviceRGB" {
		t.Errorf("/CS1 on its own: Create answered %q, want DeviceRGB", got.Name())
	}

	assertMissingResource(t, "[/Pattern /CS1]", array(cos.Pattern, cs1), r,
		"Unknown color space: CS1")
	assertMissingResource(t, "[/Pattern /CS1] with no resources", array(cos.Pattern, cs1), nil,
		"Unknown color space: CS1")
}

// A device name needs no resources, so the Pattern over one is made.
func TestPatternUnderlyingDeviceSpaceNeedsNoResources(t *testing.T) {
	got := assertCreateSucceeds(t, "[/Pattern /DeviceRGB]", array(cos.Pattern, cos.DeviceRGB),
		resources(cs1, cos.DeviceRGB))
	if got == nil {
		return
	}
	space, ok := got.(color.PatternColorSpace)
	if !ok {
		t.Fatalf("[/Pattern /DeviceRGB]: Create answered %T, want a Pattern colour space", got)
	}
	underlying := space.UnderlyingColorSpace()
	if underlying == nil {
		t.Fatal("[/Pattern /DeviceRGB]: the underlying colour space is nil, want DeviceRGB")
	}
	if underlying.Name() != "DeviceRGB" {
		t.Errorf("[/Pattern /DeviceRGB]: the underlying colour space is %q, want DeviceRGB",
			underlying.Name())
	}
}
