package filter

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"sync"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
)

// Predictor support for the Flate and LZW filters.
//
// Port of org.apache.pdfbox.filter.Predictor. A predictor transforms each row
// of data so that it compresses better; the decoder has to undo it. PDF uses
// the TIFF predictor (2) and the PNG predictors (10 to 14). Cross-reference
// streams almost always use 12, PNG Up, so nothing parses without this.
//
// # Java's int, all the way through
//
// Every calculation in the row decoders is done the way Java does it: in 32-bit
// int, where a product wraps, a shift uses only the low five bits of its count,
// and a byte passed as an int is sign-extended. The decode parameters come
// straight out of the PDF, so a malformed file reaches all three, and the port
// gives PDFBox's answer for that file only if its arithmetic is Java's. Go's int
// is 64 bits and Go's shifts do not wrap their count, and each of those once
// gave a different answer here. conventions/java-to-go.md: "use int32 where the
// width is load-bearing". TestPredictorAnswersWhatPDFBoxAnswers holds PDFBox's
// own output for each case.
//
// The row length is the exception, because Java's is. It is a long since
// PDFBOX-6384, a parameter that is not positive gives no row, and a row that is
// empty or longer than a limit is refused before anything is decoded
// (PDFBOX-6304, PDFBOX-6265).

var (
	// errPredictorIndex stands for the ArrayIndexOutOfBoundsException that
	// Predictor.decodePredictorRow throws when the decode parameters place a
	// sample outside its row. wrapPredictor refuses the parameters that do it
	// since PDFBOX-6384, so only a direct call gets here: /Colors -2 at eight
	// bits is a pixel of -1 bytes.
	errPredictorIndex = errors.New("filter: predictor sample outside its row")

	// errNonPositiveRowLength is PredictorOutputStream's IOException,
	// "Calculated row length is not positive".
	errNonPositiveRowLength = errors.New("filter: calculated row length is not positive")

	// errRowLengthTooHigh is its IOException "Calculated row length is too
	// high", PDFBOX-6265.
	errRowLengthTooHigh = errors.New("filter: calculated row length is too high")
)

// SysPropPredictorMaxRowLength names the environment variable that sets the
// limit on the length of a predictor's row, in bytes.
//
// Port of Filter.SYSPROP_PREDICTOR_MAX_ROW_LENGTH, which Java reads with
// System.getProperty; Go has no system properties, so the port reads the
// environment under the same name, as it does for SysPropCCITTFaxMaxBytes. The
// example in that constant's javadoc sets the CCITT property, not this one,
// which looks like a copy-and-paste slip.
const SysPropPredictorMaxRowLength = "org.apache.pdfbox.filter.predictormaxrowlength"

// defaultMaxPredictorRowLength is the limit when the environment sets none:
// "PDFBOX-6265: prevent OOM with extreme values".
const defaultMaxPredictorRowLength int64 = 10_000_000

// copyBufferSize is io.Copy's own buffer size, which is what these stand in
// for.
const copyBufferSize = 32 * 1024

// copyBuffers holds the buffers predictorDecoder.decode copies unpredicted data
// through.
var copyBuffers = sync.Pool{New: func() any {
	buffer := make([]byte, copyBufferSize)
	return &buffer
}}

// decodePredictorRow undoes the prediction on one row, in place.
//
// Port of Predictor.decodePredictorRow. actline is the row being decoded and
// lastline the row above it, already decoded. Where Java would index outside the
// row and throw, this returns errPredictorIndex; the row is then partly decoded,
// as Java's is, and the caller discards it, as Java's does.
func decodePredictorRow(predictor, colors, bitsPerComponent, columns int, actline, lastline []byte) error {
	if predictor == 1 {
		// no prediction
		return nil
	}

	bitsPerPixel := int32(colors) * int32(bitsPerComponent)
	bytesPerPixel := (bitsPerPixel + 7) / 8
	rowlength := int32(len(actline))

	switch predictor {
	case 2:
		return decodeTIFFSub(int32(colors), int32(bitsPerComponent), int32(columns), bytesPerPixel, actline)

	case 10:
		// PNG None

	case 11:
		// PNG Sub: add the pixel to the left. Java's first index is
		// bytesPerPixel itself, so a negative one throws straight away.
		if bytesPerPixel < 0 {
			return errPredictorIndex
		}
		for p := bytesPerPixel; p < rowlength; p++ {
			actline[p] += actline[p-bytesPerPixel]
		}

	case 12:
		// PNG Up: add the pixel above
		for p := range actline {
			actline[p] += lastline[p]
		}

	case 13:
		// PNG Average: add the mean of left and above. A negative
		// bytesPerPixel puts "left" ahead of p, and off the end of any row
		// with a byte in it.
		if bytesPerPixel < 0 && rowlength > 0 {
			return errPredictorIndex
		}
		for p := int32(0); p < rowlength; p++ {
			var left int
			if p-bytesPerPixel >= 0 {
				left = int(actline[p-bytesPerPixel])
			}
			up := int(lastline[p])
			actline[p] = byte(int(actline[p]) + (left+up)/2)
		}

	case 14:
		// PNG Paeth, which reads left the way Average does
		if bytesPerPixel < 0 && rowlength > 0 {
			return errPredictorIndex
		}
		for p := int32(0); p < rowlength; p++ {
			var a, c int // left, upper left
			if p-bytesPerPixel >= 0 {
				a = int(actline[p-bytesPerPixel])
				c = int(lastline[p-bytesPerPixel])
			}
			b := int(lastline[p]) // upper

			value := a + b - c
			absa, absb, absc := abs(value-a), abs(value-b), abs(value-c)

			switch {
			case absa <= absb && absa <= absc:
				actline[p] += byte(a)
			case absb <= absc:
				actline[p] += byte(b)
			default:
				actline[p] += byte(c)
			}
		}
	}
	return nil
}

// decodeTIFFSub undoes the TIFF horizontal-difference predictor.
func decodeTIFFSub(colors, bitsPerComponent, columns, bytesPerPixel int32, actline []byte) error {
	rowlength := int32(len(actline))

	if bitsPerComponent == 8 {
		// same algorithm as the PNG Sub predictor, and the same first index
		if bytesPerPixel < 0 {
			return errPredictorIndex
		}
		for p := bytesPerPixel; p < rowlength; p++ {
			actline[p] += actline[p-bytesPerPixel]
		}
		return nil
	}

	if bitsPerComponent == 16 {
		if bytesPerPixel < 0 && bytesPerPixel < rowlength-1 {
			return errPredictorIndex
		}
		for p := bytesPerPixel; p < rowlength-1; p += 2 {
			sub := int(actline[p])<<8 + int(actline[p+1])
			left := int(actline[p-bytesPerPixel])<<8 + int(actline[p-bytesPerPixel+1])
			actline[p] = byte((sub + left) >> 8)
			actline[p+1] = byte(sub + left)
		}
		return nil
	}

	if bitsPerComponent == 1 && colors == 1 {
		// bytesPerPixel cannot be used here: a row occupies a whole number of
		// bytes, and samples are packed high-order bit first.
		for p := int32(0); p < rowlength; p++ {
			for bit := 7; bit >= 0; bit-- {
				sub := int(actline[p]>>uint(bit)) & 1
				if p == 0 && bit == 7 {
					continue
				}
				var left int
				if bit == 7 {
					// bit 0 of the previous byte
					left = int(actline[p-1]) & 1
				} else {
					left = int(actline[p]>>uint(bit+1)) & 1
				}
				if (sub+left)&1 == 0 {
					actline[p] &^= 1 << uint(bit)
				} else {
					actline[p] |= 1 << uint(bit)
				}
			}
		}
		return nil
	}

	// everything else, i.e. 2 and 4 bits per component
	//
	// Java hands each byte to getBitSeq and calcSetBitSeq as an int, which
	// sign-extends it. At 1, 2 and 4 bits no component crosses a byte, only the
	// low eight bits are read, and the extension cannot be seen. At a depth that
	// does not divide 8 a component does cross one, its bit position goes
	// negative, and Java's shift reads the extension. The port passes the same
	// sign-extended value, so it reads the same bits.
	elements := columns * colors
	for p := colors; p < elements; p++ {
		bytePosSub := p * bitsPerComponent / 8
		bitPosSub := 8 - p*bitsPerComponent%8 - bitsPerComponent
		bytePosLeft := (p - colors) * bitsPerComponent / 8
		bitPosLeft := 8 - (p-colors)*bitsPerComponent%8 - bitsPerComponent

		if bytePosSub < 0 || bytePosSub >= rowlength || bytePosLeft < 0 || bytePosLeft >= rowlength {
			return errPredictorIndex
		}
		sub := getBitSeq(int(int8(actline[bytePosSub])), int(bitPosSub), int(bitsPerComponent))
		left := getBitSeq(int(int8(actline[bytePosLeft])), int(bitPosLeft), int(bitsPerComponent))
		actline[bytePosSub] = byte(calcSetBitSeq(int(int8(actline[bytePosSub])), int(bitPosSub),
			int(bitsPerComponent), sub+left))
	}
	return nil
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// calculateRowLength returns the number of bytes one row occupies, rounded up
// to a whole byte, or 0 for a parameter that is not positive.
//
// Port of Predictor.calculateRowLength. Since PDFBOX-6384 it is a long, "to
// avoid an overflow to a small row length with huge parameters": in 32 bits
// /Columns 1073741825 at 4 bits was a row of one byte. The test of each
// parameter keeps two negatives from multiplying into a positive.
func calculateRowLength(colors, bitsPerComponent, columns int) int64 {
	if colors <= 0 || bitsPerComponent <= 0 || columns <= 0 {
		return 0
	}
	// long to avoid an overflow to a small row length with huge parameters
	bitsPerPixel := int64(colors) * int64(bitsPerComponent)
	return (int64(columns)*bitsPerPixel + 7) / 8
}

// getBitSeq reads a bit field out of a byte.
//
// In Java's int: each shift uses the low five bits of its count, and >>> fills
// from the top of 32 bits.
func getBitSeq(by, startBit, bitSize int) int {
	mask := int32(1)<<(uint(bitSize)&31) - 1
	return int(int32(uint32(int32(by))>>(uint(startBit)&31)) & mask)
}

// calcSetBitSeq writes a bit field into a byte and returns the result. The
// value is truncated to bitSize bits. In Java's int, as getBitSeq is.
func calcSetBitSeq(by, startBit, bitSize, val int) int {
	mask := int32(1)<<(uint(bitSize)&31) - 1
	truncated := int32(val) & mask
	mask = ^(mask << (uint(startBit) & 31))
	return int((int32(by) & mask) | (truncated << (uint(startBit) & 31)))
}

// predictorParams holds the decode parameters a predictor needs.
type predictorParams struct {
	predictor        int
	colors           int
	bitsPerComponent int
	columns          int
}

// readPredictorParams reads the predictor settings out of a decode parameter
// dictionary, applying the PDF defaults.
//
// Predictor.wrapPredictor reads /Colors through Math.min(..., 32), so a stream
// that declares more colours than that is decoded as if it had 32. The clamp is
// here because that is where Java has it: before the row length is worked out,
// and before any row is decoded. qpdf/issue-1688a.pdf declares 536870913.
func readPredictorParams(decodeParams cos.ReadOnlyDictionary) predictorParams {
	p := predictorParams{predictor: 1, colors: 1, bitsPerComponent: 8, columns: 1}
	if decodeParams == nil {
		return p
	}
	p.predictor = decodeParams.GetIntDefault(cos.Predictor, 1)
	p.colors = min(decodeParams.GetIntDefault(cos.Colors, 1), 32)
	p.bitsPerComponent = decodeParams.GetIntDefault(cos.BitsPerComponent, 8)
	p.columns = decodeParams.GetIntDefault(cos.Columns, 1)
	return p
}

// predictorDecoder is what Predictor.wrapPredictor returns: how a stream is to
// be decoded, which is through a predictor or, where there is none, not at all.
// Java's is an output stream that the data is written into; the port's is
// pulled over a reader, because a decoder here is a reader-to-writer copy.
type predictorDecoder struct {
	params predictorParams

	// rowLength is the length of a row in bytes, once it has been checked. Only
	// a predictor above 1 has one.
	rowLength int
}

// wrapPredictor decides how a stream is decoded, and refuses the parameters
// that PredictorOutputStream's constructor refuses, before any data is read.
//
// Port of Predictor.wrapPredictor and that constructor:
//
//   - Only a predictor above 1 wraps the stream. 0 and below pass the data
//     through untouched, as 1 does.
//   - A row length that is not positive is refused, whatever the predictor is:
//     PDFBOX-6304, which closed JAVA-BUGS 88.
//   - So is a row length above the limit: PDFBOX-6265.
func wrapPredictor(params predictorParams) (*predictorDecoder, error) {
	if params.predictor <= 1 {
		// "If no predictor is specified, the original stream is returned."
		return &predictorDecoder{params: params}, nil
	}

	length := calculateRowLength(params.colors, params.bitsPerComponent, params.columns)
	if length <= 0 {
		// A zero row length (e.g. /Columns 0) would leave write() making no
		// progress, a non-terminating loop for non-PNG predictors; reject it
		// alongside negatives.
		return nil, fmt.Errorf("%w: %d", errNonPositiveRowLength, length)
	}
	// PDFBOX-6265: prevent OOM with extreme values
	if length > maxPredictorRowLength() {
		return nil, fmt.Errorf("%w: %d (colors: %d, bitsPerComponent: %d, columns: %d)",
			errRowLengthTooHigh, length, params.colors, params.bitsPerComponent, params.columns)
	}
	// Java's `(int) length`, which only a limit raised past the int range lets
	// wrap. It then makes an array of the wrapped size: a negative one throws
	// NegativeArraySizeException, and an empty one is a write loop that never
	// moves. The port refuses both.
	rowLength := int(int32(length))
	if rowLength <= 0 {
		return nil, fmt.Errorf("%w: %d", errNonPositiveRowLength, rowLength)
	}
	return &predictorDecoder{params: params, rowLength: rowLength}, nil
}

// maxPredictorRowLength is the limit on the length of a row: 10_000_000 bytes,
// unless the environment names another. A value that is not a number, or is not
// above zero, is ignored.
//
// Java's Long.parseLong also reads digits that are not ASCII, which
// strconv.ParseInt does not; a value written in them is ignored here.
func maxPredictorRowLength() int64 {
	maxRowLength := defaultMaxPredictorRowLength
	if sysProp, ok := os.LookupEnv(SysPropPredictorMaxRowLength); ok {
		if parsed, err := strconv.ParseInt(sysProp, 10, 64); err == nil && parsed > 0 {
			maxRowLength = parsed
		}
		// else ignore zero/negative values, and a value that is not a number
	}
	return maxRowLength
}

// decode reads predicted rows from r and writes the decoded data to w.
//
// Port of PredictorOutputStream.write and flush. Java wraps the destination and
// pushes bytes through it; the port pulls instead. The rows are assembled the
// same way either way, and what comes out is Java's:
//
//   - A PNG row starts with its algorithm: a signed Java byte, plus 10.
//   - The last row may be short. flush fills the rest of it with zeros and
//     decodes it whole, so the output is always a whole number of rows.
func (d *predictorDecoder) decode(w io.Writer, r io.Reader) error {
	if d.params.predictor <= 1 {
		// io.Copy would allocate 32 KB for each stream whose source has no
		// WriteTo and whose destination has no ReadFrom, which is a flate
		// stream going into a ReadWriteBuffer. A source that has WriteTo still
		// uses it; the buffer is only taken when io.Copy would have made one.
		// the pool holds *[]byte and nothing else puts anything in it; a Get
		// that somehow answers otherwise takes a fresh buffer rather than
		// failing, since the pool is an optimisation
		buffer, isBuffer := copyBuffers.Get().(*[]byte)
		if !isBuffer {
			fresh := make([]byte, copyBufferSize)
			buffer = &fresh
		}
		defer copyBuffers.Put(buffer)
		_, err := io.CopyBuffer(w, r, *buffer)
		return err
	}

	// A PNG predictor writes the algorithm as a leading byte on every row; a
	// TIFF predictor applies one algorithm to the whole stream.
	perRow := d.params.predictor >= 10

	br := bufio.NewReader(r)

	currentRow := make([]byte, d.rowLength)
	lastRow := make([]byte, d.rowLength)
	predictor := d.params.predictor

	for {
		if perRow {
			b, err := br.ReadByte()
			if err == io.EOF {
				return nil
			}
			if err != nil {
				return err
			}
			predictor = int(int8(b)) + 10
		}

		n, err := io.ReadFull(br, currentRow)
		if err == io.EOF {
			// no part of another row, so flush has nothing to complete
			return nil
		}
		short := err == io.ErrUnexpectedEOF
		if err != nil && !short {
			return err
		}
		if short {
			// flush: "The last row is allowed to be incomplete, and should be
			// completed with zeros."
			clear(currentRow[n:])
		}

		if err := decodePredictorRow(predictor, d.params.colors, d.params.bitsPerComponent,
			d.params.columns, currentRow, lastRow); err != nil {
			return err
		}
		if _, err := w.Write(currentRow); err != nil {
			return err
		}
		if short {
			return nil
		}

		// flipRows: the row just written is the row above the next one
		currentRow, lastRow = lastRow, currentRow
	}
}
