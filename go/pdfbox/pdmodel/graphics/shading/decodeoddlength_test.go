package shading

// PDFBOX-6333, Apache f21a42040, which is also the change of
// PDFunctionType0.getDecodeForParameter and getEncodeForParameter: a range takes
// two entries of the array, so a /Decode that is too short to hold the one asked
// for, as an array of odd length is for its last entry, has no range for it.
//
//	if (decodeValues != null && decodeValues.size() >= paramNum * 2 + 2)
//
// was paramNum * 2 + 1, which let through a range whose maximum is past the end
// of the array and failed with IndexOutOfBoundsException on the first read of it.
// Java has no test of it; the values below follow from the condition and from
// the IOException collectTriangles throws for a missing range.

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/awt/geom"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/util"
)

// TestDecodeForParameterNeedsTwoEntries: with /Decode of nine entries, which is
// the ten an RGB mesh needs minus the last, the fifth parameter has no range.
func TestDecodeForParameterNeedsTwoEntries(t *testing.T) {
	dict, stream := meshDictionary(t, ShadingType4, nil)
	dict.SetItem(cos.Decode, arrayOfFloats(0, 255, 0, 255, 0, 1, 0, 1, 0))
	created, err := NewPDShading(stream)
	if err != nil {
		t.Fatal(err)
	}
	mesh := created.(*PDShadingType4)

	for param := 0; param < 4; param++ {
		if mesh.DecodeForParameter(param) == nil {
			t.Errorf("DecodeForParameter(%d) = nil, want the range at entries %d and %d",
				param, param*2, param*2+1)
		}
	}
	if got := mesh.DecodeForParameter(4); got != nil {
		t.Errorf("DecodeForParameter(4) = %v, want nil for an array of nine entries", got)
	}
	if got := mesh.DecodeForParameter(5); got != nil {
		t.Errorf("DecodeForParameter(5) = %v, want nil past the end of the array", got)
	}
}

// TestMeshWithAnOddDecodeIsAnError: the colour component whose range is cut
// short is a missing one, which is an IOException, where it was an index out of
// range on the first vertex.
func TestMeshWithAnOddDecodeIsAnError(t *testing.T) {
	data := []byte{
		0 /* flag */, 0, 0 /* x, y */, 255, 0, 0, /* red */
		0 /* flag */, 100, 0 /* x, y */, 0, 255, 0, /* green */
		0 /* flag */, 0, 100 /* x, y */, 0, 0, 255, /* blue */
	}
	dict, stream := meshDictionary(t, ShadingType4, data)
	dict.SetItem(cos.Decode, arrayOfFloats(0, 255, 0, 255, 0, 1, 0, 1, 0))
	created, err := NewPDShading(stream)
	if err != nil {
		t.Fatal(err)
	}

	triangles, err := created.(*PDShadingType4).collectTriangles(
		geom.NewIdentityTransform(), util.NewMatrix())
	if err == nil {
		t.Fatalf("collectTriangles() = %d triangles, want an error", len(triangles))
	}
	if want := "Range missing in shading /Decode entry"; err.Error() != want {
		t.Errorf("collectTriangles() error = %q, want %q", err, want)
	}
}
