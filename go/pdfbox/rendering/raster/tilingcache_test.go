package raster

// The cache in front of the tile.
//
// What it must not do is change a pixel, and `page_test.go` says so: the
// patterns page fills four times, three of them with the same two patterns,
// and its counts did not move when the cache went in. What is asserted here is
// that it is a cache at all -- that the second fill of a pattern does not
// render the tile again -- because nothing about the pixels can tell.

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/awt/geom"
	pdfbox "github.com/shinguakira/pdfbox-go/go/pdfbox"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/graphics/pattern"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/rendering"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/util"
)

// aTilingPaint is a coloured tiling pattern over the given stream.
func aTilingPaint(t *testing.T) rendering.TilingPaint {
	t.Helper()
	p := pattern.NewPDTilingPattern(nil)
	p.SetPaintType(1)
	p.SetTilingType(1)
	p.SetBBox(common.NewPDRectangleOfSize(10, 10))
	p.SetXStep(10)
	p.SetYStep(10)

	out, err := p.ContentStream().CreateOutputStream()
	if err != nil {
		t.Fatalf("opening the pattern stream: %v", err)
	}
	if _, err := out.Write([]byte("1 0 0 rg 0 0 5 5 re f\n")); err != nil {
		t.Fatalf("writing the pattern stream: %v", err)
	}
	if err := out.Close(); err != nil {
		t.Fatalf("closing the pattern stream: %v", err)
	}

	return rendering.TilingPaint{
		Pattern:       p,
		Transform:     geom.NewAffineTransform(1, 0, 0, 1, 0, 0),
		PatternMatrix: util.NewMatrixOf(1, 0, 0, 1, 0, 0),
	}
}

// TestTheSamePatternKeysTheSame is TilingPaintParameter.equals: the key is the
// two matrices, the pattern's stream and the colour space, so the same pattern
// painted the same way is the same entry.
func TestTheSamePatternKeysTheSame(t *testing.T) {
	paint := aTilingPaint(t)
	identity := geom.NewAffineTransform(1, 0, 0, 1, 0, 0)

	first, ok := tilingKeyOf(paint, identity, true)
	if !ok {
		t.Fatal("the paint has no key")
	}
	// A second value naming the same pattern, built separately, as a second
	// `scn` on the same page would.
	same := rendering.TilingPaint{
		Pattern:       paint.Pattern,
		Transform:     geom.NewAffineTransform(1, 0, 0, 1, 0, 0),
		PatternMatrix: util.NewMatrixOf(1, 0, 0, 1, 0, 0),
	}
	second, _ := tilingKeyOf(same, geom.NewAffineTransform(1, 0, 0, 1, 0, 0), true)
	if first != second {
		t.Error("the same pattern painted the same way keys differently")
	}

	// A different transform is a different tile: the raster is sized by it.
	under, _ := tilingKeyOf(paint, geom.NewAffineTransform(2, 0, 0, 2, 0, 0), true)
	if first == under {
		t.Error("the same pattern under a different transform keys the same")
	}

	// So is a different pattern matrix.
	moved := paint
	moved.PatternMatrix = util.NewMatrixOf(1, 0, 0, 1, 5, 5)
	shifted, _ := tilingKeyOf(moved, identity, true)
	if first == shifted {
		t.Error("the same pattern under a different pattern matrix keys the same")
	}

	// And so is a different pattern.
	other, _ := tilingKeyOf(aTilingPaint(t), identity, true)
	if first == other {
		t.Error("two different patterns key the same")
	}

	// So is the same pattern sampled the other way. The source bakes the
	// filter in -- see textureContext.colorAt -- so one built under
	// NEAREST_NEIGHBOR must not be handed to a fill under BICUBIC.
	unfiltered, _ := tilingKeyOf(paint, identity, false)
	if first == unfiltered {
		t.Error("a filtered and an unfiltered tile share a key, so one fill " +
			"would take the other's sampling")
	}
}

// TestAPatternsTileIsRenderedOnce is what the cache is for.
func TestAPatternsTileIsRenderedOnce(t *testing.T) {
	paint := aTilingPaint(t)
	i := NewImage(20, 20, rendering.RGB)

	// newTilingSource needs a drawer to run the tile's stream, and there is
	// none here, so the cache is exercised through its own two calls: the
	// second must answer the first's value without going near the drawer.
	key, ok := tilingKeyOf(paint, i.transform,
		i.interpolation != rendering.NearestNeighbor)
	if !ok {
		t.Fatal("the paint has no key")
	}
	rendered := &textureContext{}
	i.tiles = map[tilingKey]*textureContext{key: rendered}

	source, err := i.cachedTilingSource(paint)
	if err != nil {
		t.Fatalf("cachedTilingSource: %v", err)
	}
	if source != rendered {
		t.Error("the second fill rendered the tile again instead of taking the cached one")
	}

	i.ClearTileCache()
	if i.tiles != nil {
		t.Error("ClearTileCache left the tiles behind")
	}
}

// What an uncoloured pattern does with the cache is JAVA-BUGS.md 86, and the
// test that pinned Java's answer -- that it is never cached at all -- is in
// javabug86_test.go with the corrected one beside it.

// TestAPaintWithNoStreamIsNotCached is the other guard: a pattern read back
// from a dictionary has no stream to key on, and drawing it every time is
// better than keying two of them together.
func TestAPaintWithNoStreamIsNotCached(t *testing.T) {
	fromDictionary := pattern.NewPDTilingPatternOf(cos.NewDictionary())
	_, ok := tilingKeyOf(rendering.TilingPaint{
		Pattern:       fromDictionary,
		Transform:     geom.NewAffineTransform(1, 0, 0, 1, 0, 0),
		PatternMatrix: util.NewMatrixOf(1, 0, 0, 1, 0, 0),
	}, geom.NewAffineTransform(1, 0, 0, 1, 0, 0), true)
	if ok {
		t.Error("a pattern with no stream was given a key")
	}
}

// TestADifferentDeviceScaleKeysDifferently is Java's `xform` field: it decides
// how many pixels the tile is rasterized into, so two of them are two tiles.
func TestADifferentDeviceScaleKeysDifferently(t *testing.T) {
	paint := aTilingPaint(t)
	identity := geom.NewAffineTransform(1, 0, 0, 1, 0, 0)

	first, ok := tilingKeyOf(paint, identity, true)
	if !ok {
		t.Fatal("the paint has no key")
	}
	atTwice := paint
	atTwice.Transform = geom.NewAffineTransform(2, 0, 0, 2, 0, 0)
	second, _ := tilingKeyOf(atTwice, identity, true)
	if first == second {
		t.Error("the same pattern at two device scales keys the same")
	}
}

// TestTheTilingStatisticIsEmptyBeforeAnyPaint is `getStatistic` while both
// counts are zero: no pattern was asked for, so there is nothing to say.
//
// PDFBOX-6393, Apache 0099bdc10. The commit has no test in Java.
func TestTheTilingStatisticIsEmptyBeforeAnyPaint(t *testing.T) {
	i := NewImage(20, 20, rendering.RGB)
	if got := i.TilingStatistic(); got != "" {
		t.Errorf("TilingStatistic() = %q before any pattern was painted, want none", got)
	}
}

// TestTheTilingStatisticCountsHits is `++hits`, where the factory finds the
// paint it is asked for. The two counts are written out as `"hits: " + hits +
// ", misses: " + misses`.
func TestTheTilingStatisticCountsHits(t *testing.T) {
	paint := aTilingPaint(t)
	i := NewImage(20, 20, rendering.RGB)
	key, ok := tilingKeyOf(paint, i.transform,
		i.interpolation != rendering.NearestNeighbor)
	if !ok {
		t.Fatal("the paint has no key")
	}
	i.tiles = map[tilingKey]*textureContext{key: {}}

	for fill := 0; fill < 2; fill++ {
		if _, err := i.cachedTilingSource(paint); err != nil {
			t.Fatalf("cachedTilingSource: %v", err)
		}
	}
	if got, want := i.TilingStatistic(), "hits: 2, misses: 0"; got != want {
		t.Errorf("TilingStatistic() = %q, want %q", got, want)
	}
}

// TestAPageOfPatternsCountsItsHitsAndMisses is the statistic end to end.
//
// `patterns.pdf` paints four times: the coloured pattern P0 is filled and
// stroked, and the uncoloured pattern P1 is filled in two colours. The factory's
// key is the pattern matrix, the pattern's stream, the colour space and the
// colour's components, so P0's stroke finds the paint its fill made, which is
// the one hit, and the two colours of P1 are two entries: three paints had to be
// made, which are the three misses.
func TestAPageOfPatternsCountsItsHitsAndMisses(t *testing.T) {
	document, err := pdfbox.LoadPDF("testdata/patterns.pdf")
	if err != nil {
		t.Fatalf("loading the page: %v", err)
	}
	defer document.Close()

	renderer := rendering.NewPDFRenderer(document)
	width, height, surfaceType, err := renderer.SurfaceSizeOfPage(0, 1, rendering.RGB)
	if err != nil {
		t.Fatalf("SurfaceSizeOfPage: %v", err)
	}
	backend := NewImage(width, height, surfaceType)
	renderer.SetBackend(backend, false)
	if err := renderer.RenderImageOfType(0, 1, rendering.RGB); err != nil {
		t.Fatalf("rendering the page: %v", err)
	}

	if got, want := backend.TilingStatistic(), "hits: 1, misses: 3"; got != want {
		t.Errorf("TilingStatistic() = %q, want %q", got, want)
	}
}

// TestACopyOfTheImageCountsIntoTheSameStatistic: Create makes a copy that draws
// to the same place and shares the tile cache, the way Java's is a field of the
// one PageDrawer, so what the factory counted is shared with it too.
func TestACopyOfTheImageCountsIntoTheSameStatistic(t *testing.T) {
	paint := aTilingPaint(t)
	i := NewImage(20, 20, rendering.RGB)
	key, _ := tilingKeyOf(paint, i.transform,
		i.interpolation != rendering.NearestNeighbor)
	i.tiles = map[tilingKey]*textureContext{key: {}}

	copied, isImage := i.Create().(*Image)
	if !isImage {
		t.Fatal("Create did not answer an Image")
	}
	if _, err := copied.cachedTilingSource(paint); err != nil {
		t.Fatalf("cachedTilingSource: %v", err)
	}
	if got, want := i.TilingStatistic(), "hits: 1, misses: 0"; got != want {
		t.Errorf("TilingStatistic() = %q after the copy was painted with, want %q", got, want)
	}
}

// TestClearingTheTileCacheStartsTheStatisticOver: Java's factory belongs to one
// PageDrawer, so its counts are the page's; emptying the cache is the nearest
// this port has to dropping the factory, and the counts go with the tiles.
func TestClearingTheTileCacheStartsTheStatisticOver(t *testing.T) {
	paint := aTilingPaint(t)
	i := NewImage(20, 20, rendering.RGB)
	key, _ := tilingKeyOf(paint, i.transform,
		i.interpolation != rendering.NearestNeighbor)
	i.tiles = map[tilingKey]*textureContext{key: {}}
	if _, err := i.cachedTilingSource(paint); err != nil {
		t.Fatalf("cachedTilingSource: %v", err)
	}

	i.ClearTileCache()
	if got := i.TilingStatistic(); got != "" {
		t.Errorf("TilingStatistic() = %q after ClearTileCache, want none", got)
	}
}
