package tools_test

// What OutputEncryption does that EncryptedDocumentTest does not reach.
//
// **None of these has a Java test.** The Java class has no test of its own, and
// the seven cases of EncryptedDocumentTest, which are encrypteddocument_test.go,
// reach each branch of it once. The expected values are read off OutputEncryption
// and the commands that use it, not off the port: the note each branch writes,
// when it writes it, and which documents it counts as inputs.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	pdfbox "github.com/shinguakira/pdfbox-go/go/pdfbox"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/encryption"
	"github.com/shinguakira/pdfbox-go/go/tools"
)

// The two notes of OutputEncryption.apply, as the Java builds them.
const (
	noteOwnerPassword = "Note: the output is encrypted with the given password as owner" +
		" password and without user password."
	noteRandomOwnerPassword = "Note: the output is encrypted with a random owner password," +
		" use -ownerPassword to keep the owner password of the input."
)

// TestSplitNotesTheRandomOwnerPasswordOnce is writeNote: a tool that writes
// several documents says it once, however many it applies the encryption to.
func TestSplitNotesTheRandomOwnerPasswordOnce(t *testing.T) {
	dir := t.TempDir()
	noExtraction := encryption.NewAccessPermission()
	noExtraction.SetCanExtractContent(false)
	in := createEncrypted(t, dir, "in.pdf", noExtraction, "")

	code, _, stderr := runCommand(tools.NewPDFSplit(), "-i", in, "-password", encryptedUser)
	if code != 0 {
		t.Fatalf("split exited %d (%s), want 0", code, stderr)
	}
	// the document has two pages, and is split after each of them
	for _, part := range []string{"in-1.pdf", "in-2.pdf"} {
		assertUserAccess(t, filepath.Join(dir, part), encryptedUser, noExtraction)
	}
	if got := strings.Count(stderr, noteRandomOwnerPassword); got != 1 {
		t.Errorf("stderr has the note %d times, want 1: %q", got, stderr)
	}
}

// TestSplitOpenedAsOwnerKeepsThePasswordAsOwnerPassword is the second branch of
// apply: the inputs were opened with the owner password given with -password,
// so the output gets it as owner password and no user password.
func TestSplitOpenedAsOwnerKeepsThePasswordAsOwnerPassword(t *testing.T) {
	dir := t.TempDir()
	noExtraction := encryption.NewAccessPermission()
	noExtraction.SetCanExtractContent(false)
	in := createEncrypted(t, dir, "in.pdf", noExtraction, "")

	code, _, stderr := runCommand(tools.NewPDFSplit(), "-i", in, "-password", encryptedOwner)
	if code != 0 {
		t.Fatalf("split exited %d (%s), want 0", code, stderr)
	}
	part := filepath.Join(dir, "in-1.pdf")
	// the user password is empty, and the permissions are the input's, also
	// though the input was opened with the owner password
	assertUserAccess(t, part, "", noExtraction)
	assertOwnerAccess(t, part, encryptedOwner)
	if got := strings.Count(stderr, noteOwnerPassword); got != 1 {
		t.Errorf("stderr has the note %d times, want 1: %q", got, stderr)
	}
	if strings.Contains(stderr, "random owner password") {
		t.Errorf("stderr has the note of the other branch: %q", stderr)
	}
}

// TestSplitWithBothPasswordsWritesNoNote is the first branch: the owner password
// is given, so there is nothing to tell the caller.
func TestSplitWithBothPasswordsWritesNoNote(t *testing.T) {
	dir := t.TempDir()
	noExtraction := encryption.NewAccessPermission()
	noExtraction.SetCanExtractContent(false)
	in := createEncrypted(t, dir, "in.pdf", noExtraction, "")

	code, _, stderr := runCommand(tools.NewPDFSplit(), "-i", in, "-password", encryptedUser,
		"-ownerPassword", encryptedOwner)
	if code != 0 {
		t.Fatalf("split exited %d (%s), want 0", code, stderr)
	}
	if strings.Contains(stderr, "Note:") {
		t.Errorf("stderr has a note: %q", stderr)
	}
}

// TestAnEmptyOwnerPasswordIsStillGiven is `ownerPassword != null`: an
// -ownerPassword with nothing in it opens the document with the empty string
// rather than with -password, which is not the owner password here. The first
// run leaves it out, and the second gives it empty.
func TestAnEmptyOwnerPasswordIsStillGiven(t *testing.T) {
	dir := t.TempDir()
	in := createEncrypted(t, dir, "in.pdf", encryption.NewAccessPermission(), "")

	if code, _, stderr := runCommand(tools.NewPDFSplit(), "-i", in, "-password",
		encryptedUser); code != 0 {
		t.Fatalf("split without -ownerPassword exited %d (%s), want 0", code, stderr)
	}
	if err := os.Remove(filepath.Join(dir, "in-1.pdf")); err != nil {
		t.Fatal(err)
	}

	code, _, stderr := runCommand(tools.NewPDFSplit(), "-i", in, "-password", encryptedUser,
		"-ownerPassword", "")
	if code != 4 {
		t.Errorf("split with an empty -ownerPassword exited %d (%s), want 4", code, stderr)
	}
	if !strings.Contains(stderr, "Error splitting document") {
		t.Errorf("stderr is %q, want the error of the split", stderr)
	}
	if fileExists(filepath.Join(dir, "in-1.pdf")) {
		t.Error("split with an empty -ownerPassword wrote a part")
	}
}

// TestSplitOfAnUnencryptedDocumentIsNotEncrypted is addInput ignoring a document
// that is not encrypted: no input is, so the output is not either and there is
// nothing to note, though -password was given.
func TestSplitOfAnUnencryptedDocumentIsNotEncrypted(t *testing.T) {
	dir := t.TempDir()
	in := writePages(t, filepath.Join(dir, "plain.pdf"), 2)

	code, _, stderr := runCommand(tools.NewPDFSplit(), "-i", in, "-password", encryptedUser)
	if code != 0 {
		t.Fatalf("split exited %d (%s), want 0", code, stderr)
	}
	assertNotEncrypted(t, filepath.Join(dir, "plain-1.pdf"))
	if stderr != "" {
		t.Errorf("stderr is %q, want nothing", stderr)
	}
}

// TestMergeOfAnEncryptedAndAnUnencryptedDocument is the same rule across two
// inputs: only the encrypted one counts, so the output has its permissions.
func TestMergeOfAnEncryptedAndAnUnencryptedDocument(t *testing.T) {
	dir := t.TempDir()
	noExtraction := encryption.NewAccessPermission()
	noExtraction.SetCanExtractContent(false)
	encrypted := createEncrypted(t, dir, "encrypted.pdf", noExtraction, "")
	plain := writePages(t, filepath.Join(dir, "plain.pdf"), 2)
	out := filepath.Join(dir, "out.pdf")

	code, _, stderr := runCommand(tools.NewPDFMerger(), "-i", plain, "-i", encrypted,
		"-o", out, "-password", encryptedUser)
	if code != 0 {
		t.Fatalf("merge exited %d (%s), want 0", code, stderr)
	}
	assertUserAccess(t, out, encryptedUser, noExtraction)
}

// TestDecryptWithACertificateNeedsAllPermissions is the last line of isOwner,
// which the Java comments "there is no owner password with certificates": the
// document counts as opened by its owner where nothing is withheld from it.
func TestDecryptWithACertificateNeedsAllPermissions(t *testing.T) {
	for _, name := range []string{"test1.der", "test1.pfx"} {
		if _, err := os.Stat(encryptionFixtureDir + name); err != nil {
			t.Skipf("%s is not in this repository: %v", name, err)
		}
	}
	dir := t.TempDir()

	for _, withheld := range []bool{false, true} {
		encrypted := filepath.Join(dir, "encrypted.pdf")
		args := []string{"-i", testFile2, "-o", encrypted,
			"-certFile", encryptionFixtureDir + "test1.der"}
		if withheld {
			args = append(args, "-canModify=false")
		}
		if code, _, stderr := runCommand(tools.NewEncrypt(), args...); code != 0 {
			t.Fatalf("encrypt exited %d (%s), want 0", code, stderr)
		}
		decrypted := filepath.Join(dir, "decrypted.pdf")
		os.Remove(decrypted)

		code, _, stderr := runCommand(tools.NewDecrypt(), "-i", encrypted, "-o", decrypted,
			"-keyStore", encryptionFixtureDir+"test1.pfx", "-password", "test1")
		if withheld {
			if code != 1 {
				t.Errorf("decrypt of a document that withholds a permission exited %d (%s), "+
					"want 1", code, stderr)
			}
			if want := "Error: You are only allowed to decrypt a document with the owner password."; !strings.Contains(stderr, want) {
				t.Errorf("stderr is %q, want %q", stderr, want)
			}
			if fileExists(decrypted) {
				t.Error("decrypt of a document that withholds a permission wrote the output")
			}
			continue
		}
		if code != 0 {
			t.Fatalf("decrypt exited %d (%s), want 0", code, stderr)
		}
		document, err := pdfbox.LoadPDF(decrypted)
		if err != nil {
			t.Fatalf("the output is not a PDF: %v", err)
		}
		if document.IsEncrypted() {
			t.Error("the decrypted document is still encrypted")
		}
		document.Close()
	}
}
