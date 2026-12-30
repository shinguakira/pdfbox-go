package pdmodel

import (
	"fmt"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/graphics/color"
)

// The colour space half of PDResources.
//
// Port of PDResources.getColorSpace, kept in a file of its own the way the
// encryption half of PDDocument is, and satisfying color.ResourcesLike so that
// a colour space can look a name up without the two packages importing each
// other.

var _ color.ResourcesLike = (*PDResources)(nil)

// colorSpaceCache is the colour space half of Java's ResourceCache.
//
// The port's ResourceCache interface lives in the font package, which the
// colour spaces must not pull in, so the two halves are separate interfaces and
// DefaultResourceCache satisfies both.
type colorSpaceCache interface {
	GetColorSpace(indirect *cos.Object) color.PDColorSpace
	PutColorSpace(indirect *cos.Object, space color.PDColorSpace)
}

// ColorSpace returns the colour space resource with the given name.
//
// Port of getColorSpace(COSName). A name that leads back to itself while its
// colour space is being created, through other names or through the array of a
// colour space, is an error.
func (r *PDResources) ColorSpace(name *cos.Name) (color.PDColorSpace, error) {
	indirect := r.getIndirect(cos.ColorSpace, name)
	if cached := r.CachedColorSpace(indirect); cached != nil {
		return cached, nil
	}

	if r.IsCreatingColorSpace(name) {
		return nil, fmt.Errorf("Recursion in color space: %s", name.Name())
	}
	if r.pendingColorSpaces == nil {
		r.pendingColorSpaces = map[*cos.Name]struct{}{}
	}
	r.pendingColorSpaces[name] = struct{}{}

	colorSpace, err := r.createColorSpace(name)
	if err != nil {
		return nil, err
	}

	// we can't cache PDPattern, because it holds page resources, see PDFBOX-2370
	//
	// It holds the resources it was built from and looks a pattern name up in
	// them, so another page handed it from the cache looks the name up in this
	// page's resources and does not find it. The line used to say /Pattern was
	// not ported and could not reach here; slice 9 ported it. See
	// patterncache_test.go.
	// Java tests `colorSpace instanceof PDPattern`; graphics/pattern is above
	// this package and cannot be imported here, and the only colour space whose
	// name is /Pattern is that one.
	if colorSpace.Name() != cos.Pattern.Name() {
		r.CacheColorSpace(indirect, colorSpace)
	}
	return colorSpace, nil
}

// createColorSpace is the try block of getColorSpace: the name stays pending
// for as long as it runs, however it ends.
func (r *PDResources) createColorSpace(name *cos.Name) (color.PDColorSpace, error) {
	defer delete(r.pendingColorSpaces, name)

	// get the instance
	if object := r.get(cos.ColorSpace, name); object != nil {
		return color.CreateOfResources(object, r)
	}
	return color.CreateOfResources(name, r)
}

// IsCreatingColorSpace reports whether the colour space of the given name is
// being created right now. This method is for PDFBox internal use only.
//
// Port of isCreatingColorSpace.
func (r *PDResources) IsCreatingColorSpace(name *cos.Name) bool {
	_, pending := r.pendingColorSpaces[name]
	return pending
}

// CachedColorSpace returns the colour space cached for the given indirect
// object, or nil where there is none or there is no cache.
func (r *PDResources) CachedColorSpace(indirect *cos.Object) color.PDColorSpace {
	if indirect == nil || r.cache == nil {
		return nil
	}
	if cache, ok := r.cache.(colorSpaceCache); ok {
		return cache.GetColorSpace(indirect)
	}
	return nil
}

// CacheColorSpace records a colour space against its indirect object.
func (r *PDResources) CacheColorSpace(indirect *cos.Object, space color.PDColorSpace) {
	if indirect == nil || r.cache == nil || space == nil {
		return
	}
	if cache, ok := r.cache.(colorSpaceCache); ok {
		cache.PutColorSpace(indirect, space)
	}
}
