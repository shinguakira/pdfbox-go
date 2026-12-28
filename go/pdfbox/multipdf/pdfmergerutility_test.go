package multipdf_test

// Port of org.apache.pdfbox.multipdf.PDFMergerUtilityTest.
//
// All twenty-five `@Test` methods are ported. Twelve of them read a PDF out of
// `target/pdfs`, a directory the Maven build fills by downloading files from
// the issue tracker; those are in mergerdownloaded_test.go, which skips them
// where the directory is empty, and the helpers they share are here. They are
// testStructureTreeMerge, 2, 3, 6, 7, testMissingParentTreeNextKey,
// testMergeBogusStructParents1 and 2, testParentTree, testMappingXObjects,
// testOutlinesSelfParent and testPDFBox515.
//
// What is left out of the ported ones:
//
//   - The pixel half of `checkMergeIdentical`, which renders both sources and
//     the merged file with `PDFRenderer` and compares them. Nothing implements
//     `rendering.Backend`; `track/raster` has it. The page-count half is here,
//     and so is a check the rendering was standing in for -- see
//     TestJpegCcitt.
//
// The assertion values -- 104 elements, 192 IDTree entries, page index 4 -- are
// the Java's.

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/multipdf"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/common"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/documentinterchange/logicalstructure"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/documentinterchange/markedcontent"
	graphicsform "github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/graphics/form"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/interactive/action"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/interactive/annotation"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/interactive/documentnavigation/destination"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/interactive/form"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/text"
)

// srcDir is the Java's SRCDIR.
const srcDir = "../../../pdfbox/src/test/resources/input/merge/"

// TestPDFMergerUtility merges "two PDF files with identically named but
// different global resources ... two fonts each named /TT1 and /TT0 that are
// Arial and Courier and vice versa in the second file. Revisions before 1613017
// fail this test because global resources were merged which made trouble when
// resources of the same kind had the same name."
func TestPDFMergerUtility(t *testing.T) {
	checkMergeIdentical(t, "PDFBox.GlobalResourceMergeTest.Doc01.decoded.pdf",
		"PDFBox.GlobalResourceMergeTest.Doc02.decoded.pdf",
		"GlobalResourceMergeTestResult1.pdf")
}

// TestPDFMergerUtility2 is the same two documents undecoded. See PDFBOX-2893.
func TestPDFMergerUtility2(t *testing.T) {
	checkMergeIdentical(t, "PDFBox.GlobalResourceMergeTest.Doc01.pdf",
		"PDFBox.GlobalResourceMergeTest.Doc02.pdf",
		"GlobalResourceMergeTestResult3.pdf")
}

// TestJpegCcitt merges "two PDF files with JPEG and CCITT ... A few revisions
// before 1704911 this test failed because the clone utility attempted to decode
// and re-encode the streams, see PDFBOX-2893".
//
// Java says that by rendering all three files and comparing pixels. That needs
// `track/raster`, and the sentence does not: if a stream were decoded and
// re-encoded on the way through, its bytes would change. So the merged file's
// image streams are compared with the sources' raw bytes, which is the claim
// the rendering was standing in for and is a stronger statement of it.
func TestJpegCcitt(t *testing.T) {
	merged := checkMergeIdentical(t, "jpegrgb.pdf", "multitiff.pdf",
		"JpegMultiMergeTestResult.pdf")

	want := append(imageStreamsOf(t, filepath.Join(srcDir, "jpegrgb.pdf")),
		imageStreamsOf(t, filepath.Join(srcDir, "multitiff.pdf"))...)
	got := imageStreamsOf(t, merged)
	if len(got) != len(want) {
		t.Fatalf("the merged file holds %d image streams, want %d", len(got), len(want))
	}
	for i := range want {
		if !bytes.Equal(got[i], want[i]) {
			t.Errorf("image stream %d is %d raw bytes in the merged file and %d in "+
				"the source; the clone utility decoded and re-encoded it",
				i, len(got[i]), len(want[i]))
		}
	}
}

// TestPDFMergerOpenAction is PDFBOX-3972: "Test that OpenAction page
// destination isn't lost after merge."
func TestPDFMergerOpenAction(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "MergerOpenActionTest1.pdf")
	second := filepath.Join(dir, "MergerOpenActionTest2.pdf")
	result := filepath.Join(dir, "MergerOpenActionTestResult.pdf")

	doc1 := pdmodel.NewPDDocument()
	doc1.AddPage(pdmodel.NewPDPage())
	doc1.AddPage(pdmodel.NewPDPage())
	doc1.AddPage(pdmodel.NewPDPage())
	if err := doc1.SaveToFile(first); err != nil {
		t.Fatal(err)
	}
	doc1.Close()

	doc2 := pdmodel.NewPDDocument()
	doc2.AddPage(pdmodel.NewPDPage())
	doc2.AddPage(pdmodel.NewPDPage())
	doc2.AddPage(pdmodel.NewPDPage())
	fitDestination := destination.NewPDPageFitDestination()
	fitDestination.SetPage(doc2.Page(1))
	doc2.DocumentCatalog().SetOpenAction(fitDestination)
	if err := doc2.SaveToFile(second); err != nil {
		t.Fatal(err)
	}
	doc2.Close()

	merger := multipdf.NewPDFMergerUtility()
	merger.AddSourceFile(first)
	merger.AddSourceFile(second)
	merger.SetDestinationFileName(result)
	if err := merger.MergeDocuments(); err != nil {
		t.Fatalf("mergeDocuments: %v", err)
	}

	mergedDoc, err := pdfbox.LoadPDF(result)
	if err != nil {
		t.Fatal(err)
	}
	defer mergedDoc.Close()
	documentCatalog := mergedDoc.DocumentCatalog()
	openAction, err := documentCatalog.OpenAction()
	if err != nil {
		t.Fatalf("getOpenAction: %v", err)
	}
	pageDestination, isPageDestination := openAction.(destination.PageDestination)
	if !isPageDestination {
		t.Fatalf("the open action is %T, want a page destination", openAction)
	}
	page, isPage := pageDestination.Page().(*pdmodel.PDPage)
	if !isPage {
		t.Fatalf("the destination names %T, not a page", pageDestination.Page())
	}
	if got := documentCatalog.Pages().IndexOf(page); got != 4 {
		t.Errorf("the open action points at page index %d, want 4", got)
	}
}

// TestStructureTreeMerge4 is PDFBOX-4417: "Same as the previous tests, but this
// one failed when the previous tests succeeded because of more bugs with
// cloning."
func TestStructureTreeMerge4(t *testing.T) {
	dir := t.TempDir()
	merged := filepath.Join(dir, "PDFBOX-4417-001031-merged.pdf")

	src := loadFixture(t, "PDFBOX-4417-001031.pdf")
	counter := &elementCounter{}
	counter.walk(structureTreeRootOf(t, src).K())
	singleCnt := counter.cnt
	singleSetSize := len(counter.set)
	if singleCnt != 104 {
		t.Errorf("the source has %d elements, want 104", singleCnt)
	}
	if singleSetSize != 104 {
		t.Errorf("the source has %d distinct elements, want 104", singleSetSize)
	}

	dst := loadFixture(t, "PDFBOX-4417-001031.pdf")
	if err := multipdf.NewPDFMergerUtility().AppendDocument(dst, src); err != nil {
		t.Fatalf("appendDocument: %v", err)
	}
	src.Close()
	if err := dst.SaveToFile(merged); err != nil {
		t.Fatal(err)
	}
	dst.Close()

	dst = loadFile(t, merged)
	// Assume that the merged tree has double element count
	counter = &elementCounter{}
	counter.walk(structureTreeRootOf(t, dst).K())
	if counter.cnt != singleCnt*2 {
		t.Errorf("the merged tree has %d elements, want %d", counter.cnt, singleCnt*2)
	}
	if len(counter.set) != singleSetSize*2 {
		t.Errorf("the merged tree has %d distinct elements, want %d",
			len(counter.set), singleSetSize*2)
	}
	checkWithNumberTree(t, dst)
	checkForPageOrphans(t, dst)
	dst.Close()
	checkStructTreeRootCount(t, merged)
}

// TestStructureTreeMerge5 is PDFBOX-4417 again, on the file whose "/K tree
// started with two dictionaries and not with an array".
func TestStructureTreeMerge5(t *testing.T) {
	dir := t.TempDir()
	merged := filepath.Join(dir, "PDFBOX-4417-054080-merged.pdf")

	src := loadFixture(t, "PDFBOX-4417-054080.pdf")
	counter := &elementCounter{}
	counter.walk(structureTreeRootOf(t, src).K())
	singleCnt := counter.cnt
	singleSetSize := len(counter.set)

	dst := loadFixture(t, "PDFBOX-4417-054080.pdf")
	if err := multipdf.NewPDFMergerUtility().AppendDocument(dst, src); err != nil {
		t.Fatalf("appendDocument: %v", err)
	}
	src.Close()
	if err := dst.SaveToFile(merged); err != nil {
		t.Fatal(err)
	}
	dst.Close()

	dst = loadFile(t, merged)
	checkWithNumberTree(t, dst)
	checkForPageOrphans(t, dst)

	counter = &elementCounter{}
	counter.walk(structureTreeRootOf(t, dst).K())
	if counter.cnt != singleCnt*2 {
		t.Errorf("the merged tree has %d elements, want %d", counter.cnt, singleCnt*2)
	}
	if len(counter.set) != singleSetSize*2 {
		t.Errorf("the merged tree has %d distinct elements, want %d",
			len(counter.set), singleSetSize*2)
	}
	dst.Close()
	checkStructTreeRootCount(t, merged)
}

// TestStructureTreeMergeIDTree is PDFBOX-4416, "Test merging of /IDTree", and
// PDFBOX-4009, "test merging to empty destination".
func TestStructureTreeMergeIDTree(t *testing.T) {
	dir := t.TempDir()
	merged := filepath.Join(dir, "PDFBOX-4416-IDTree-merged.pdf")

	merger := multipdf.NewPDFMergerUtility()
	src := loadFixture(t, "PDFBOX-4417-001031.pdf")
	dst := loadFixture(t, "PDFBOX-4417-054080.pdf")

	srcIDTreeMap := idTreeAsMap(t, structureTreeRootOf(t, src).IDTree())
	dstIDTreeMap := idTreeAsMap(t, structureTreeRootOf(t, dst).IDTree())
	expectedTotal := len(srcIDTreeMap) + len(dstIDTreeMap)
	if expectedTotal != 192 {
		t.Errorf("the two IDTrees hold %d entries between them, want 192", expectedTotal)
	}

	// PDFBOX-4009, test that empty dest doc still merges structure tree
	// (empty dest doc is used in command line app)
	emptyDest := pdmodel.NewPDDocument()
	if err := merger.AppendDocument(emptyDest, src); err != nil {
		t.Fatalf("appendDocument into an empty document: %v", err)
	}
	src.Close()
	src = emptyDest
	if got := structureTreeRootOf(t, src).ParentTreeNextKey(); got != 4 {
		t.Errorf("the empty destination's ParentTreeNextKey is %d, want 4", got)
	}

	if err := merger.AppendDocument(dst, src); err != nil {
		t.Fatalf("appendDocument: %v", err)
	}
	src.Close()
	if err := dst.SaveToFile(merged); err != nil {
		t.Fatal(err)
	}
	dst.Close()

	dst = loadFile(t, merged)
	checkWithNumberTree(t, dst)
	checkForPageOrphans(t, dst)
	if got := len(idTreeAsMap(t, structureTreeRootOf(t, dst).IDTree())); got != expectedTotal {
		t.Errorf("the merged IDTree holds %d entries, want %d", got, expectedTotal)
	}
	dst.Close()
	checkStructTreeRootCount(t, merged)
}

// arraysToString is Java's Arrays.toString over an array of strings, which is
// what the page label tests compare.
func arraysToString(values []string) string {
	return "[" + strings.Join(values, ", ") + "]"
}

// addThreePages adds three empty pages.
func addThreePages(doc *pdmodel.PDDocument) {
	doc.AddPage(pdmodel.NewPDPage())
	doc.AddPage(pdmodel.NewPDPage())
	doc.AddPage(pdmodel.NewPDPage())
}

// romanRange is "RO " as prefix, 3 as start and the upper case roman style,
// which the first two page label tests put at page 0 of doc1.
func romanRange() *common.PDPageLabelRange {
	pageLabelRange := common.NewPDPageLabelRange()
	pageLabelRange.SetPrefix("RO ")
	pageLabelRange.SetStart(3)
	pageLabelRange.SetStyle(common.StyleRomanUpper)
	return pageLabelRange
}

// pageLabelsOf is `getPageLabels().getLabelsByPageIndices()`, written the way
// Arrays.toString does.
func pageLabelsOf(t *testing.T, doc *pdmodel.PDDocument) string {
	t.Helper()
	pageLabels, err := doc.DocumentCatalog().PageLabels()
	if err != nil {
		t.Fatalf("getPageLabels: %v", err)
	}
	if pageLabels == nil {
		t.Fatal("the document has no page labels")
	}
	return arraysToString(pageLabels.LabelsByPageIndices())
}

// TestMergePageLabels is testMergePageLabels, PDFBOX-6277: "check that index 0
// is present despite missing page labels in destination."
func TestMergePageLabels(t *testing.T) {
	doc1 := pdmodel.NewPDDocument()
	defer doc1.Close()
	doc2 := pdmodel.NewPDDocument()
	defer doc2.Close()

	addThreePages(doc1)
	pageLabels := common.NewPDPageLabels(doc1)
	pageLabels.SetLabelItem(0, romanRange())
	pageLabelRange2 := common.NewPDPageLabelRange()
	pageLabelRange2.SetStart(1)
	pageLabelRange2.SetStyle(common.StyleDecimal)
	pageLabels.SetLabelItem(2, pageLabelRange2)
	doc1.DocumentCatalog().SetPageLabels(pageLabels)

	addThreePages(doc2)

	pdfMergerUtility := multipdf.NewPDFMergerUtility()
	if err := pdfMergerUtility.AppendDocument(doc2, doc1); err != nil {
		t.Fatalf("appendDocument: %v", err)
	}

	array := doc2.DocumentCatalog().COSObject().(*cos.Dictionary).
		GetCOSDictionary(cos.PageLabels).GetCOSArray(cos.Nums)
	if !cos.Equal(cos.IntegerZero, array.GetObject(0)) {
		t.Errorf("the first key of /Nums is %v, want 0", array.GetObject(0))
	}
	if _, isDictionary := array.GetObject(1).(*cos.Dictionary); !isDictionary {
		t.Errorf("the first value of /Nums is %T, want a dictionary", array.GetObject(1))
	}

	if got := pageLabelsOf(t, doc2); got != "[1, 2, 3, RO III, RO IV, 1]" {
		t.Errorf("the labels are %s, want [1, 2, 3, RO III, RO IV, 1]", got)
	}
}

// TestMergePageLabels2 is testMergePageLabels2: "Test that if the source
// doesn't have page labels but the destination has non decimal (here: roman),
// that the source file has default numbering instead of more roman."
func TestMergePageLabels2(t *testing.T) {
	doc1 := pdmodel.NewPDDocument()
	defer doc1.Close()
	doc2 := pdmodel.NewPDDocument()
	defer doc2.Close()

	addThreePages(doc1)
	pageLabels := common.NewPDPageLabels(doc1)
	pageLabels.SetLabelItem(0, romanRange())
	doc1.DocumentCatalog().SetPageLabels(pageLabels)

	addThreePages(doc2)

	pdfMergerUtility := multipdf.NewPDFMergerUtility()
	if err := pdfMergerUtility.AppendDocument(doc1, doc2); err != nil {
		t.Fatalf("appendDocument: %v", err)
	}

	if got := pageLabelsOf(t, doc1); got != "[RO III, RO IV, RO V, 1, 2, 3]" {
		t.Errorf("the labels are %s, want [RO III, RO IV, RO V, 1, 2, 3]", got)
	}
}

// TestMergePageLabels3 is testMergePageLabels3: "Test of page label merging
// with two minimal default ranges."
func TestMergePageLabels3(t *testing.T) {
	doc1 := pdmodel.NewPDDocument()
	defer doc1.Close()
	doc2 := pdmodel.NewPDDocument()
	defer doc2.Close()

	addThreePages(doc1)
	pageLabels1 := common.NewPDPageLabels(doc1)
	doc1.DocumentCatalog().SetPageLabels(pageLabels1)

	addThreePages(doc2)
	pageLabels2 := common.NewPDPageLabels(doc2)
	doc2.DocumentCatalog().SetPageLabels(pageLabels2)

	pdfMergerUtility := multipdf.NewPDFMergerUtility()
	if err := pdfMergerUtility.AppendDocument(doc1, doc2); err != nil {
		t.Fatalf("appendDocument: %v", err)
	}

	if got := pageLabelsOf(t, doc1); got != "[1, 2, 3, 1, 2, 3]" {
		t.Errorf("the labels are %s, want [1, 2, 3, 1, 2, 3]", got)
	}
}

// TestFileDeletion is PDFBOX-4383, "Test that file can be deleted after merge".
//
// Java holds the sources open as RandomAccessReads and deletes all three files
// at the end; Go's equivalent is that the merge closed what it opened, and the
// deletion is the assertion.
func TestFileDeletion(t *testing.T) {
	dir := t.TempDir()
	outFile := filepath.Join(dir, "PDFBOX-4383-result.pdf")
	inFile1 := filepath.Join(dir, "PDFBOX-4383-src1.pdf")
	inFile2 := filepath.Join(dir, "PDFBOX-4383-src2.pdf")

	createSimpleFile(t, inFile1)
	createSimpleFile(t, inFile2)

	out, err := os.Create(outFile)
	if err != nil {
		t.Fatal(err)
	}
	merger := multipdf.NewPDFMergerUtility()
	merger.SetDestinationStream(out)
	if merger.DestinationStream() != out {
		t.Error("getDestinationStream() is not the stream that was set")
	}
	merger.AddSourceFile(inFile1)
	merger.AddSourceFile(inFile2)
	if err := merger.MergeDocuments(); err != nil {
		t.Fatalf("mergeDocuments: %v", err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}

	doc := loadFile(t, outFile)
	if got := doc.NumberOfPages(); got != 2 {
		t.Errorf("the merged document has %d pages, want 2", got)
	}
	doc.Close()

	for _, path := range []string{inFile1, inFile2, outFile} {
		if err := os.Remove(path); err != nil {
			t.Errorf("the merge left %s open: %v", path, err)
		}
	}
}

// TestPDFBox5198_2 checks "that there is a top level Document and Parts below
// in a merge of 2 documents".
func TestPDFBox5198_2(t *testing.T) {
	checkMergedParts(t, 2, "PDFA3A-merged2.pdf")
}

// TestPDFBox5198_3 is the same for three documents.
func TestPDFBox5198_3(t *testing.T) {
	checkMergedParts(t, 3, "PDFA3A-merged3.pdf")
}

// checkMergedParts merges PDFA3A.pdf with itself the given number of times and
// checks the /Document and /Part structure of the result.
func checkMergedParts(t *testing.T, copies int, name string) {
	t.Helper()
	result := filepath.Join(t.TempDir(), name)
	merger := multipdf.NewPDFMergerUtility()
	for i := 0; i < copies; i++ {
		merger.AddSourceFile(filepath.Join(srcDir, "PDFA3A.pdf"))
	}
	merger.SetDestinationFileName(result)
	if err := merger.MergeDocuments(); err != nil {
		t.Fatalf("mergeDocuments: %v", err)
	}
	checkParts(t, result)
}

// checkParts is the Java's: "Check that there is a top level Document and Parts
// below."
func checkParts(t *testing.T, path string) {
	t.Helper()
	doc := loadFile(t, path)
	defer doc.Close()

	structureTreeRoot := structureTreeRootOf(t, doc)
	topDict, isDictionary := structureTreeRoot.K().(*cos.Dictionary)
	if !isDictionary {
		t.Fatalf("the /K entry is %T, want a dictionary", structureTreeRoot.K())
	}
	if got := topDict.GetItem(cos.S); got != cos.DocumentName {
		t.Errorf("the top element is /%v, want /Document", got)
	}
	if got := topDict.GetCOSDictionary(cos.P); got != structureTreeRoot.COSObject() {
		t.Error("the top element's /P is not the structure tree root")
	}
	kArray := topDict.GetCOSArray(cos.K)
	if kArray == nil {
		t.Fatal("the top element has no /K array")
	}
	if got := kArray.Size(); got != doc.NumberOfPages() {
		t.Fatalf("the top element has %d kids and the document has %d pages",
			got, doc.NumberOfPages())
	}
	for i := 0; i < kArray.Size(); i++ {
		dict, isDictionary := kArray.GetObject(i).(*cos.Dictionary)
		if !isDictionary {
			t.Fatalf("kid %d is %T, want a dictionary", i, kArray.GetObject(i))
		}
		if got := dict.GetItem(cos.S); got != cos.Part {
			t.Errorf("kid %d is /%v, want /Part", i, got)
		}
		if got := dict.GetCOSDictionary(cos.P); got != topDict {
			t.Errorf("kid %d's /P is not the top element", i)
		}
	}
}

// checkMergeIdentical merges two files of the corpus and answers the path of
// the result.
//
// Java renders every page of both sources and of the result and compares them
// pixel for pixel; that is `track/raster`'s. What is left is the page count,
// which is the Java's own first assertion.
func checkMergeIdentical(t *testing.T, filename1, filename2, mergeFilename string) string {
	t.Helper()
	src1 := loadFixture(t, filename1)
	src1PageCount := src1.NumberOfPages()
	src1.Close()

	src2 := loadFixture(t, filename2)
	src2PageCount := src2.NumberOfPages()
	src2.Close()

	result := filepath.Join(t.TempDir(), mergeFilename)
	merger := multipdf.NewPDFMergerUtility()
	merger.AddSourceFile(filepath.Join(srcDir, filename1))
	merger.AddSourceFile(filepath.Join(srcDir, filename2))
	merger.SetDestinationFileName(result)
	if err := merger.MergeDocuments(); err != nil {
		t.Fatalf("mergeDocuments: %v", err)
	}

	mergedDoc := loadFile(t, result)
	defer mergedDoc.Close()
	if got := mergedDoc.NumberOfPages(); got != src1PageCount+src2PageCount {
		t.Errorf("the merged document has %d pages and the two sources have %d and %d",
			got, src1PageCount, src2PageCount)
	}
	return result
}

// imageStreamsOf answers the raw, still-encoded bytes of every image XObject on
// every page of a document, in page order.
func imageStreamsOf(t *testing.T, path string) [][]byte {
	t.Helper()
	doc := loadFile(t, path)
	defer doc.Close()

	var streams [][]byte
	for page := range doc.Pages().All {
		resources := page.Resources()
		if resources == nil {
			continue
		}
		for _, name := range resources.XObjectNames() {
			xobject, err := resources.GetXObject(name)
			if err != nil {
				t.Fatalf("reading %s of %s: %v", name.Name(), path, err)
			}
			stream, isStream := xobject.COSObject().(*cos.Stream)
			if !isStream || stream.GetCOSName(cos.Subtype) != cos.Image {
				continue
			}
			reader, err := stream.CreateRawReader()
			if err != nil {
				t.Fatalf("reading %s of %s: %v", name.Name(), path, err)
			}
			var raw bytes.Buffer
			if _, err := raw.ReadFrom(reader); err != nil {
				t.Fatal(err)
			}
			streams = append(streams, raw.Bytes())
		}
	}
	return streams
}

// createSimpleFile is the Java's one-page document.
func createSimpleFile(t *testing.T, path string) {
	t.Helper()
	doc := pdmodel.NewPDDocument()
	defer doc.Close()
	doc.AddPage(pdmodel.NewPDPage())
	if err := doc.SaveToFile(path); err != nil {
		t.Fatal(err)
	}
}

// loadFixture loads a document out of the Java's input/merge corpus.
func loadFixture(t *testing.T, name string) *pdmodel.PDDocument {
	t.Helper()
	return loadFile(t, filepath.Join(srcDir, name))
}

func loadFile(t *testing.T, path string) *pdmodel.PDDocument {
	t.Helper()
	doc, err := pdfbox.LoadPDF(path)
	if err != nil {
		t.Fatalf("loading %s: %v", path, err)
	}
	return doc
}

// structureTreeRootOf is `doc.getDocumentCatalog().getStructureTreeRoot()`.
func structureTreeRootOf(t *testing.T,
	doc *pdmodel.PDDocument) *logicalstructure.PDStructureTreeRoot {
	t.Helper()
	root := doc.DocumentCatalog().StructureTreeRoot()
	if root == nil {
		t.Fatal("the document has no structure tree root")
	}
	return root
}

// idTreeAsMap is PDNameTreeNode.getTreeAsMap, which the Java test calls
// directly. A document without an ID tree answers the empty map, as
// `Collections.emptyMap()` does where the Java checks for null.
func idTreeAsMap(t *testing.T,
	idTree common.NameTreeNode[*logicalstructure.PDStructureElement],
) map[string]*logicalstructure.PDStructureElement {
	t.Helper()
	if idTree == nil {
		return map[string]*logicalstructure.PDStructureElement{}
	}
	names, err := idTree.TreeAsMap()
	if err != nil {
		t.Fatalf("getTreeAsMap: %v", err)
	}
	return names
}

// checkStructTreeRootCount asserts a merged file has exactly one structure tree
// root object.
func checkStructTreeRootCount(t *testing.T, path string) {
	t.Helper()
	doc := loadFile(t, path)
	defer doc.Close()
	objects := doc.Document().ObjectsByType(cos.StructTreeRoot)
	if len(objects) != 1 {
		t.Errorf("%s holds %d structure tree root objects, want 1", path, len(objects))
	}
}

// elementCounter is the Java's inner class of the same name: it counts the
// structure elements that carry a /Pg, and the distinct ones.
type elementCounter struct {
	cnt int
	set map[*cos.Dictionary]bool
}

func (c *elementCounter) add(dictionary *cos.Dictionary) {
	c.cnt++
	if c.set == nil {
		c.set = map[*cos.Dictionary]bool{}
	}
	c.set[dictionary] = true
}

func (c *elementCounter) walk(base cos.Base) {
	switch value := base.(type) {
	case *cos.Array:
		for i := 0; i < value.Size(); i++ {
			c.walk(value.GetObject(i))
		}
	case *cos.Dictionary:
		if value.ContainsKey(cos.Pg) {
			c.add(value)
		} else if value.ContainsKey(cos.K) {
			// at least 1 kid with dict with /Pg, /MCID and type /MCR
			// happens with confidential file from PDFBOX-6009
			if kidArray := value.GetCOSArray(cos.K); kidArray != nil {
				for i := 0; i < kidArray.Size(); i++ {
					kid, isDictionary := kidArray.GetObject(i).(*cos.Dictionary)
					if isDictionary && kid.ContainsKey(cos.Pg) && kid.ContainsKey(cos.MCID) {
						c.add(value)
						break
					}
				}
			}
		}
		if value.ContainsKey(cos.K) {
			c.walk(value.GetDictionaryObject(cos.K))
		}
	}
}

// checkForPageOrphans is the Java's: "check for orphan pages in the
// StructTreeRoot/K, StructTreeRoot/ParentTree and StructTreeRoot/IDTree trees."
//
// The /IDTree is read once and handed to every walk since PDFBOX-6273, which
// checks that the /ID of each element it meets is in it.
func checkForPageOrphans(t *testing.T, doc *pdmodel.PDDocument) {
	t.Helper()
	pageTree := doc.Pages()
	structureTreeRoot := structureTreeRootOf(t, doc)
	idTreeMap := idTreeAsMap(t, structureTreeRoot.IDTree())
	checkElement(t, pageTree, structureTreeRoot.ParentTree().COSObject(),
		structureTreeRoot.COSObject().(*cos.Dictionary), idTreeMap)
	if structureTreeRoot.K() == nil {
		t.Fatal("the structure tree root has no /K")
	}
	checkElement(t, pageTree, structureTreeRoot.K(),
		structureTreeRoot.COSObject().(*cos.Dictionary), idTreeMap)
	checkForIDTreeOrphans(t, pageTree, idTreeMap)
	checkParentTreeAgainstK(t, structureTreeRoot)
}

// checkParentTreeAgainstK checks "that elements in the /ParentTree are in the
// /K tree".
func checkParentTreeAgainstK(t *testing.T,
	structureTreeRoot *logicalstructure.PDStructureTreeRoot) {
	t.Helper()
	counter := &elementCounter{}
	counter.walk(structureTreeRoot.K())
	numberTreeAsMap, err := structureTreeRoot.ParentTree().TreeAsMap()
	if err != nil {
		t.Fatalf("getTreeAsMap: %v", err)
	}
	for key, value := range numberTreeAsMap {
		if value == nil {
			continue
		}
		array, isArray := value.COSObject().(*cos.Array)
		if !isArray {
			// can't check this COSDictionary; ElementsCounter only counts those
			// with a /Pg entry
			continue
		}
		for i := 0; i < array.Size(); i++ {
			element, isDictionary := array.GetObject(i).(*cos.Dictionary)
			if isDictionary && !counter.set[element] {
				t.Errorf("Element %d:%d from /ParentTree missing in /K ", key, i)
			}
		}
	}
}

func checkForIDTreeOrphans(t *testing.T, pageTree *pdmodel.PDPageTree,
	idTreeMap map[string]*logicalstructure.PDStructureElement) {
	t.Helper()
	for _, element := range idTreeMap {
		if element.Page() != nil {
			checkForPage(t, pageTree, element)
		}
		if len(element.Kids()) > 0 {
			checkElement(t, pageTree, element.COSObject().(*cos.Dictionary).GetDictionaryObject(cos.K),
				element.COSObject().(*cos.Dictionary), idTreeMap)
		}
	}
}

// checkForPage asserts a structure element's page is in the page tree.
func checkForPage(t *testing.T, pageTree *pdmodel.PDPageTree,
	structureElement *logicalstructure.PDStructureElement) {
	t.Helper()
	page, isPage := structureElement.Page().(*pdmodel.PDPage)
	if isPage && pageTree.IndexOf(page) == -1 {
		t.Error("Page is not in the page tree")
	}
}

// checkElement walks a structure or number tree, asserting that every page it
// names is in the page tree, and that every /ID it meets is in the /IDTree.
//
// "Each element can be an array, a dictionary or a number." The comment naming
// the four specification tables is in the Java above this method.
func checkElement(t *testing.T, pageTree *pdmodel.PDPageTree, base cos.Base,
	parentDict *cos.Dictionary, idTreeMap map[string]*logicalstructure.PDStructureElement) {
	t.Helper()
	switch value := base.(type) {
	case *cos.Array:
		for i := 0; i < value.Size(); i++ {
			checkElement(t, pageTree, value.GetObject(i), parentDict, idTreeMap)
		}
	case *cos.Dictionary:
		checkElementDictionary(t, pageTree, value, parentDict, idTreeMap)
	}
}

func checkElementDictionary(t *testing.T, pageTree *pdmodel.PDPageTree,
	kdict *cos.Dictionary, parentDict *cos.Dictionary,
	idTreeMap map[string]*logicalstructure.PDStructureElement) {
	t.Helper()
	if kdict.ContainsKey(cos.ID) {
		// PDFBOX-6273: check that /ID is in the /IDTree
		elementIdentifier := logicalstructure.NewPDStructureElementOf(kdict).ElementIdentifier()
		if elementIdentifier != "" {
			if _, found := idTreeMap[elementIdentifier]; !found {
				t.Errorf("the /ID %q of a structure element is not in the /IDTree", elementIdentifier)
			}
		}
	}
	if kdict.ContainsKey(cos.Pg) {
		checkForPage(t, pageTree, logicalstructure.NewPDStructureElementOf(kdict))
	}
	if kdict.ContainsKey(cos.K) {
		checkElement(t, pageTree, kdict.GetDictionaryObject(cos.K), kdict, idTreeMap)

		// Check that the /P entry points to the correct object
		// The port's StructureNode interface does not carry Kids, which both
		// of its implementations have; Java's abstract class does.
		node, hasKids := logicalstructure.Create(kdict).(interface{ Kids() []any })
		if hasKids {
			for _, kid := range node.Kids() {
				element, isElement := kid.(*logicalstructure.PDStructureElement)
				if !isElement {
					continue
				}
				if parent := element.Parent(); parent == nil || parent.COSObject() != cos.Base(kdict) {
					t.Error("a kid's /P does not point back at its parent")
				}
			}
		}
		return
	}

	// if we're in a number tree, check /Nums and /Kids
	if kdict.ContainsKey(cos.Kids) {
		checkElement(t, pageTree, kdict.GetDictionaryObject(cos.Kids), kdict, idTreeMap)
	} else if kdict.ContainsKey(cos.Nums) {
		checkElement(t, pageTree, kdict.GetDictionaryObject(cos.Nums), kdict, idTreeMap)
	}

	if kind := kdict.GetDictionaryObject(cos.Type); kind == cos.OBJR || kind == cos.MCR {
		if kdict.GetCOSDictionary(cos.Pg) == nil && parentDict.GetCOSDictionary(cos.Pg) == nil {
			t.Error("an /OBJR or /MCR has no /Pg and neither has its parent")
		}
	}
	if cos.MCR == kdict.GetDictionaryObject(cos.Type) {
		// MCID is mandatory in a marked-content reference dictionary
		if kdict.GetInt(cos.MCID) < 0 {
			t.Errorf("MCR without valid /MCID, parent /S: %v",
				parentDict.GetDictionaryObject(cos.S))
		}
	}

	// if we're an object reference dictionary (/OBJR), check the obj
	if kdict.ContainsKey(cos.Obj) {
		checkObjectReference(t, pageTree, kdict)
	}
}

func checkObjectReference(t *testing.T, pageTree *pdmodel.PDPageTree, kdict *cos.Dictionary) {
	t.Helper()
	obj, isDictionary := kdict.GetDictionaryObject(cos.Obj).(*cos.Dictionary)
	if !isDictionary {
		t.Fatalf("the /Obj entry is %T, want a dictionary", kdict.GetDictionaryObject(cos.Obj))
	}
	kind := obj.GetDictionaryObject(cos.Type)
	subtype := obj.GetDictionaryObject(cos.Subtype)
	if kind != cos.Annot && subtype != cos.Link {
		// TODO needs to be investigated. Specification mentions
		// "such as an XObject or an annotation"
		t.Fatalf("Other type: %v, obj: %v", kind, obj)
	}
	ann, err := annotation.CreateAnnotation(obj)
	if err != nil {
		t.Fatalf("createAnnotation: %v", err)
	}
	if link, isLink := ann.(*annotation.PDAnnotationLink); isLink {
		// PDFBOX-5928: check whether the destination of a link annotation is an orphan
		checkLinkDestination(t, pageTree, link)
	}
	// Page is on PDAnnotationBase rather than on the interface, the way
	// StructParent is.
	pager, hasPage := ann.(interface{ Page() annotation.PageLike })
	if !hasPage {
		return
	}
	page, isPage := pager.Page().(*pdmodel.PDPage)
	if isPage && pageTree.IndexOf(page) == -1 {
		t.Error("Annotation page is not in the page tree")
	}
}

func checkLinkDestination(t *testing.T, pageTree *pdmodel.PDPageTree,
	link *annotation.PDAnnotationLink) {
	t.Helper()
	dest, err := link.Destination()
	if err != nil {
		t.Fatalf("getDestination: %v", err)
	}
	if dest == nil {
		if goTo, isGoTo := link.Action().(*action.PDActionGoTo); isGoTo {
			dest, err = goTo.Destination()
			if err != nil {
				t.Fatalf("getDestination: %v", err)
			}
		}
	}
	pageDestination, isPageDestination := dest.(destination.PageDestination)
	if !isPageDestination {
		return
	}
	destPage, isPage := pageDestination.Page().(*pdmodel.PDPage)
	if isPage && pageTree.IndexOf(destPage) == -1 {
		t.Error("Annotation destination page is not in the page tree")
	}
}

// checkWithNumberTree is PDFBOX-4408: "Check that /StructParents values from
// pages and /StructParent values from annotations are found in the
// /ParentTree", expanded in 2025 to check "that all MCIDs of a page content
// stream have an entry in the ParentTree", and in 2026 (PDFBOX-6301 and
// PDFBOX-6303) "to check the StructParent entries that are now provided by
// PDMarkedContent.getStructParent()".
//
// A page without /StructParents is skipped whole, its annotations with it.
func checkWithNumberTree(t *testing.T, document *pdmodel.PDDocument) {
	t.Helper()
	documentCatalog := document.DocumentCatalog()
	structureTreeRoot := structureTreeRootOf(t, document)
	parentTree := structureTreeRoot.ParentTree()
	if structureTreeRoot.ParentTreeNextKey() == -1 {
		t.Error("the structure tree root has no /ParentTreeNextKey")
	}
	numberTreeAsMap, err := parentTree.TreeAsMap()
	if err != nil {
		t.Fatalf("getTreeAsMap: %v", err)
	}

	acroForm := form.AcroFormOfCatalog(documentCatalog)
	if acroForm != nil {
		for field := range acroForm.FieldTree().All() {
			for _, widget := range field.Widgets() {
				if key := widget.StructParent(); key >= 0 {
					if _, found := numberTreeAsMap[key]; !found {
						t.Errorf("field '%s' /StructParent %d missing in /ParentTree",
							field.FullyQualifiedName(), key)
					}
				}
			}
		}
	}

	pageTree := document.Pages()
	for page := range pageTree.All {
		pageStructParent := page.StructParents()
		pageNum := pageTree.IndexOf(page) + 1
		if pageStructParent < 0 {
			continue
		}
		if _, found := numberTreeAsMap[pageStructParent]; !found {
			t.Errorf("/StructParents %d from page %d not found in /ParentTree",
				pageStructParent, pageNum)
			continue
		}
		markedContentExtractor := text.NewPDFMarkedContentExtractor()
		if err := markedContentExtractor.ProcessPage(page); err != nil {
			t.Fatalf("processPage: %v", err)
		}
		for _, markedContent := range markedContentExtractor.MarkedContents() {
			checkMarkedContents(t, markedContent, numberTreeAsMap, pageNum,
				pageStructParent, pageTree, page)
		}
		checkAnnotationStructParents(t, page, pageNum, numberTreeAsMap)
	}
}

// checkAnnotationStructParents is the annotation half of checkWithNumberTree:
// the /StructParent of an annotation is in the /ParentTree, and the entry it
// names has an /OBJR for that annotation on that page.
func checkAnnotationStructParents(t *testing.T, page *pdmodel.PDPage, pageNum int,
	numberTreeAsMap map[int]common.COSObjectable) {
	t.Helper()
	for ann := range page.Annotations().All {
		structParent := ann.COSObject().(*cos.Dictionary).GetInt(cos.StructParent)
		if structParent < 0 {
			continue
		}
		value, found := numberTreeAsMap[structParent]
		if !found {
			t.Errorf("/StructParent %d missing in /ParentTree", structParent)
			continue
		}

		// but is it the SAME? Example of a fail:
		// https://github.com/veraPDF/veraPDF-library/issues/1630
		dictionary, isDictionary := value.COSObject().(*cos.Dictionary)
		if !isDictionary {
			t.Errorf("/StructureTree entry %d for page %d is %T, want a dictionary",
				structParent, pageNum, value.COSObject())
			continue
		}
		structureElement := logicalstructure.NewPDStructureElementOf(dictionary)
		// search kids for OBJR entry
		objectReferenceFound := false
		for _, kid := range structureElement.Kids() {
			objRef, isObjRef := kid.(*logicalstructure.PDObjectReference)
			if !isObjRef {
				continue
			}
			// Java's assertEquals on two annotations is the dictionary's
			// identity.
			if referenced := objRef.ReferencedObject(); referenced == nil ||
				referenced.COSObject() != ann.COSObject() {
				t.Errorf("/StructureTree entry %d for page %d doesn't have the expected annotation",
					structParent, pageNum)
			}
			if objRefPage := objRef.Page(); objRefPage != nil && !samePage(objRefPage, page) {
				t.Errorf("/StructureTree entry %d for page %d doesn't have the expected page",
					structParent, pageNum)
			}
			// don't break, there might be another (wrong) OBJR entry
			objectReferenceFound = true
		}
		if !objectReferenceFound {
			t.Errorf("/StructureTree entry %d for page %d doesn't have expected page and annotation",
				structParent, pageNum)
		}
	}
}

// checkMarkedContents is the marked content half of checkWithNumberTree: every
// marked content sequence with an MCID names, through the StructParent the
// extractor stored on it, a /ParentTree entry whose element claims the
// sequence back -- as an integer kid for the page's own content stream, and as
// a marked content reference for the page's or a form's.
func checkMarkedContents(t *testing.T, markedContent *markedcontent.PDMarkedContent,
	numberTreeAsMap map[int]common.COSObjectable, pageNum, pageStructParent int,
	pageTree *pdmodel.PDPageTree, page *pdmodel.PDPage) {
	t.Helper()
	for _, content := range markedContent.Contents() {
		if nestedMarkedContent, isMarkedContent := content.(*markedcontent.PDMarkedContent); isMarkedContent {
			checkMarkedContents(t, nestedMarkedContent, numberTreeAsMap, pageNum,
				pageStructParent, pageTree, page)
		}
	}
	structParent := markedContent.StructParent()
	mcid := markedContent.MCID()
	if mcid < 0 || structParent < 0 {
		return
	}

	// "For a page object or content stream containing marked-content sequences
	//  that are content items, the value shall be an array of references to
	// the parent elements of those marked-content sequences."
	obj, isValue := numberTreeAsMap[structParent].(*logicalstructure.PDParentTreeValue)
	if !isValue {
		t.Errorf("/StructParent %d of mcid %d on page %d has no usable entry in /ParentTree",
			structParent, mcid, pageNum)
		return
	}
	array, isArray := obj.COSObject().(*cos.Array)
	if !isArray {
		t.Errorf("Expected array in page %d, got %T", pageNum, obj)
		return
	}
	if mcid >= array.Size() {
		// 271158.pdf
		t.Errorf("MCID %d larger than MCID count %d for page %d in /ParentTree entry %d",
			mcid, array.Size(), pageNum, structParent)
		return
	}
	dict, isDictionary := array.GetObject(mcid).(*cos.Dictionary)
	if !isDictionary {
		// 286810.pdf
		t.Errorf("Element for MCID %d for page %d in /ParentTree entry %d is %v, not a dictionary",
			mcid, pageNum, structParent, array.GetObject(mcid))
		return
	}
	structureElement, isElement := logicalstructure.Create(dict).(*logicalstructure.PDStructureElement)
	if !isElement {
		t.Errorf("Element for MCID %d for page %d in /ParentTree entry %d is not a structure element",
			mcid, pageNum, structParent)
		return
	}
	// MCIDs are only unique per content stream. Content with the page's
	// /StructParents key is in the page content stream, anything else is in a
	// form (or similar) stream.
	isPageContent := structParent == pageStructParent
	found := false
	for _, kid := range structureElement.Kids() {
		if number, isNumber := kid.(int); isNumber {
			// an integer kid can only refer to the content stream of the page
			if isPageContent && number == mcid {
				found = true
				checkReferencedPage(t, structureElement.Page(), mcid, pageNum, pageTree, page)
				break
			}
			continue
		}
		mcr, isReference := kid.(*logicalstructure.PDMarkedContentReference)
		if !isReference {
			continue
		}
		// See "Entries in a marked-content reference dictionary":
		// no /Stm = page content stream, /Stm = form XObject or appearance stream
		//
		// COSName.STM is one the Java has had since dd41f9709 and names.go has
		// not.
		stm := mcr.Dictionary().GetCOSStream(cos.GetPDFName("Stm"))
		mcrIsPageContent := stm == nil
		if mcid == mcr.MCID() && isPageContent == mcrIsPageContent {
			found = true
			if !mcrIsPageContent {
				xobject, err := pdmodel.CreateXObject(stm, nil)
				if err != nil {
					t.Fatalf("createXObject: %v", err)
				}
				formStructParents, isForm := structParentsOfForm(xobject)
				if !isForm {
					t.Fatalf("the /Stm of an MCR is a %T, not a form", xobject)
				}
				if formStructParents != structParent {
					t.Errorf("MCR /Stm form for MCID %d on page %d has a different /StructParents",
						mcid, pageNum)
				}
			}
			actualPage := mcr.Page()
			if actualPage == nil {
				actualPage = structureElement.Page()
			}
			checkReferencedPage(t, actualPage, mcid, pageNum, pageTree, page)
			break
		}
	}
	if !found {
		kind, detail := "form", "MCR with /Stm"
		if isPageContent {
			kind, detail = "page", "integer or MCR without /Stm"
		}
		t.Errorf("page: %d, mcid: %d, expected %s content kid (%s) not found in /ParentTree entry %v for StructParent %d",
			pageNum, mcid, kind, detail, array.Get(mcid), structParent)
	}
}

// checkReferencedPage is the assertEquals(page, actualPage, ...) both of the
// kids end on: the page the structure names is the page the content is on.
func checkReferencedPage(t *testing.T, actualPage logicalstructure.PageLike, mcid, pageNum int,
	pageTree *pdmodel.PDPageTree, page *pdmodel.PDPage) {
	t.Helper()
	if samePage(actualPage, page) {
		return
	}
	actualPageNum := 0
	if actual, isPage := actualPage.(*pdmodel.PDPage); isPage {
		actualPageNum = pageTree.IndexOf(actual) + 1
	}
	t.Errorf("mcid %d of page %d references page %d", mcid, pageNum, actualPageNum)
}

// structParentsOfForm answers the /StructParents of a form XObject or a
// transparency group, which is a form in Java.
func structParentsOfForm(xobject common.COSObjectable) (int, bool) {
	switch typed := xobject.(type) {
	case *graphicsform.PDFormXObject:
		return typed.StructParents(), true
	case *graphicsform.PDTransparencyGroup:
		return typed.StructParents(), true
	}
	return 0, false
}

// samePage is PDPage.equals: two wrappers are the same page when they hold
// the same dictionary.
func samePage(left common.COSObjectable, right *pdmodel.PDPage) bool {
	if left == nil || right == nil {
		return false
	}
	return left.COSObject() == right.COSObject()
}
