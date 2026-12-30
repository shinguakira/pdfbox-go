package color

import (
	"errors"
	"fmt"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common"
)

// ResourcesLike is what a colour space asks of the resource dictionary it was
// found in.
//
// Java's PDColorSpace.create takes a PDResources, and PDResources.getColorSpace
// calls back into create. In Go that is an import cycle, so the colour spaces
// name what they need and pdmodel.PDResources satisfies it -- the same shape
// slice 5 used to break the cycle between the security handlers and PDDocument.
type ResourcesLike interface {
	// HasColorSpace reports whether the given colour space name is in these
	// resources.
	HasColorSpace(name *cos.Name) bool

	// IsCreatingColorSpace reports whether the colour space of the given name
	// is being created right now.
	IsCreatingColorSpace(name *cos.Name) bool

	// ColorSpace returns the colour space of the given name.
	ColorSpace(name *cos.Name) (PDColorSpace, error)

	// CachedColorSpace returns the colour space cached for the given indirect
	// object, or nil where there is none or there is no cache.
	CachedColorSpace(object *cos.Object) PDColorSpace

	// CacheColorSpace records a colour space against its indirect object.
	CacheColorSpace(object *cos.Object, space PDColorSpace)
}

// ErrMissingResource is returned where a colour space names a resource that is
// not there.
//
// Port of org.apache.pdfbox.pdmodel.MissingResourceException, an IOException of
// PDFBox's own that PDColorSpace.create throws; the port returns it, because
// every caller of create already handles an error.
//
// It **is** `common.ErrMissingResource`, which `pdmodel.ErrMissingResource`
// names as well: one class in the Java has to be one sentinel here, or code
// that recognises the exception recognises half of it. It was two, and
// PDFStreamEngine.OperatorException knew only pdmodel's, so a page whose colour
// space was missing ended where PDFBox logs it and walks on. See the comment on
// the sentinel, and TestAMissingColourSpaceDoesNotEndThePage.
var ErrMissingResource = common.ErrMissingResource

// ErrColorSpaceNotPorted is returned for a colour space this port cannot build.
//
// Two reach it. The JPX colour space is not ported at all: only the JPX filter
// constructs one, and that needs a JPEG 2000 decoder Go has not got. /Pattern
// is ported, in graphics/pattern, and reaches this only when that package is
// not linked in -- see NewPatternColorSpace below.
var ErrColorSpaceNotPorted = errors.New("color: colour space is not ported yet")

// Create returns the colour space the given COS object names.
//
// Port of PDColorSpace.create(COSBase). Abbreviated device color names are not
// supported here, please replace them first.
func Create(colorSpace cos.Base) (PDColorSpace, error) {
	return CreateOfResources(colorSpace, nil)
}

// CreateOfResources returns the colour space the given COS object names,
// resolving a bare name through the given resources.
//
// Port of PDColorSpace.create(COSBase, PDResources).
func CreateOfResources(colorSpace cos.Base, resources ResourcesLike) (PDColorSpace, error) {
	switch space := colorSpace.(type) {
	case *cos.Object:
		return createFromCOSObject(space, resources)

	case *cos.Name:
		return createFromName(space, resources)

	case *cos.Array:
		return createFromArray(space, resources)

	case *cos.Dictionary:
		if !space.ContainsKey(cos.ColorSpace) {
			break
		}
		// PDFBOX-4833: dictionary with /ColorSpace entry
		base := space.GetDictionaryObject(cos.ColorSpace)
		if base == cos.Base(space) {
			// PDFBOX-5315
			return nil, fmt.Errorf("Recursion in colorspace: %v points to itself",
				space.GetItem(cos.ColorSpace))
		}
		return CreateOfResources(base, resources)
	}
	return nil, fmt.Errorf("Expected a name or array but got: %v", colorSpace)
}

func createFromName(name *cos.Name, resources ResourcesLike) (PDColorSpace, error) {
	// default color spaces
	if resources != nil {
		var defaultName *cos.Name
		switch {
		case name == cos.DeviceCMYK && resources.HasColorSpace(cos.DefaultCMYK):
			defaultName = cos.DefaultCMYK
		case name == cos.DeviceRGB && resources.HasColorSpace(cos.DefaultRGB):
			defaultName = cos.DefaultRGB
		case name == cos.DeviceGray && resources.HasColorSpace(cos.DefaultGray):
			defaultName = cos.DefaultGray
		}

		if defaultName != nil && resources.HasColorSpace(defaultName) &&
			!resources.IsCreatingColorSpace(defaultName) {
			// "Any colour space other than a Lab, Indexed, or Pattern colour space may be used"
			cs, err := resources.ColorSpace(defaultName)
			if err != nil {
				return nil, err
			}
			switch cs.(type) {
			// Java tests instanceof PDPattern, which here is PatternColorSpace.
			case *PDLab, *PDIndexed, PatternColorSpace:
				return nil, fmt.Errorf("Invalid default colorSpace: %s", cs.Name())
			}
			return cs, nil
		}
	}

	// built-in color spaces
	switch name {
	case cos.DeviceCMYK:
		return DeviceCMYK, nil
	case cos.DeviceRGB:
		return DeviceRGB, nil
	case cos.DeviceGray:
		return DeviceGray, nil
	case cos.Pattern:
		return patternColorSpaceOf(resources, nil)
	}
	if resources != nil {
		if !resources.HasColorSpace(name) {
			return nil, fmt.Errorf("%w: Missing color space: %s", ErrMissingResource, name.Name())
		}
		return resources.ColorSpace(name)
	}
	return nil, fmt.Errorf("%w: Unknown color space: %s", ErrMissingResource, name.Name())
}

func createFromArray(array *cos.Array, resources ResourcesLike) (PDColorSpace, error) {
	if array.IsEmpty() {
		return nil, errors.New("Colorspace array is empty")
	}
	base := array.GetObject(0)
	name, ok := base.(*cos.Name)
	if !ok {
		return nil, errors.New("First element in colorspace array must be a name")
	}

	// TODO cache these returned color spaces?

	switch name {
	case cos.CalGray:
		return NewPDCalGrayOfArray(array), nil
	case cos.CalRGB:
		return NewPDCalRGBOfArray(array), nil
	case cos.DeviceN:
		return NewPDDeviceNOfArray(array, resources)
	case cos.Indexed:
		return NewPDIndexedOfArray(array, resources)
	case cos.Separation:
		return NewPDSeparationOfArray(array, resources)
	case cos.ICCBased:
		return NewPDICCBased(array, resources)
	case cos.Lab:
		return NewPDLabOfArray(array), nil
	case cos.Pattern:
		if array.Size() == 1 {
			return patternColorSpaceOf(resources, nil)
		}
		// uncolored pattern colorspace
		underlyingBase := array.GetObject(1)
		if underlyingArray, isArray := underlyingBase.(*cos.Array); isArray &&
			underlyingArray.Size() >= 1 && underlyingArray.GetObject(0) == cos.Base(cos.Pattern) {
			return nil, errors.New("illegal underlying colour space for Pattern: Pattern")
		}
		// Java reads the entry with get rather than getObject, so an indirect
		// underlying colour space reaches create as a COSObject.
		//
		// It also builds it with the one-argument create, which passes no
		// resources on, so an underlying colour space given as a resource name
		// cannot be resolved. Ported as written: migration/JAVA-BUGS.md 51
		// records why that is not treated as a bug.
		underlying, err := Create(array.Get(1))
		if err != nil {
			return nil, err
		}
		return patternColorSpaceOf(resources, underlying)
	case cos.DeviceCMYK, cos.DeviceRGB, cos.DeviceGray:
		// not allowed in an array, but we sometimes encounter these regardless
		return createFromName(name, resources)
	}
	return nil, fmt.Errorf("Invalid color space kind: %s", name.Name())
}

func createFromCOSObject(colorSpace *cos.Object, resources ResourcesLike) (PDColorSpace, error) {
	if resources == nil {
		return Create(colorSpace.Object())
	}
	if cached := resources.CachedColorSpace(colorSpace); cached != nil {
		return cached, nil
	}
	cs, err := CreateOfResources(colorSpace.Object(), resources)
	if err != nil {
		return nil, err
	}
	if cs != nil {
		resources.CacheColorSpace(colorSpace, cs)
	}
	return cs, nil
}

// NewPatternColorSpace builds the /Pattern colour space. graphics/pattern sets
// it from its init.
//
// Java's PDPattern lives in this package and imports
// graphics.pattern.PDAbstractPattern and pdmodel.PDResources. Go forbids that
// direction -- pattern imports pdmodel, which imports this package -- so the
// class lives in graphics/pattern and reaches Create through here, which is
// the registry device migration/conventions/java-to-go.md describes.
//
// resources is the PDResources the pattern is looked up in, which Create is
// handed as a ResourcesLike; underlying is the colour space of an uncoloured
// tiling pattern, and nil for a coloured one.
var NewPatternColorSpace func(resources ResourcesLike, underlying PDColorSpace) PDColorSpace

// patternColorSpaceOf is the two /Pattern arms of Create, which answer the
// registered colour space where graphics/pattern is linked in and say so
// where it is not.
func patternColorSpaceOf(resources ResourcesLike, underlying PDColorSpace) (PDColorSpace, error) {
	if NewPatternColorSpace == nil {
		return nil, fmt.Errorf("%w: /Pattern", ErrColorSpaceNotPorted)
	}
	return NewPatternColorSpace(resources, underlying), nil
}
