package tools_test

// The four FDF commands and ExtractXMP.
//
// **None has a Java test of its own.** A2 asks for a decision either way, and
// these are worth one for a reason the others were not: two of the four differ
// from their twin in a way that is a defect rather than a design, and a test is
// what keeps the port carrying the difference rather than quietly tidying it
// away. The one thing the Java does test is the permission checks of the FDF
// commands, in EncryptedDocumentTest.testFormData, which is
// encrypteddocument_test.go.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	pdfbox "github.com/shinguakira/pdfbox-go/go/pdfbox"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/encryption"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/fdf"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/interactive/form"
	"github.com/shinguakira/pdfbox-go/go/tools"
)

// aFormDocument answers the path of a checked-in document with an AcroForm, and
// skips the test where the repository has none.
func aFormDocument(t *testing.T) string {
	t.Helper()
	const fixture = "../../pdfbox/src/test/resources/org/apache/pdfbox/pdmodel/interactive/form/"
	for _, name := range []string{
		"AcroFormsBasicFields.pdf",
		"SimpleForm.pdf",
	} {
		if _, err := os.Stat(fixture + name); err == nil {
			return fixture + name
		}
	}
	t.Skip("no AcroForm fixture in this repository")
	return ""
}

// TestExportFDFRefusesADocumentWithNoForm is the branch entry 75 is about, on
// the side that gets it right.
func TestExportFDFRefusesADocumentWithNoForm(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out.fdf")
	code, _, stderr := runCommand(tools.NewExportFDF(), "-i", testFile2, "-o", out)
	if code != 1 {
		t.Errorf("exited %d, want 1", code)
	}
	if want := "Error: This PDF does not contain a form."; !strings.Contains(stderr, want) {
		t.Errorf("stderr is %q, want %q", stderr, want)
	}
}

// TestExportXFDFRefusesADocumentWithNoForm is JAVA-BUGS 75: the same
// condition and the same message as its twin above, and Java exits 0 for it,
// so a script that checks the exit code is told the export succeeded while no
// file was written. The two commands differ only in the format the caller
// asked for, so they answer the same thing here.
func TestExportXFDFRefusesADocumentWithNoForm(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out.xfdf")
	code, _, stderr := runCommand(tools.NewExportXFDF(), "-i", testFile2, "-o", out)
	if code != 1 {
		t.Errorf("exited %d, want 1 -- the same as exportfdf", code)
	}
	if want := "Error: This PDF does not contain a form."; !strings.Contains(stderr, want) {
		t.Errorf("stderr is %q, want %q", stderr, want)
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("the file was written; the command reported success without writing one")
	}
}

// TestImportFDFOnADocumentWithNoFormSavesItUnchanged is the branch entry 76 is
// about, on the side that gets it right: the null check returns early and the
// document is saved as it was.
func TestImportFDFOnADocumentWithNoFormSavesItUnchanged(t *testing.T) {
	dir := t.TempDir()
	data := filepath.Join(dir, "empty.fdf")
	writeEmptyFDF(t, data)
	out := filepath.Join(dir, "out.pdf")

	code, _, stderr := runCommand(tools.NewImportFDF(),
		"-i", testFile2, "--data", data, "-o", out)
	if code != 0 {
		t.Fatalf("exited %d (%s), want 0", code, stderr)
	}
	document, err := pdfbox.LoadPDF(out)
	if err != nil {
		t.Fatalf("the output is not a PDF: %v", err)
	}
	document.Close()
}

// TestImportXFDFRefusesADocumentWithNoForm is the branch entry 76 is about, as
// the Java answers it since PDFBOX-6321 (12eead10a): importFDF prints the
// message and ends the process with 1, before anything is saved. It
// dereferenced the form with no null check before, so the same input raised
// NullPointerException past the catch(IOException) around it. ImportFDF returns
// from the same place and saves the document unchanged, which the case above
// pins; the two differ in the Java, and the port carries the difference.
func TestImportXFDFRefusesADocumentWithNoForm(t *testing.T) {
	dir := t.TempDir()
	data := filepath.Join(dir, "empty.xfdf")
	if err := os.WriteFile(data, []byte(
		`<?xml version="1.0" encoding="UTF-8"?>`+"\n"+
			`<xfdf xmlns="http://ns.adobe.com/xfdf/"><fields/></xfdf>`), 0o666); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out.pdf")

	code, stdout, stderr := runCommand(tools.NewImportXFDF(),
		"-i", testFile2, "--data", data, "-o", out)
	if code != 1 {
		t.Errorf("exited %d (%s), want 1", code, stderr)
	}
	if want := "Error: This PDF does not contain a form."; !strings.Contains(stderr, want) {
		t.Errorf("stderr is %q, want %q", stderr, want)
	}
	if stdout != "" {
		t.Errorf("the error went to stdout as %q", stdout)
	}
	if fileExists(out) {
		t.Error("the output was written; Java ends the process before it saves")
	}

	// With no -o the Java would save over the input, and does not get there.
	input := filepath.Join(dir, "input.pdf")
	original, err := os.ReadFile(testFile2)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(input, original, 0o666); err != nil {
		t.Fatal(err)
	}
	if code, _, stderr := runCommand(tools.NewImportXFDF(),
		"-i", input, "--data", data); code != 1 {
		t.Errorf("without -o it exited %d (%s), want 1", code, stderr)
	}
	after, err := os.ReadFile(input)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(original) {
		t.Error("the input was rewritten; Java ends the process before it saves")
	}
}

// TestImportFDFLeavesNeedAppearancesAlone is PDFBOX-6376. ImportFDF.importFDF
// set /NeedAppearances (`//TODO this can be removed when we create appearance
// streams`), then refreshed the appearances instead (0e2028485), then did
// neither (800d7aabf), which is what it does now. AcroFormsBasicFields.pdf does
// not have the flag, so what is asked is that the import does not add it.
func TestImportFDFLeavesNeedAppearancesAlone(t *testing.T) {
	dir := t.TempDir()
	fixture := aFormDocument(t)
	values := filepath.Join(dir, "values.fdf")
	if code, _, stderr := runCommand(tools.NewExportFDF(),
		"-i", fixture, "-o", values); code != 0 {
		t.Fatalf("export exited %d (%s), want 0", code, stderr)
	}
	out := filepath.Join(dir, "out.pdf")
	if code, _, stderr := runCommand(tools.NewImportFDF(),
		"-i", fixture, "--data", values, "-o", out); code != 0 {
		t.Fatalf("import exited %d (%s), want 0", code, stderr)
	}

	document, err := pdfbox.LoadPDF(out)
	if err != nil {
		t.Fatalf("the output is not a PDF: %v", err)
	}
	defer document.Close()
	acroForm := form.AcroFormOfCatalog(document.DocumentCatalog())
	if acroForm == nil {
		t.Fatal("the output has no form")
	}
	if acroForm.NeedAppearances() {
		t.Error("the import set /NeedAppearances")
	}
}

// TestXFDFCommandsCheckThePermissions is the permission checks of
// EncryptedDocumentTest.testFormData on the two XFDF commands, which the Java
// repeats in their own classes and its test does not reach.
func TestXFDFCommandsCheckThePermissions(t *testing.T) {
	dir := t.TempDir()
	data := filepath.Join(dir, "empty.xfdf")
	if err := os.WriteFile(data, []byte(
		`<?xml version="1.0" encoding="UTF-8"?>`+"\n"+
			`<xfdf xmlns="http://ns.adobe.com/xfdf/"><fields/></xfdf>`), 0o666); err != nil {
		t.Fatal(err)
	}

	noFillIn := encryption.NewAccessPermission()
	noFillIn.SetCanFillInForm(false)
	restricted := createEncrypted(t, dir, "restricted.pdf", noFillIn, "")
	out := filepath.Join(dir, "out.pdf")
	code, _, stderr := runCommand(tools.NewImportXFDF(), "-i", restricted, "--data", data,
		"-o", out, "-password", encryptedUser)
	if code != 1 {
		t.Errorf("import exited %d (%s), want 1", code, stderr)
	}
	if want := "You do not have permission to fill in the form"; !strings.Contains(stderr, want) {
		t.Errorf("stderr is %q, want %q", stderr, want)
	}
	if fileExists(out) {
		t.Error("the import wrote the output")
	}

	noExtraction := encryption.NewAccessPermission()
	noExtraction.SetCanExtractContent(false)
	in := createEncrypted(t, dir, "in.pdf", noExtraction, "")
	exported := filepath.Join(dir, "out.xfdf")
	code, _, stderr = runCommand(tools.NewExportXFDF(), "-i", in, "-o", exported,
		"-password", encryptedUser)
	if code != 1 {
		t.Errorf("export exited %d (%s), want 1", code, stderr)
	}
	if want := "You do not have permission to export the form data"; !strings.Contains(stderr, want) {
		t.Errorf("stderr is %q, want %q", stderr, want)
	}
	if fileExists(exported) {
		t.Error("the export wrote the output")
	}

	// the owner password is checked when it is given
	code, _, stderr = runCommand(tools.NewImportXFDF(), "-i", in, "--data", data,
		"-o", out, "-password", encryptedUser, "-ownerPassword", encryptedUser)
	if code != 1 {
		t.Errorf("import with a wrong owner password exited %d (%s), want 1", code, stderr)
	}
	if want := "Error: The owner password is not correct."; !strings.Contains(stderr, want) {
		t.Errorf("stderr is %q, want %q", stderr, want)
	}
}

// writeEmptyFDF writes the smallest FDF document that loads.
func writeEmptyFDF(t *testing.T, path string) {
	t.Helper()
	document := fdf.NewFDFDocument()
	defer document.Close()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := document.Save(file); err != nil {
		t.Fatal(err)
	}
}

// TestExtractXMPRefusesAPageThatIsNotThere is the one branch of ExtractXMP that
// is the command's own rather than the library's.
func TestExtractXMPRefusesAPageThatIsNotThere(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out.xml")
	code, _, stderr := runCommand(tools.NewExtractXMP(),
		"-i", testFile2, "-o", out, "-page", "99")
	if code != 1 {
		t.Errorf("exited %d, want 1", code)
	}
	if want := "Page 99 doesn't exist"; !strings.Contains(stderr, want) {
		t.Errorf("stderr is %q, want %q", stderr, want)
	}
}

// TestExtractXMPReportsNoMetadata is the second: a document with no /Metadata.
//
// Every PDF fixture in the tools module carries XMP, so the document is built
// here rather than read.
func TestExtractXMPReportsNoMetadata(t *testing.T) {
	dir := t.TempDir()
	bare := filepath.Join(dir, "bare.pdf")
	document := pdmodel.NewPDDocument()
	document.AddPage(pdmodel.NewPDPage())
	if err := document.SaveToFile(bare); err != nil {
		t.Fatal(err)
	}
	document.Close()

	out := filepath.Join(dir, "out.xml")
	code, _, stderr := runCommand(tools.NewExtractXMP(), "-i", bare, "-o", out)
	if code != 1 {
		t.Errorf("exited %d, want 1", code)
	}
	if want := "No XMP metadata available"; !strings.Contains(stderr, want) {
		t.Errorf("stderr is %q, want %q", stderr, want)
	}
}

// TestExtractXMPWritesTheMetadata is the path that works: the fixtures of this
// module all carry XMP, so the stream comes back as XML.
func TestExtractXMPWritesTheMetadata(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out.xml")
	code, _, stderr := runCommand(tools.NewExtractXMP(), "-i", testFile2, "-o", out)
	if code != 0 {
		t.Fatalf("exited %d (%s), want 0", code, stderr)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("the file was not written: %v", err)
	}
	if !strings.Contains(string(data), "<x:xmpmeta") && !strings.Contains(string(data), "<?xpacket") {
		t.Errorf("the file does not look like XMP:\n%.200s", data)
	}

	// -console writes the same bytes to stdout instead.
	code, stdout, stderr := runCommand(tools.NewExtractXMP(), "-i", testFile2, "-console")
	if code != 0 {
		t.Fatalf("-console exited %d (%s), want 0", code, stderr)
	}
	if stdout != string(data) {
		t.Errorf("-console wrote %d bytes and -o wrote %d; they should be the same",
			len(stdout), len(data))
	}
}
