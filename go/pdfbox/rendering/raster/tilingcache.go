package raster

// One render of a tile per pattern, rather than one per fill.
//
// Port of rendering/TilingPaintFactory.java, which is a cache in front of the
// TilingPaint constructor. Java holds it in a `WeakHashMap` on the PageDrawer,
// so the entries live as long as the page is being drawn and the collector
// takes them afterwards.
//
// **Go has no weak reference, so the lifetime is written down instead.** The
// cache is a plain map on the surface, and `ClearTileCache` empties it; nothing
// in a render calls that, because a page's patterns are wanted for the whole
// page, and a caller who renders many documents through one surface can. What
// it is worth is what Java's is worth: a pattern filled a hundred times has its
// tile drawn once.
//
// The key is all five of TilingPaintParameter's fields -- the pattern matrix,
// the device transform, the pattern's stream, the colour space and the colour
// -- and two things Java has no field for, because its TexturePaint is handed
// them afresh on every createContext where the port bakes them into the source:
// the transform the paint is drawn under, and whether the tile is sampled with
// the four texels around the point or the one it landed in.
//
// The colour is held as its components rather than as the object, which is what
// Java's hashCode and equals read since PDFBOX-6393. It hashed the object's
// identity before, and every `scn` builds a new one, so its cache never
// answered for an uncoloured pattern.

import (
	"encoding/binary"
	"math"
	"strconv"
	"strings"

	"github.com/shinguakira/pdfbox-go/go/awt/geom"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/graphics/color"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/rendering"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/util"
)

// tilingKey is TilingPaintParameter: what makes two tiling paints the same.
//
// It is a comparable struct so that it can be a map key, which is what Java
// gets from equals and hashCode.
type tilingKey struct {
	// patternMatrix is `drawer.getInitialMatrix()` concatenated with the
	// pattern's own, which PageDrawer works out before the paint is built.
	patternMatrix [6]float32
	// transform is the transform the paint is drawn under, which the anchor
	// rectangle is mapped back through. Java has no such field, because its
	// TexturePaint is handed one afresh on every createContext; the port bakes
	// it into the source, so two fills under two transforms are two entries.
	transform [6]float64
	// deviceScale is Java's `xform`, the DPI transform, which decides how many
	// pixels the tile is rasterized into.
	deviceScale [6]float64

	// filter is whether the tile is sampled with the four texels around the
	// point or with the one it landed in, which KEY_INTERPOLATION decides. Java
	// has no such field, because its TexturePaint is handed the hints afresh on
	// every createContext; the port bakes the answer into the source.
	filter bool

	// pattern is the pattern's stream, which is what `patternDict` is.
	pattern *cos.Stream
	// colorSpace is the underlying space of an uncoloured pattern, and nil for
	// a coloured one.
	colorSpace color.PDColorSpace

	// colorColorSpace is the colour's own space, which is the pattern colour
	// space the `cs` operator built, and nil for a coloured pattern. Java's
	// equals compares it by identity before it looks at a component, and every
	// `cs` builds a PDPattern of its own, so two fills made under two `cs`
	// operators are two entries even where the components are the same.
	colorColorSpace color.PDColorSpace

	// components is the colour an uncoloured pattern is painted in, packed so
	// that the key stays comparable, and empty for a coloured one. Java's
	// hashCode and equals compare the same components since PDFBOX-6393.
	components string
}

// tilingKeyOf answers the key a paint caches under, and false where there is
// none, which is a pattern with no stream to key on.
//
// An uncoloured pattern is keyed on its colour's components and their space.
// Java's TilingPaintParameter does the same since PDFBOX-6393: its hashCode
// reads the components and the pattern name, and its equals compares the colour
// spaces, the colour's own one by identity, and the components. It hashed
// `this.color.hashCode()` before, PDColor overrides neither hashCode nor
// equals, and SetColor builds a new PDColor for every `scn`, so no two fills of
// one uncoloured pattern landed in the same bucket and Java's cache never
// answered. The components are what drawTilingPattern paints the tile with, so
// they are what decides whether two fills produce the same tile.
func tilingKeyOf(paint rendering.TilingPaint, transform *geom.AffineTransform,
	transformFilter bool) (tilingKey, bool) {
	stream := paint.Pattern.ContentStream()
	if stream == nil {
		return tilingKey{}, false
	}
	key := tilingKey{
		patternMatrix: matrixValues(paint.PatternMatrix),
		colorSpace:    paint.ColorSpace,
	}
	if paint.Color != nil {
		key.colorColorSpace = paint.Color.ColorSpace()
		key.components = componentsKey(paint.Color.Components())
	}
	if raw, isStream := stream.COSObject().(*cos.Stream); isStream {
		key.pattern = raw
	} else {
		return tilingKey{}, false
	}
	key.filter = transformFilter
	transform.GetMatrix(key.transform[:])
	if paint.Transform != nil {
		paint.Transform.GetMatrix(key.deviceScale[:])
	}
	return key, true
}

// matrixValues spreads a matrix into the six numbers that decide it.
func matrixValues(m *util.Matrix) [6]float32 {
	if m == nil {
		return [6]float32{}
	}
	return [6]float32{
		m.ScaleX(), m.ShearY(), m.ShearX(), m.ScaleY(), m.TranslateX(), m.TranslateY(),
	}
}

// tilingStatistic is the `hits` and `misses` of TilingPaintFactory, which
// PDFBOX-6393 (Apache 0099bdc10) added so that the page drawer can log how well
// the cache did.
type tilingStatistic struct {
	hits   int
	misses int
}

// counts returns the statistic, which an Image written out as a literal, and
// not made by NewImage, has not got yet.
func (i *Image) counts() *tilingStatistic {
	if i.tilingCounts == nil {
		i.tilingCounts = &tilingStatistic{}
	}
	return i.tilingCounts
}

// TilingStatistic is TilingPaintFactory.getStatistic: how often the cache found
// the tile that was asked for and how often it had to render one, as "hits: 1,
// misses: 3", or the empty string where no pattern was painted.
//
// PageDrawer logs it when it has drawn a page, at debug level; see
// rendering.TilingStatisticProvider.
func (i *Image) TilingStatistic() string {
	counts := i.tilingCounts
	if counts == nil || (counts.hits == 0 && counts.misses == 0) {
		return ""
	}
	return "hits: " + strconv.Itoa(counts.hits) + ", misses: " + strconv.Itoa(counts.misses)
}

var _ rendering.TilingStatisticProvider = (*Image)(nil)

// cachedTilingSource is newTilingSource behind the cache.
//
// A tile found is a hit, and one that had to be rendered is a miss, whether it
// went into the cache afterwards or not. Java counts a miss once the paint is
// made, not before, so a tile that fails to render is neither.
func (i *Image) cachedTilingSource(paint rendering.TilingPaint) (paintSource, error) {
	key, cacheable := tilingKeyOf(paint, i.transform,
		i.interpolation != rendering.NearestNeighbor)
	if cacheable && i.tiles != nil {
		if cached, found := i.tiles[key]; found {
			i.counts().hits++
			return cached, nil
		}
	}
	source, err := i.newTilingSource(paint)
	if err != nil {
		return nil, err
	}
	if cacheable {
		if i.tiles == nil {
			i.tiles = map[tilingKey]*textureContext{}
		}
		i.tiles[key] = source
	}
	i.counts().misses++
	return source, nil
}

// ClearTileCache drops the tiles rendered so far, and with them the count of
// how often they were found.
//
// Java has no such method: its cache is a WeakHashMap on a PageDrawer, and a
// PageDrawer is made for one page and dropped after it, taking the counts of its
// factory with it. A Backend here belongs to the caller and can outlive any
// number of pages, so the caller says when the tiles stop being worth keeping,
// and the statistic starts over as a new factory's would.
func (i *Image) ClearTileCache() {
	i.tiles = nil
	if i.tilingCounts != nil {
		*i.tilingCounts = tilingStatistic{}
	}
}

// componentsKey packs a colour's components into something comparable.
//
// A Go slice cannot be a map key and an array cannot hold a count that varies,
// so the numbers are written out. The exact bits are used rather than a
// rounding, because two colours that differ in the last place paint two tiles.
func componentsKey(components []float32) string {
	var packed strings.Builder
	for _, c := range components {
		var bytes [4]byte
		binary.BigEndian.PutUint32(bytes[:], math.Float32bits(c))
		packed.Write(bytes[:])
	}
	return packed.String()
}
