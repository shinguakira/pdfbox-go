package tools_test

// How the command-line tools handle encrypted documents.
//
// Port of org.apache.pdfbox.tools.EncryptedDocumentTest, which PDFBOX-6395
// (afe361414) added with the same change that gave the tools `-password`,
// `-ownerPassword` and the permission checks. The seven cases are the Java's,
// in its order, with its values. Java collects what the tools write to
// System.err in one buffer for the whole case; here each run answers its own
// stderr, which says the same where the Java reads it and says more where it
// does not.
//
// One case adds an assertion the Java does not make, marked where it is: the
// Java cannot tell the check it is about from a second reason for the same exit
// code, and the message is what tells them apart.

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	pdfbox "github.com/shinguakira/pdfbox-go/go/pdfbox"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/encryption"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/font"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/text"
	"github.com/shinguakira/pdfbox-go/go/tools"
)

const (
	encryptedOwner = "owner"
	encryptedUser  = "user"
)

// TestDecryptNeedsOwnerPassword is testDecryptNeedsOwnerPassword.
func TestDecryptNeedsOwnerPassword(t *testing.T) {
	dir := t.TempDir()
	// all permissions are granted, but that doesn't replace the owner password
	in := createEncrypted(t, dir, "all.pdf", encryption.NewAccessPermission(), "")
	out := filepath.Join(dir, "out.pdf")
	code, _, stderr := runCommand(tools.NewDecrypt(), "-i", in, "-o", out,
		"-password", encryptedUser)
	if code != 1 {
		t.Errorf("decrypt with the user password exited %d (%s), want 1", code, stderr)
	}
	if fileExists(out) {
		t.Error("decrypt with the user password wrote the output")
	}

	code, _, stderr = runCommand(tools.NewDecrypt(), "-i", in, "-o", out,
		"-password", encryptedOwner)
	if code != 0 {
		t.Fatalf("decrypt with the owner password exited %d (%s), want 0", code, stderr)
	}
	assertNotEncrypted(t, out)
}

// TestDecodeAndDecompressNeedOwnerPassword is
// testDecodeAndDecompressNeedOwnerPassword.
func TestDecodeAndDecompressNeedOwnerPassword(t *testing.T) {
	dir := t.TempDir()
	in := createEncrypted(t, dir, "all.pdf", encryption.NewAccessPermission(), "")
	out := filepath.Join(dir, "out.pdf")
	if code, _, stderr := runCommand(tools.NewWriteDecodedDoc(), "-password", encryptedUser,
		in, out); code != 4 {
		t.Errorf("decode with the user password exited %d (%s), want 4", code, stderr)
	}
	if fileExists(out) {
		t.Error("decode with the user password wrote the output")
	}
	if code, _, stderr := runCommand(tools.NewDecompressObjectstreams(), "-i", in, "-o", out,
		"-password", encryptedUser); code != 1 {
		t.Errorf("decompress with the user password exited %d (%s), want 1", code, stderr)
	}
	if fileExists(out) {
		t.Error("decompress with the user password wrote the output")
	}

	if code, _, stderr := runCommand(tools.NewWriteDecodedDoc(), "-password", encryptedOwner,
		in, out); code != 0 {
		t.Fatalf("decode with the owner password exited %d (%s), want 0", code, stderr)
	}
	assertNotEncrypted(t, out)
	if code, _, stderr := runCommand(tools.NewDecompressObjectstreams(), "-i", in, "-o", out,
		"-password", encryptedOwner); code != 0 {
		t.Fatalf("decompress with the owner password exited %d (%s), want 0", code, stderr)
	}
	assertNotEncrypted(t, out)
}

// TestSplit is testSplit.
func TestSplit(t *testing.T) {
	dir := t.TempDir()
	noAssembly := encryption.NewAccessPermission()
	noAssembly.SetCanAssembleDocument(false)
	restricted := createEncrypted(t, dir, "restricted.pdf", noAssembly, "")
	if code, _, stderr := runCommand(tools.NewPDFSplit(), "-i", restricted,
		"-password", encryptedUser); code != 1 {
		t.Errorf("split without the permission to assemble exited %d (%s), want 1", code, stderr)
	}
	if fileExists(filepath.Join(dir, "restricted-1.pdf")) {
		t.Error("split without the permission to assemble wrote a part")
	}

	noExtraction := encryption.NewAccessPermission()
	noExtraction.SetCanExtractContent(false)
	in := createEncrypted(t, dir, "in.pdf", noExtraction, "")

	// the user password keeps the encryption, with a random owner password
	code, _, stderr := runCommand(tools.NewPDFSplit(), "-i", in, "-password", encryptedUser)
	if code != 0 {
		t.Fatalf("split with the user password exited %d (%s), want 0", code, stderr)
	}
	if !strings.Contains(stderr, "random owner password") {
		t.Errorf("stderr is %q, want the note about the random owner password", stderr)
	}
	part := filepath.Join(dir, "in-1.pdf")
	assertUserAccess(t, part, encryptedUser, noExtraction)
	opened, err := pdfbox.LoadPDFWithPassword(part, encryptedOwner)
	if err == nil {
		opened.Close()
	}
	var invalid *encryption.InvalidPasswordError
	if !errors.As(err, &invalid) {
		t.Errorf("opening the part with the owner password gave %v, want InvalidPasswordException",
			err)
	}

	// the owner password is kept if given
	if code, _, stderr := runCommand(tools.NewPDFSplit(), "-i", in, "-password", encryptedUser,
		"-ownerPassword", encryptedOwner); code != 0 {
		t.Fatalf("split with both passwords exited %d (%s), want 0", code, stderr)
	}
	assertUserAccess(t, part, encryptedUser, noExtraction)
	assertOwnerAccess(t, part, encryptedOwner)

	// a wrong owner password is refused
	if err := os.Remove(part); err != nil {
		t.Fatal(err)
	}
	code, _, stderr = runCommand(tools.NewPDFSplit(), "-i", in, "-password", encryptedUser,
		"-ownerPassword", encryptedUser)
	if code != 1 {
		t.Errorf("split with a wrong owner password exited %d (%s), want 1", code, stderr)
	}
	if fileExists(part) {
		t.Error("split with a wrong owner password wrote a part")
	}
}

// TestMerge is testMerge.
func TestMerge(t *testing.T) {
	dir := t.TempDir()
	noExtraction := encryption.NewAccessPermission()
	noExtraction.SetCanExtractContent(false)
	noModification := encryption.NewAccessPermission()
	noModification.SetCanModify(false)
	in1 := createEncrypted(t, dir, "in1.pdf", noExtraction, "")
	in2 := createEncrypted(t, dir, "in2.pdf", noModification, "")
	out := filepath.Join(dir, "out.pdf")

	// the output only grants what both inputs grant
	if code, _, stderr := runCommand(tools.NewPDFMerger(), "-i", in1, "-i", in2, "-o", out,
		"-password", encryptedUser); code != 0 {
		t.Fatalf("merge exited %d (%s), want 0", code, stderr)
	}
	expected := encryption.NewAccessPermission()
	expected.SetCanExtractContent(false)
	expected.SetCanModify(false)
	assertUserAccess(t, out, encryptedUser, expected)
	merged, err := pdfbox.LoadPDFWithPassword(out, encryptedUser)
	if err != nil {
		t.Fatal(err)
	}
	if got := merged.NumberOfPages(); got != 4 {
		t.Errorf("the merged document has %d pages, want 4", got)
	}
	merged.Close()

	noAssembly := encryption.NewAccessPermission()
	noAssembly.SetCanAssembleDocument(false)
	restricted := createEncrypted(t, dir, "restricted.pdf", noAssembly, "")
	if err := os.Remove(out); err != nil {
		t.Fatal(err)
	}
	if code, _, stderr := runCommand(tools.NewPDFMerger(), "-i", in1, "-i", restricted,
		"-o", out, "-password", encryptedUser); code != 1 {
		t.Errorf("merge with a document that cannot be assembled exited %d (%s), want 1",
			code, stderr)
	}
	if fileExists(out) {
		t.Error("merge with a document that cannot be assembled wrote the output")
	}
}

// TestOverlay is testOverlay.
func TestOverlay(t *testing.T) {
	dir := t.TempDir()
	noModification := encryption.NewAccessPermission()
	noModification.SetCanModify(false)
	restricted := createEncrypted(t, dir, "restricted.pdf", noModification, "")
	overlay := createEncrypted(t, dir, "overlay.pdf", encryption.NewAccessPermission(),
		"Overlay text")
	out := filepath.Join(dir, "out.pdf")
	if code, _, stderr := runCommand(tools.NewOverlayPDF(), "-i", restricted, "-default",
		overlay, "-o", out, "-password", encryptedUser); code != 1 {
		t.Errorf("overlay of a document that cannot be modified exited %d (%s), want 1",
			code, stderr)
	}
	if fileExists(out) {
		t.Error("overlay of a document that cannot be modified wrote the output")
	}

	noPrinting := encryption.NewAccessPermission()
	noPrinting.SetCanPrint(false)
	in := createEncrypted(t, dir, "in.pdf", noPrinting, "")
	if code, _, stderr := runCommand(tools.NewOverlayPDF(), "-i", in, "-default",
		overlay, "-o", out, "-password", encryptedUser); code != 0 {
		t.Fatalf("overlay exited %d (%s), want 0", code, stderr)
	}
	assertUserAccess(t, out, encryptedUser, noPrinting)
	result, err := pdfbox.LoadPDFWithPassword(out, encryptedUser)
	if err != nil {
		t.Fatal(err)
	}
	got, err := text.NewPDFTextStripper().GetText(result)
	result.Close()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "Overlay text") {
		t.Errorf("the overlaid document's text is %q, want it to contain %q", got, "Overlay text")
	}

	noExtraction := encryption.NewAccessPermission()
	noExtraction.SetCanExtractContent(false)
	restrictedOverlay := createEncrypted(t, dir, "restrictedOverlay.pdf", noExtraction, "")
	if err := os.Remove(out); err != nil {
		t.Fatal(err)
	}
	if code, _, stderr := runCommand(tools.NewOverlayPDF(), "-i", in, "-default",
		restrictedOverlay, "-o", out, "-password", encryptedUser); code != 1 {
		t.Errorf("overlay with an overlay that cannot be extracted exited %d (%s), want 1",
			code, stderr)
	}
	if fileExists(out) {
		t.Error("overlay with an overlay that cannot be extracted wrote the output")
	}
}

// TestFormData is testFormData.
func TestFormData(t *testing.T) {
	dir := t.TempDir()
	data := filepath.Join(dir, "data.fdf")
	writeEmptyFDF(t, data)
	out := filepath.Join(dir, "out.pdf")

	noFillIn := encryption.NewAccessPermission()
	noFillIn.SetCanFillInForm(false)
	restricted := createEncrypted(t, dir, "restricted.pdf", noFillIn, "")
	code, _, stderr := runCommand(tools.NewImportFDF(), "-i", restricted, "--data", data,
		"-o", out, "-password", encryptedUser)
	if code != 1 {
		t.Errorf("import without the permission to fill in exited %d (%s), want 1", code, stderr)
	}
	if fileExists(out) {
		t.Error("import without the permission to fill in wrote the output")
	}

	noExtraction := encryption.NewAccessPermission()
	noExtraction.SetCanExtractContent(false)
	in := createEncrypted(t, dir, "in.pdf", noExtraction, "")
	if code, _, stderr := runCommand(tools.NewImportFDF(), "-i", in, "--data", data,
		"-o", out, "-password", encryptedUser); code != 0 {
		t.Fatalf("import exited %d (%s), want 0", code, stderr)
	}
	assertUserAccess(t, out, encryptedUser, noExtraction)

	exported := filepath.Join(dir, "out.fdf")
	code, _, stderr = runCommand(tools.NewExportFDF(), "-i", in, "-o", exported,
		"-password", encryptedUser)
	if code != 1 {
		t.Errorf("export without the permission to extract exited %d (%s), want 1", code, stderr)
	}
	// Not in the Java: `in` has no form either, which is a second reason for
	// the exit code 1, so the message says which check it was.
	if want := "You do not have permission to export the form data"; !strings.Contains(stderr, want) {
		t.Errorf("stderr is %q, want %q", stderr, want)
	}
	if fileExists(exported) {
		t.Error("export without the permission to extract wrote the output")
	}
}

// TestRender is testRender.
func TestRender(t *testing.T) {
	dir := t.TempDir()
	noExtraction := encryption.NewAccessPermission()
	noExtraction.SetCanExtractContent(false)
	in := createEncrypted(t, dir, "in.pdf", noExtraction, "")
	code, _, stderr := runCommand(tools.NewPDFToImage(), "-i", in, "-password", encryptedUser)
	if code != 1 {
		t.Errorf("render without the permission to extract exited %d (%s), want 1", code, stderr)
	}
	if fileExists(filepath.Join(dir, "in-1.jpg")) {
		t.Error("render without the permission to extract wrote an image")
	}
}

// createEncrypted writes a document of two blank pages, with text on the first
// where there is any, encrypted with the owner and the user password and the
// given permission. It is both overloads of the Java method, the empty text
// being its null.
func createEncrypted(t *testing.T, dir, name string, permission *encryption.AccessPermission,
	pageText string) string {
	t.Helper()
	file := filepath.Join(dir, name)
	doc := pdmodel.NewPDDocument()
	defer doc.Close()
	doc.AddPage(pdmodel.NewPDPage())
	doc.AddPage(pdmodel.NewPDPage())
	if pageText != "" {
		contentStream, err := pdmodel.NewPDPageContentStream(doc, doc.Page(0))
		if err != nil {
			t.Fatal(err)
		}
		for _, step := range []func() error{
			contentStream.BeginText,
			func() error { return contentStream.SetFont(standard14(t, font.Helvetica), 12) },
			func() error { return contentStream.NewLineAtOffset(100, 700) },
			func() error { return contentStream.ShowText(pageText) },
			contentStream.EndText,
			contentStream.Close,
		} {
			if err := step(); err != nil {
				t.Fatal(err)
			}
		}
	}
	policy := encryption.NewStandardProtectionPolicy(encryptedOwner, encryptedUser, permission)
	if err := policy.SetEncryptionKeyLength(256); err != nil {
		t.Fatal(err)
	}
	if err := doc.Protect(policy); err != nil {
		t.Fatal(err)
	}
	if err := doc.SaveToFile(file); err != nil {
		t.Fatal(err)
	}
	return file
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func assertNotEncrypted(t *testing.T, file string) {
	t.Helper()
	doc, err := pdfbox.LoadPDF(file)
	if err != nil {
		t.Fatalf("loading %s: %v", file, err)
	}
	defer doc.Close()
	if doc.IsEncrypted() {
		t.Errorf("%s is encrypted", filepath.Base(file))
	}
}

func assertUserAccess(t *testing.T, file, password string,
	expected *encryption.AccessPermission) {
	t.Helper()
	doc, err := pdfbox.LoadPDFWithPassword(file, password)
	if err != nil {
		t.Fatalf("loading %s: %v", file, err)
	}
	defer doc.Close()
	if !doc.IsEncrypted() {
		t.Errorf("%s is not encrypted", filepath.Base(file))
		return
	}
	ap := doc.CurrentAccessPermission()
	if !ap.IsReadOnly() {
		t.Errorf("%s: opened with the owner password", filepath.Base(file))
	}
	if got, want := ap.PermissionBytes(), expected.PermissionBytes(); got != want {
		t.Errorf("%s has the permission bytes %d, want %d", filepath.Base(file), got, want)
	}
}

func assertOwnerAccess(t *testing.T, file, password string) {
	t.Helper()
	doc, err := pdfbox.LoadPDFWithPassword(file, password)
	if err != nil {
		t.Fatalf("loading %s: %v", file, err)
	}
	defer doc.Close()
	if !doc.IsEncrypted() {
		t.Errorf("%s is not encrypted", filepath.Base(file))
		return
	}
	if doc.CurrentAccessPermission().IsReadOnly() {
		t.Errorf("%s: not opened with the owner password", filepath.Base(file))
	}
}
