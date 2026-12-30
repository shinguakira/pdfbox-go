package pdmodel_test

// PDFBOX-6421. A colour space that names another one -- the base of an
// Indexed, the alternate of a Separation or a DeviceN, the colour space of a
// Pattern or of a default -- could be made to name itself, or a space PDF does
// not allow there, and PDFBox ran out of stack. The Java refuses the forbidden
// ones with an IOException, early where the array says so and late where it
// took a resource name to find out.
//
// The Java suite has no test for these checks; PDColorSpaceTest, ported in
// pdcolorspace_external_test.go, covers the name recursions and the defaults
// that refer back. The expected texts below are the messages in the Java
// source (PDColorSpace.create, PDIndexed, PDSeparation, PDDeviceN,
// PDDeviceNProcess, PDDeviceNAttributes), and each was printed by running
// PDFBox on the same input.
//
// The late checks need PDResources, and the ones that meet /Pattern need
// graphics/pattern linked in, which is why the file is here and not in
// graphics/color.

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/graphics/color"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/graphics/pattern"
)

// assertCreateError asserts that Create fails with exactly the given message.
func assertCreateError(t *testing.T, what string, colorSpace cos.Base, r color.ResourcesLike,
	want string) {
	t.Helper()
	got, err := color.CreateOfResources(colorSpace, r)
	if err == nil {
		t.Errorf("%s: Create succeeded with %v, want the error %q", what, got, want)
		return
	}
	if err.Error() != want {
		t.Errorf("%s: Create error = %q, want %q", what, err.Error(), want)
	}
}

// assertCreateSucceeds asserts that Create answers a colour space.
func assertCreateSucceeds(t *testing.T, what string, colorSpace cos.Base,
	r color.ResourcesLike) color.PDColorSpace {
	t.Helper()
	got, err := color.CreateOfResources(colorSpace, r)
	if err != nil {
		t.Errorf("%s: Create: %v", what, err)
		return nil
	}
	return got
}

// whitePoint is the dictionary of a CalRGB or Lab colour space.
func whitePoint() *cos.Dictionary {
	d := cos.NewDictionary()
	d.SetItem(cos.WhitePoint, array(cos.NewFloat(0.9505), cos.IntegerOne, cos.NewFloat(1.089)))
	return d
}

// rgbTintTransform is a type 2 function from one input to three outputs.
func rgbTintTransform() *cos.Dictionary {
	d := cos.NewDictionary()
	d.SetInt(cos.FunctionType, 2)
	d.SetItem(cos.Domain, array(cos.IntegerZero, cos.IntegerOne))
	d.SetItem(cos.C0, array(cos.IntegerZero, cos.IntegerZero, cos.IntegerZero))
	d.SetItem(cos.C1, array(cos.IntegerOne, cos.IntegerOne, cos.IntegerOne))
	d.SetInt(cos.N, 1)
	return d
}

// indexedOver is [/Indexed base 0 (abc)].
func indexedOver(base cos.Base) *cos.Array {
	return array(cos.Indexed, base, cos.IntegerZero, cos.NewStringObj("abc"))
}

// separationOver is [/Separation /Spot alternate tint].
func separationOver(alternate cos.Base) *cos.Array {
	return array(cos.Separation, cos.GetPDFName("Spot"), alternate, rgbTintTransform())
}

// deviceNOver is [/DeviceN [/A] alternate tint].
func deviceNOver(alternate cos.Base) *cos.Array {
	return array(cos.DeviceN, array(cos.GetPDFName("A")), alternate, rgbTintTransform())
}

// forbiddenAlternates is every colour space PDF does not allow as the alternate
// of a Separation or a DeviceN, with the name PDFBox reports it by.
var forbiddenAlternates = []struct {
	name *cos.Name
	text string
}{
	{cos.Indexed, "Indexed"},
	{cos.Pattern, "Pattern"},
	{cos.Separation, "Separation"},
	{cos.DeviceN, "DeviceN"},
}

// specialResources is a resource of each of those four kinds, which is how a
// name leads to one, with the name PDFBox reports it by.
func specialResources() []struct {
	what  string
	space cos.Base
	text  string
} {
	return []struct {
		what  string
		space cos.Base
		text  string
	}{
		{"an Indexed", indexedOver(cos.DeviceRGB), "Indexed"},
		{"/Pattern", cos.Pattern, "Pattern"},
		{"a Separation", separationOver(cos.DeviceRGB), "Separation"},
		{"a DeviceN", deviceNOver(cos.DeviceRGB), "DeviceN"},
	}
}

// The default colour space must not be a Lab, an Indexed or a Pattern space.
func TestInvalidDefaultColorSpaceIsRejected(t *testing.T) {
	cases := []struct {
		what       string
		input      *cos.Name
		defaultKey *cos.Name
		space      cos.Base
		want       string
	}{
		{"a Lab default", cos.DeviceRGB, cos.DefaultRGB,
			array(cos.Lab, whitePoint()), "Invalid default colorSpace: Lab"},
		{"an Indexed default", cos.DeviceGray, cos.DefaultGray,
			array(cos.Indexed, cos.DeviceGray, cos.IntegerZero, cos.NewStringObj("a")),
			"Invalid default colorSpace: Indexed"},
		{"a Pattern default", cos.DeviceRGB, cos.DefaultRGB,
			cos.Pattern, "Invalid default colorSpace: Pattern"},
	}
	for _, c := range cases {
		assertCreateError(t, c.what, c.input, resources(c.defaultKey, c.space), c.want)
	}
}

// A Pattern colour space cannot be the underlying space of a Pattern.
func TestPatternInPatternIsRejected(t *testing.T) {
	assertCreateError(t, "[/Pattern [/Pattern]]", array(cos.Pattern, array(cos.Pattern)), nil,
		"illegal underlying colour space for Pattern: Pattern")
}

func TestIndexedArrayTooShortIsRejected(t *testing.T) {
	assertCreateError(t, "three elements",
		array(cos.Indexed, cos.DeviceRGB, cos.IntegerZero), nil,
		"The array of an indexed colorspace must have 4 elements")
}

// The early check: the array of the base says what it is, without a lookup.
func TestIndexedBaseThatIsIndexedOrPatternIsRejected(t *testing.T) {
	assertCreateError(t, "an Indexed base", indexedOver(indexedOver(cos.DeviceRGB)), nil,
		"illegal indexed base colour space: Indexed")
	assertCreateError(t, "a Pattern base", indexedOver(array(cos.Pattern)), nil,
		"illegal indexed base colour space: Pattern")
}

// An Indexed array whose base is the array itself.
func TestIndexedBaseThatIsTheArrayItselfIsRejected(t *testing.T) {
	self := array(cos.Indexed)
	self.Add(self)
	self.Add(cos.IntegerZero)
	self.Add(cos.NewStringObj("abc"))
	assertCreateError(t, "an Indexed array that is its own base", self, nil,
		"illegal indexed base colour space: Indexed")
}

// The late check: the base is a resource name, and the resource is what is
// forbidden.
func TestIndexedBaseNamingAnIndexedOrPatternResourceIsRejected(t *testing.T) {
	assertCreateError(t, "a name of an Indexed", indexedOver(cs0),
		resources(cs0, indexedOver(cos.DeviceRGB)),
		"illegal indexed base colour space: Indexed")
	assertCreateError(t, "a name of /Pattern", indexedOver(cs0),
		resources(cs0, cos.Pattern),
		"illegal indexed base colour space: Pattern")
}

// A Separation or a DeviceN is a base PDF allows.
func TestIndexedBaseNamingASeparationOrDeviceNResourceIsAccepted(t *testing.T) {
	for _, space := range []cos.Base{separationOver(cos.DeviceRGB), deviceNOver(cos.DeviceRGB)} {
		got := assertCreateSucceeds(t, "an Indexed over a name of a special space",
			indexedOver(cs0), resources(cs0, space))
		if got != nil && got.Name() != "Indexed" {
			t.Errorf("Create answered %q, want Indexed", got.Name())
		}
	}
}

// The early check looks at the first element of a base array, and refuses only
// /Indexed and /Pattern.
func TestIndexedBaseThatIsAnArrayOfADeviceIsAccepted(t *testing.T) {
	got := assertCreateSucceeds(t, "[/Indexed [/DeviceRGB] 0 (abc)]",
		indexedOver(array(cos.DeviceRGB)), nil)
	if got != nil && got.Name() != "Indexed" {
		t.Errorf("Create answered %q, want Indexed", got.Name())
	}
}

// The factory refuses the same two bases, before it looks at the lookup data.
func TestIndexedFactoryRejectsAnIndexedOrPatternBase(t *testing.T) {
	gray, err := color.NewPDIndexed(color.DeviceGray, 0, []byte{0})
	if err != nil {
		t.Fatalf("NewPDIndexed over DeviceGray: %v", err)
	}
	cases := []struct {
		what string
		base color.PDColorSpace
		want string
	}{
		{"an Indexed base", gray, "illegal indexed base colour space: Indexed"},
		{"a Pattern base", pattern.NewPDPattern(nil), "illegal indexed base colour space: Pattern"},
	}
	for _, c := range cases {
		got, err := color.NewPDIndexed(c.base, 0, []byte{0})
		if err == nil {
			t.Errorf("%s: NewPDIndexed succeeded with %v, want the error %q", c.what, got, c.want)
		} else if err.Error() != c.want {
			t.Errorf("%s: NewPDIndexed error = %q, want %q", c.what, err.Error(), c.want)
		}
	}
}

func TestSeparationArrayTooShortIsRejected(t *testing.T) {
	assertCreateError(t, "three elements",
		array(cos.Separation, cos.GetPDFName("Spot"), cos.DeviceRGB), nil,
		"The array of a separation colorspace must have 4 elements")
}

// The early check: the array of the alternate says it is a special space.
func TestSeparationAlternateThatIsSpecialIsRejected(t *testing.T) {
	assertCreateSucceeds(t, "a DeviceRGB alternate", separationOver(cos.DeviceRGB), nil)
	for _, c := range forbiddenAlternates {
		assertCreateError(t, "an alternate beginning /"+c.text, separationOver(array(c.name)), nil,
			"Illegal separation alternate colorspace: "+c.text)
	}
}

// The late check: the alternate is a resource name, and the resource is a
// special space.
func TestSeparationAlternateNamingASpecialResourceIsRejected(t *testing.T) {
	for _, c := range specialResources() {
		assertCreateError(t, "a name of "+c.what, separationOver(cs0), resources(cs0, c.space),
			"Illegal separation alternate colorspace: "+c.text)
	}
}

func TestDeviceNArraySizeIsRejected(t *testing.T) {
	const want = "The array of a DeviceN colorspace must have 4 or 5 elements"
	assertCreateError(t, "three elements",
		array(cos.DeviceN, array(cos.GetPDFName("A")), cos.DeviceRGB), nil, want)
	assertCreateError(t, "six elements",
		array(cos.DeviceN, array(cos.GetPDFName("A")), cos.DeviceRGB, rgbTintTransform(),
			cos.NewDictionary(), cos.IntegerZero), nil, want)
}

// The early check: the array of the alternate says it is a special space.
func TestDeviceNAlternateThatIsSpecialIsRejected(t *testing.T) {
	for _, c := range forbiddenAlternates {
		assertCreateError(t, "an alternate beginning /"+c.text, deviceNOver(array(c.name)), nil,
			"Illegal DeviceN alternate colorspace: "+c.text)
	}
}

// The late check: the alternate is a resource name, and the resource is a
// special space.
func TestDeviceNAlternateNamingASpecialResourceIsRejected(t *testing.T) {
	for _, c := range specialResources() {
		assertCreateError(t, "a name of "+c.what, deviceNOver(cs0), resources(cs0, c.space),
			"Illegal DeviceN alternate colorspace: "+c.text)
	}
}

// The fifth element is the attributes. PDFBox used them without looking at
// what they were, and a name there ended in a ClassCastException; now they are
// left out.
func TestDeviceNAttributesThatAreNotADictionaryAreLeftOut(t *testing.T) {
	space := array(cos.DeviceN,
		array(cos.GetPDFName("A"), cos.GetPDFName("B"), cos.GetPDFName("C")),
		cos.DeviceRGB, rgbTintTransform(), cos.GetPDFName("NotADictionary"))
	got := assertCreateSucceeds(t, "a DeviceN whose attributes are a name", space, nil)
	deviceN, ok := got.(*color.PDDeviceN)
	if !ok {
		t.Fatalf("Create answered %T, want a DeviceN", got)
	}
	if deviceN.Attributes() != nil {
		t.Errorf("Attributes() = %v, want none", deviceN.Attributes())
	}
}

// A stream is a dictionary to PDFBox (COSStream extends COSDictionary), so the
// fifth element may be one.
func TestDeviceNAttributesThatAreAStreamAreUsed(t *testing.T) {
	attributes := cos.NewStream(nil)
	attributes.SetItem(cos.Subtype, cos.GetPDFName("NChannel"))
	space := array(cos.DeviceN,
		array(cos.GetPDFName("A"), cos.GetPDFName("B"), cos.GetPDFName("C")),
		cos.DeviceRGB, rgbTintTransform(), attributes)
	got := assertCreateSucceeds(t, "a DeviceN whose attributes are a stream", space, nil)
	deviceN, ok := got.(*color.PDDeviceN)
	if !ok {
		t.Fatalf("Create answered %T, want a DeviceN", got)
	}
	if deviceN.Attributes() == nil {
		t.Fatal("Attributes() = none, want the stream")
	}
	if !deviceN.IsNChannel() {
		t.Error("IsNChannel() = false, want true")
	}
}

// The process colour space may be any device or CIE-based colour space.
func TestDeviceNProcessColorSpaceMustBeDeviceOrCIEBased(t *testing.T) {
	cases := []struct {
		what  string
		space cos.Base
		want  string // the error, or "" for a colour space that is accepted
	}{
		{"/DeviceRGB", cos.DeviceRGB, ""},
		{"[/CalRGB]", array(cos.CalRGB, whitePoint()), ""},
		{"[/Indexed]", indexedOver(cos.DeviceRGB), "Illegal DeviceN process colorspace: Indexed"},
		{"[/Separation]", separationOver(cos.DeviceRGB),
			"Illegal DeviceN process colorspace: Separation"},
	}
	for _, c := range cases {
		dictionary := cos.NewDictionary()
		dictionary.SetItem(cos.ColorSpace, c.space)
		got, err := color.NewPDDeviceNProcessOfDictionary(dictionary).ColorSpace()
		switch {
		case c.want == "" && err != nil:
			t.Errorf("%s: ColorSpace: %v", c.what, err)
		case c.want == "" && got == nil:
			t.Errorf("%s: ColorSpace answered nothing", c.what)
		case c.want != "" && err == nil:
			t.Errorf("%s: ColorSpace succeeded with %v, want the error %q", c.what, got, c.want)
		case c.want != "" && err.Error() != c.want:
			t.Errorf("%s: ColorSpace error = %q, want %q", c.what, err.Error(), c.want)
		}
	}
}

// A colorant has to be a Separation.
func TestDeviceNColorantThatIsNotASeparationIsRejected(t *testing.T) {
	colorants := cos.NewDictionary()
	colorants.SetItem(cos.GetPDFName("X"), cos.DeviceRGB)
	attributes := cos.NewDictionary()
	attributes.SetItem(cos.Colorants, colorants)
	got, err := color.NewPDDeviceNAttributesOfDictionary(attributes).Colorants(nil)
	if err == nil {
		t.Fatalf("Colorants succeeded with %v, want an error", got)
	}
	if want := "Illegal DeviceN colorant: DeviceRGB"; err.Error() != want {
		t.Errorf("Colorants error = %q, want %q", err.Error(), want)
	}

	colorants = cos.NewDictionary()
	colorants.SetItem(cos.GetPDFName("X"), separationOver(cos.DeviceRGB))
	attributes = cos.NewDictionary()
	attributes.SetItem(cos.Colorants, colorants)
	got, err = color.NewPDDeviceNAttributesOfDictionary(attributes).Colorants(nil)
	if err != nil {
		t.Fatalf("Colorants of a Separation: %v", err)
	}
	if _, ok := got["X"]; !ok || len(got) != 1 {
		t.Errorf("Colorants = %v, want the one colorant X", got)
	}
}
