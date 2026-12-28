package tools

// This is the main program that will take a list of pdf documents and merge
// them, saving the result in a new document.
//
// Port of org.apache.pdfbox.tools.PDFMerger.

import (
	"flag"
	"fmt"

	pdfbox "github.com/shinguakira/pdfbox-go/go/pdfbox"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/multipdf"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel"
)

// PDFMerger merges multiple PDF documents into one.
type PDFMerger struct {
	streams
	mixinStandardHelpOptions

	password      string
	ownerPassword optionalString
	infiles       repeatedFiles
	outfile       string
}

var _ Command = (*PDFMerger)(nil)

// NewPDFMerger returns the command.
func NewPDFMerger() *PDFMerger { return &PDFMerger{} }

// Name is @Command(name = "merge").
func (m *PDFMerger) Name() string { return "merge" }

// Header is @Command(header = ...).
func (m *PDFMerger) Header() string { return "Merges multiple PDF documents into one" }

// Flags declares -password, -ownerPassword, and -i and -o, which are required.
func (m *PDFMerger) Flags(set *flag.FlagSet) {
	set.StringVar(&m.password, "password", "", "the password to decrypt the documents.")
	set.Var(&m.ownerPassword, "ownerPassword",
		"the owner password of the documents, which the output keeps as owner password.")
	set.Var(&m.infiles, "i", "the PDF files to merge.")
	set.Var(&m.infiles, "input", "the PDF files to merge.")
	set.StringVar(&m.outfile, "o", "", "the merged PDF file.")
	set.StringVar(&m.outfile, "output", "", "the merged PDF file.")
}

// validate is `required = true` on both options.
func (m *PDFMerger) validate(set *flag.FlagSet) error {
	if err := requireSet(set, "--input=<infile>", "i", "input"); err != nil {
		return err
	}
	return requireSet(set, "--output=<outfile>", "o", "output")
}

// Call merges the documents.
func (m *PDFMerger) Call() int {
	merger := multipdf.NewPDFMergerUtility()
	encryption := newOutputEncryption(m.password, &m.ownerPassword)

	code, err := m.merge(merger, encryption)
	if err != nil {
		m.printlnErr(fmt.Sprintf("Error merging documents [%T]: %v", err, err))
		return 4
	}
	return code
}

// merge is the body of Java's try-with-resources, and answers the exit code of
// the two refusals that end it with 1.
//
// Java builds the destination with a memory-only stream cache. The port's
// PDDocument has no such parameter and is always memory-backed.
func (m *PDFMerger) merge(merger *multipdf.PDFMergerUtility,
	encryption *outputEncryption) (int, error) {
	destination := pdmodel.NewPDDocument()
	defer destination.Close()

	for _, infile := range m.infiles {
		if code, err := m.appendInput(merger, encryption, destination, infile); err != nil ||
			code != ExitOK {
			return code, err
		}
	}
	if err := encryption.apply(destination, m.err()); err != nil {
		return 0, err
	}
	if err := destination.SaveToFile(m.outfile); err != nil {
		return 0, err
	}
	return ExitOK, nil
}

// appendInput is the body of the loop, whose resource is the source: it is
// closed as soon as its pages are in the destination.
func (m *PDFMerger) appendInput(merger *multipdf.PDFMergerUtility, encryption *outputEncryption,
	destination *pdmodel.PDDocument, infile string) (int, error) {
	source, err := pdfbox.LoadPDFWithPassword(infile, m.ownerPassword.orElse(m.password))
	if err != nil {
		return 0, err
	}
	defer source.Close()

	if m.ownerPassword.given() {
		owner, err := isOwner(source)
		if err != nil {
			return 0, err
		}
		if !owner {
			m.printlnErr("Error: The owner password is not correct for " + infile)
			return 1, nil
		}
	}
	if !source.CurrentAccessPermission().CanAssembleDocument() {
		m.printlnErr("You do not have permission to merge " + infile)
		return 1, nil
	}
	if err := encryption.addInput(source); err != nil {
		return 0, err
	}
	if err := merger.AppendDocument(destination, source); err != nil {
		return 0, err
	}
	return ExitOK, nil
}
