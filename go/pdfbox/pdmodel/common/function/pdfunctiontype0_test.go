package function_test

// Port of
// pdfbox/src/test/java/org/apache/pdfbox/pdmodel/common/function/TestPDFunctionType0.java,
// which PDFBOX-6385 (Apache 96315044b) added: the sample table of a type 0
// function must not be allocated from the declared /Size alone.
//
// The tests after those two are not Java's. PDFBOX-6333 (f21a42040) changed the
// length /Encode and /Decode need to hold a range, PDFBOX-5660 (004efeff4) made
// getSize answer an empty array where there is no /Size, and 96315044b made a
// sample the stream does not hold read as zeros. Java has no test of any of
// them; each expected value below follows from the Java code.

import (
	"runtime"
	"strings"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/filter"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common/function"
)

// createType0Function builds a type 0 function with the given /Domain, /Range,
// /Size and bits per sample; a nil /Size is left out.
func createType0Function(t *testing.T, domain, rangeValues *cos.Array, size []int,
	bitsPerSample int, data []byte) *function.PDFunctionType0 {
	t.Helper()
	var sizeArray *cos.Array
	if size != nil {
		sizeArray = cos.ArrayOfIntegers(size)
	}
	return createType0FunctionOfSizeArray(t, domain, rangeValues, sizeArray, bitsPerSample, data)
}

// createType0FunctionOfSizeArray is createType0Function with the /Size as an
// array, for sizes that are not integers.
func createType0FunctionOfSizeArray(t *testing.T, domain, rangeValues, size *cos.Array,
	bitsPerSample int, data []byte) *function.PDFunctionType0 {
	t.Helper()
	stream := cos.NewStream(filter.Provider{})
	stream.SetInt(cos.FunctionType, 0)
	stream.SetItem(cos.Domain, domain)
	stream.SetItem(cos.Range, rangeValues)
	if size != nil {
		stream.SetItem(cos.Size, size)
	}
	stream.SetInt(cos.BitsPerSample, bitsPerSample)
	out, err := stream.CreateWriter()
	if err != nil {
		t.Fatalf("CreateWriter: %v", err)
	}
	if _, err := out.Write(data); err != nil {
		t.Fatalf("writing the samples: %v", err)
	}
	if err := out.Close(); err != nil {
		t.Fatalf("closing the stream: %v", err)
	}
	return function.NewPDFunctionType0(stream)
}

// createFunctionOfSize is TestPDFunctionType0.createFunction: a type 0 function with
// the given /Size, one output value and 8 bits per sample.
func createFunctionOfSize(t *testing.T, size []int, data []byte) *function.PDFunctionType0 {
	t.Helper()
	domain := cos.NewArray()
	for range size {
		domain.Add(cos.IntegerZero)
		domain.Add(cos.IntegerOne)
	}
	rangeValues := cos.NewArray()
	rangeValues.Add(cos.IntegerZero)
	rangeValues.Add(cos.NewFloat(1))
	return createType0Function(t, domain, rangeValues, size, 8, data)
}

// TestSizeLargerThanSampleData: a function that declares a million samples, but
// has no sample data. Java counts the bytes its thread allocates; the port
// counts what the process allocates, which in a test that runs nothing beside it
// is the same.
func TestSizeLargerThanSampleData(t *testing.T) {
	// load and initialize the classes first
	if _, err := createFunctionOfSize(t, []int{2}, []byte{}).Eval([]float32{0.5}); err != nil {
		t.Fatalf("Eval: %v", err)
	}

	f := createFunctionOfSize(t, []int{1_000_000}, []byte{})
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	result, err := f.Eval([]float32{0.5})
	runtime.ReadMemStats(&after)
	if err != nil {
		t.Fatalf("Eval: %v", err)
	}
	allocated := after.TotalAlloc - before.TotalAlloc

	if result[0] != 0 {
		t.Errorf("result[0] = %v, want 0", result[0])
	}
	if allocated >= 1024*1024 {
		t.Errorf("%d bytes allocated", allocated)
	}
}

// TestSizeOverflow: a function whose number of samples overflows an int.
func TestSizeOverflow(t *testing.T) {
	f := createFunctionOfSize(t, []int{65536, 65536}, make([]byte, 4))

	result, err := f.Eval([]float32{0.5, 0.5})
	if err != nil {
		t.Fatalf("Eval: %v", err)
	}
	if result[0] != 0 {
		t.Errorf("result[0] = %v, want 0", result[0])
	}
}

// newRampFunction is a function of one input over the domain 0 to 3, with a
// /Size of 4, a /Range of 0 to 255 that /Decode follows and one 8 bit sample per
// step, so that an input at a whole number answers the sample's own value.
func newRampFunction(t *testing.T, data []byte) *function.PDFunctionType0 {
	t.Helper()
	return createType0Function(t, cos.ArrayOfFloats([]float32{0, 3}),
		cos.ArrayOfFloats([]float32{0, 255}), []int{4}, 8, data)
}

// TestSamplesTheStreamDoesNotHoldAreZero: the stream holds two of the four
// samples, 10 and 20. getSample answers an all zero sample for index 2 and 3, and
// the interpolation between sample 1 and the missing 2 runs from 20 to 0.
func TestSamplesTheStreamDoesNotHoldAreZero(t *testing.T) {
	f := newRampFunction(t, []byte{10, 20})

	for _, test := range []struct {
		input float32
		want  float32
	}{
		{0, 10},
		{1, 20},
		{1.5, 10},
		{2, 0},
		{3, 0},
	} {
		result, err := f.Eval([]float32{test.input})
		if err != nil {
			t.Fatalf("Eval(%v): %v", test.input, err)
		}
		if len(result) != 1 || result[0] != test.want {
			t.Errorf("Eval(%v) = %v, want [%v]", test.input, result, test.want)
		}
	}
}

// TestEveryDeclaredSampleThatTheStreamHoldsIsRead: the same four samples, all
// in the stream, so that nothing is missing.
func TestEveryDeclaredSampleThatTheStreamHoldsIsRead(t *testing.T) {
	f := newRampFunction(t, []byte{10, 20, 30, 40})

	for input, want := range []float32{10, 20, 30, 40} {
		result, err := f.Eval([]float32{float32(input)})
		if err != nil {
			t.Fatalf("Eval(%d): %v", input, err)
		}
		if len(result) != 1 || result[0] != want {
			t.Errorf("Eval(%d) = %v, want [%v]", input, result, want)
		}
	}
}

// TestSizeOfAFunctionWithoutOneIsEmpty: getSize answers a new, empty COSArray
// where there is no /Size, where it answered null before PDFBOX-5660.
func TestSizeOfAFunctionWithoutOneIsEmpty(t *testing.T) {
	f := createType0Function(t, cos.ArrayOfFloats([]float32{0, 1}),
		cos.ArrayOfFloats([]float32{0, 1}), nil, 8, []byte{})

	size := f.Size()
	if size == nil {
		t.Fatal("Size() = nil, want an empty array")
	}
	if size.Size() != 0 {
		t.Errorf("Size() = %v, want an empty array", size)
	}
	if f.Size() != size {
		t.Error("Size() answered another array the second time, want the one it made")
	}
}

// TestEncodeAndDecodeNeedTwoEntriesForEachParameter: PDFBOX-6333 made a range
// need paramNum * 2 + 2 entries, so that an array of odd length does not hold
// the range its last, half entry would start. With [0 3 0] there is a range for
// parameter 0 and none for parameter 1.
func TestEncodeAndDecodeNeedTwoEntriesForEachParameter(t *testing.T) {
	f := newRampFunction(t, []byte{10, 20, 30, 40})
	f.SetEncodeValues(cos.ArrayOfFloats([]float32{0, 3, 0}))
	f.SetDecodeValues(cos.ArrayOfFloats([]float32{0, 255, 0}))

	if f.EncodeForParameter(0) == nil {
		t.Error("EncodeForParameter(0) = nil, want the range [0 3]")
	}
	if got := f.EncodeForParameter(1); got != nil {
		t.Errorf("EncodeForParameter(1) = %v, want nil for an array of three entries", got)
	}
	if f.DecodeForParameter(0) == nil {
		t.Error("DecodeForParameter(0) = nil, want the range [0 255]")
	}
	if got := f.DecodeForParameter(1); got != nil {
		t.Errorf("DecodeForParameter(1) = %v, want nil for an array of three entries", got)
	}
}

// TestEvalWithAnOddDecodeIsAnError: with two outputs and a /Decode of three
// entries there is no decode range for the second output, and eval says so with
// an IOException, where it read past the array before PDFBOX-6333.
func TestEvalWithAnOddDecodeIsAnError(t *testing.T) {
	f := createType0Function(t, cos.ArrayOfFloats([]float32{0, 3}),
		cos.ArrayOfFloats([]float32{0, 255, 0, 255}), []int{4}, 8, []byte{10, 20, 30, 40, 50, 60, 70, 80})
	f.SetDecodeValues(cos.ArrayOfFloats([]float32{0, 255, 0}))

	result, err := f.Eval([]float32{1})
	if err == nil {
		t.Fatalf("Eval = %v, want an error", result)
	}
	if want := "Range missing in function /Decode entry"; !strings.Contains(err.Error(), want) {
		t.Errorf("Eval err = %q, want one saying %q", err, want)
	}
}

// TestMoreBitsPerSampleThanAReadCanTakePanics: ImageInputStream.readBits throws
// IllegalArgumentException for more than 64 bits, which is unchecked and which
// getSamples does not catch, so it leaves eval. The stream holds the nine bytes
// that one 65 bit sample takes; checked with JDK 17's MemoryCacheImageInputStream,
// whose readBits(65) throws java.lang.IllegalArgumentException.
func TestMoreBitsPerSampleThanAReadCanTakePanics(t *testing.T) {
	f := createType0Function(t, cos.ArrayOfFloats([]float32{0, 1}),
		cos.ArrayOfFloats([]float32{0, 1}), []int{1}, 65, make([]byte, 9))

	defer func() {
		if recover() == nil {
			t.Error("Eval returned, want it to panic as Java throws IllegalArgumentException")
		}
	}()
	//nolint:errcheck // the panic is the point
	f.Eval([]float32{0.5})
}

// newGridFunction is a function of two inputs over 0 to 1, with one output and
// the samples 1 to 6, whose /Range is 0 to 255 and so lets them through. With a
// /Size of [2 3] the /Encode that stands in for none is [0 1 0 2], so an input
// of 0 or 1 in each direction lands on the first or the last row and column.
func newGridFunction(t *testing.T, size *cos.Array) *function.PDFunctionType0 {
	t.Helper()
	return createType0FunctionOfSizeArray(t, cos.ArrayOfFloats([]float32{0, 1, 0, 1}),
		cos.ArrayOfFloats([]float32{0, 255}), size, 8, []byte{1, 2, 3, 4, 5, 6})
}

func assertEval(t *testing.T, f *function.PDFunctionType0, input []float32, want float32) {
	t.Helper()
	result, err := f.Eval(input)
	if err != nil {
		t.Fatalf("Eval(%v): %v", input, err)
	}
	if len(result) != 1 || result[0] != want {
		t.Errorf("Eval(%v) = %v, want [%v]", input, result, want)
	}
}

// TestTwoDimensionalSampleTable: the first input varies fastest, so with a /Size
// of [2 3] the sample of column x and row y is number x + 2 * y, as the
// specification lays the table out. The current PDFBox answered 1, 2, 5 and 6.
func TestTwoDimensionalSampleTable(t *testing.T) {
	f := newGridFunction(t, cos.ArrayOfIntegers([]int{2, 3}))

	assertEval(t, f, []float32{0, 0}, 1)
	assertEval(t, f, []float32{1, 0}, 2)
	assertEval(t, f, []float32{0, 1}, 5)
	assertEval(t, f, []float32{1, 1}, 6)
}

// TestFractionalSizesAreCountedAsJavaCountsThem: Java multiplies the size
// product by each /Size entry as a float and truncates it back to an int, and
// divides it again the same way. Where the entries are reals, 2.9 and 3.9,
// the table's strides are the integer parts, but the division loses what the
// multiplication did not: for the input (1, 0), which lands on column 1 of row 0,
//
//	sizeProduct = (int) (1 * 2.9f) = 2;  index = 2 * 0 = 0;
//	sizeProduct = (int) (2 / 2.9f) = 0;  index += 0 * 1 = 0
//
// is sample number 0, which is 1; in integer arithmetic it would be 2 / 2 = 1,
// index 1 and the sample 2. For (1, 1), which lands on row 2, the index is
// 2 * 2 + 0 = 4, the sample 5, where integers give 5 and the sample 6. The
// current PDFBox answered 1 and 5.
func TestFractionalSizesAreCountedAsJavaCountsThem(t *testing.T) {
	f := newGridFunction(t, cos.ArrayOfFloats([]float32{2.9, 3.9}))

	assertEval(t, f, []float32{1, 0}, 1)
	assertEval(t, f, []float32{1, 1}, 5)
}

// TestSizeOfZeroIsNotDividedBy: the size product is divided by the /Size entries
// on the way back down, and Java divides as float, so a /Size entry of 0 gives
// NaN and the index 0 where an integer division would throw. With no samples,
// since the table has 0 of them, the answer is 0. The current PDFBox answered
// [0.0].
func TestSizeOfZeroIsNotDividedBy(t *testing.T) {
	f := newGridFunction(t, cos.ArrayOfIntegers([]int{0, 3}))

	assertEval(t, f, []float32{0.5, 0.5}, 0)
}

// TestSizeThatDoesNotFitAnIntWrapsLikeAnInt: the table of three inputs the sizes
// 100000, 100000 and 3 describe has more samples than an int counts, and the
// index of the last row, which Java works out in int arithmetic, wraps to
// somewhere else, 2147378524 and not 5 * 10^9 and more. There is no sample
// there, six being all the data holds, and so the answer is 0 and not a
// failure. The current PDFBox answered [0.0].
func TestSizeThatDoesNotFitAnIntWrapsLikeAnInt(t *testing.T) {
	f := createType0FunctionOfSizeArray(t,
		cos.ArrayOfFloats([]float32{0, 1, 0, 1, 0, 1}), cos.ArrayOfFloats([]float32{0, 255}),
		cos.ArrayOfIntegers([]int{100000, 100000, 3}), 8, []byte{1, 2, 3, 4, 5, 6})

	assertEval(t, f, []float32{1, 1, 1}, 0)
}

// TestSizeThatIsNegativeHoldsNoSamples: a negative /Size entry counts as 0 where
// the number of samples is worked out, Math.max(sizes.getInt(i), 0), so the
// function has an empty table and answers 0.
func TestSizeThatIsNegativeHoldsNoSamples(t *testing.T) {
	f := createType0Function(t, cos.ArrayOfFloats([]float32{0, 1}),
		cos.ArrayOfFloats([]float32{0, 1}), []int{-5}, 8, make([]byte, 9))

	assertEval(t, f, []float32{0.5}, 0)
}

// TestNoBitsPerSampleHoldsNoSamples: with 0 bits to a sample, no sample fits in
// any number of bytes, which Java works out as 0 samples available, where it
// would otherwise divide by 0. The function answers 0.
func TestNoBitsPerSampleHoldsNoSamples(t *testing.T) {
	f := createType0Function(t, cos.ArrayOfFloats([]float32{0, 1}),
		cos.ArrayOfFloats([]float32{0, 1}), []int{2}, 0, make([]byte, 9))

	assertEval(t, f, []float32{0.5}, 0)
}
