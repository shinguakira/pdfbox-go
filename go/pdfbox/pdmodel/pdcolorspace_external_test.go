package pdmodel_test

// Ported from
// pdfbox/src/test/java/org/apache/pdfbox/pdmodel/graphics/color/PDColorSpaceTest.java.
//
// The file is here rather than in graphics/color because the tests build
// PDResources, which sits above that package, and because its companion,
// pdfbox6421_external_test.go, has to link graphics/pattern, which the tests of
// graphics/color must not: TestCreateNames there expects /Pattern to answer
// ErrColorSpaceNotPorted while that package is not linked in.
//
// Java's assertCreateFails is assertThrows(IOException.class, ...), and every
// IOException of PDColorSpace.create is an error returned here, so it asserts
// an error. A StackOverflowError, which is what these inputs ended in before
// PDFBOX-6421, is not an IOException and failed the Java test the same way a
// Go stack overflow fails this one.

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/graphics/color"
)

var (
	cs0 = cos.GetPDFName("CS0")
	cs1 = cos.GetPDFName("CS1")
)

func TestDeviceNTooShort(t *testing.T) {
	assertCreateFails(t, array(cos.DeviceN), nil)
}

func TestSelfReferencingName(t *testing.T) {
	assertCreateFails(t, cs0, resources(cs0, cs0))
}

func TestNamesReferencingEachOther(t *testing.T) {
	r := resources(cs0, cs1, cs1, cs0)
	assertCreateFails(t, cs0, r)
	// a second attempt must fail the same way
	assertCreateFails(t, cs0, r)
}

func TestRecursionThroughArray(t *testing.T) {
	indexed := array(cos.Indexed, cs0, cos.IntegerZero, cos.NewStringObj("abc"))
	assertCreateFails(t, cs0, resources(cs0, indexed))
}

func TestDefaultColorSpaceReferringBackToDevice(t *testing.T) {
	r := resources(cos.DefaultRGB, cs0, cs0, cos.DeviceRGB)
	assertSame(t, color.DeviceRGB, mustCreate(t, cos.DeviceRGB, r))
}

func TestDefaultColorSpaceUsedByName(t *testing.T) {
	r := resources(cos.DefaultRGB, cos.DeviceRGB)
	assertSame(t, color.DeviceRGB, mustCreate(t, cos.DefaultRGB, r))
}

func TestDefaultColorSpaceWithDeviceBase(t *testing.T) {
	// a DeviceN default whose alternate color space is DeviceRGB, used for DeviceRGB itself
	function := cos.NewDictionary()
	function.SetInt(cos.FunctionType, 2)
	function.SetItem(cos.Domain, array(cos.IntegerZero, cos.IntegerOne))
	function.SetItem(cos.C0, array(cos.IntegerZero, cos.IntegerZero, cos.IntegerZero))
	function.SetItem(cos.C1, array(cos.IntegerOne, cos.IntegerOne, cos.IntegerOne))
	function.SetInt(cos.N, 1)
	names := array(cos.GetPDFName("A"), cos.GetPDFName("B"), cos.GetPDFName("C"))
	deviceN := array(cos.DeviceN, names, cos.DeviceRGB, function)
	r := resources(cos.DefaultRGB, deviceN)
	if got, want := mustCreate(t, cos.DeviceRGB, r).Name(), cos.DeviceN.Name(); got != want {
		t.Errorf("Create(/DeviceRGB).Name() = %q, want %q", got, want)
	}
}

// assertCreateFails is assertThrows(IOException.class, () ->
// PDColorSpace.create(colorSpace, resources)).
func assertCreateFails(t *testing.T, colorSpace cos.Base, r color.ResourcesLike) {
	t.Helper()
	got, err := color.CreateOfResources(colorSpace, r)
	if err == nil {
		t.Errorf("Create succeeded with %v, want an error", got)
	}
}

func array(elements ...cos.Base) *cos.Array {
	array := cos.NewArray()
	for _, element := range elements {
		array.Add(element)
	}
	return array
}

// resources takes pairs of resource name and value.
func resources(entries ...cos.Base) *pdmodel.PDResources {
	colorSpaces := cos.NewDictionary()
	for i := 0; i < len(entries); i += 2 {
		colorSpaces.SetItem(entries[i].(*cos.Name), entries[i+1])
	}
	dictionary := cos.NewDictionary()
	dictionary.SetItem(cos.ColorSpace, colorSpaces)
	return pdmodel.NewPDResourcesOf(dictionary)
}

// TestPDFBox3070 is the stack overflow where a /Default colour space refers to a
// /Device colour space: the resources map /DefaultCMYK to /DeviceCMYK, and
// /DefaultCMYK is read through getColorSpace.
func TestPDFBox3070(t *testing.T) {
	resourcesDict := cos.NewDictionary()
	colorSpacesDict := cos.NewDictionary()
	colorSpacesDict.SetItem(cos.DefaultCMYK, cos.DeviceCMYK)
	resourcesDict.SetItem(cos.ColorSpace, colorSpacesDict)
	r := pdmodel.NewPDResourcesOf(resourcesDict)
	colorSpace, err := r.ColorSpace(cos.DefaultCMYK)
	if err != nil {
		t.Fatalf("ColorSpace(/DefaultCMYK): %v", err)
	}
	assertSame(t, color.DeviceCMYK, colorSpace)
}

// mustCreate is PDColorSpace.create in a test that declares throws IOException.
func mustCreate(t *testing.T, colorSpace cos.Base, r color.ResourcesLike) color.PDColorSpace {
	t.Helper()
	got, err := color.CreateOfResources(colorSpace, r)
	if err != nil {
		t.Fatalf("Create(%v): %v", colorSpace, err)
	}
	return got
}

// assertSame is Java's assertSame: the same instance, not an equal one.
func assertSame(t *testing.T, want, got color.PDColorSpace) {
	t.Helper()
	if got != want {
		t.Errorf("got %v (%T), want the instance %v (%T)", got, got, want, want)
	}
}
