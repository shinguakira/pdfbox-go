package tools

// The four commands that move AcroForm data in and out of a document.
//
// Port of org.apache.pdfbox.tools.ExportFDF, ImportFDF, ExportXFDF and
// ImportXFDF, which are four small classes with one shape between them.

import (
	"errors"
	"flag"
	"os"

	pdfbox "github.com/shinguakira/pdfbox-go/go/pdfbox"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/fdf"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/interactive/form"
)

// ExportFDF is the `export:fdf` command.
type ExportFDF struct {
	streams
	mixinStandardHelpOptions

	password string
	infile   string
	outfile  string
}

var _ Command = (*ExportFDF)(nil)

// NewExportFDF returns the command.
func NewExportFDF() *ExportFDF { return &ExportFDF{} }

// Name is @Command(name = "export:fdf").
func (e *ExportFDF) Name() string { return "export:fdf" }

// Header is @Command(header = ...).
func (e *ExportFDF) Header() string { return "Exports AcroForm form data to FDF" }

// Flags declares -password, -i and -o, the last two of which Java marks
// required.
func (e *ExportFDF) Flags(set *flag.FlagSet) {
	set.StringVar(&e.password, "password", "", "the password to decrypt the document.")
	set.StringVar(&e.infile, "i", "", "the PDF file to export")
	set.StringVar(&e.infile, "input", "", "the PDF file to export")
	set.StringVar(&e.outfile, "o", "", "the FDF data file")
	set.StringVar(&e.outfile, "output", "", "the FDF data file")
}

func (e *ExportFDF) validate(set *flag.FlagSet) error {
	if err := requireSet(set, "--input=<infile>", "i", "input"); err != nil {
		return err
	}
	return requireSet(set, "--output=<outfile>", "o", "output")
}

// Call exports the form data.
func (e *ExportFDF) Call() int {
	return exportForm(&e.streams, e.password, e.infile, &e.outfile, ".fdf", "FDF",
		func(document *fdf.FDFDocument, out *os.File) error { return document.Save(out) })
}

// ExportXFDF is the `export:xfdf` command.
type ExportXFDF struct {
	streams
	mixinStandardHelpOptions

	password string
	infile   string
	outfile  string
}

var _ Command = (*ExportXFDF)(nil)

// NewExportXFDF returns the command.
func NewExportXFDF() *ExportXFDF { return &ExportXFDF{} }

// Name is @Command(name = "export:xfdf").
func (e *ExportXFDF) Name() string { return "export:xfdf" }

// Header is @Command(header = ...).
func (e *ExportXFDF) Header() string { return "Exports AcroForm form data to XFDF" }

// Flags declares -password, -i and -o.
func (e *ExportXFDF) Flags(set *flag.FlagSet) {
	set.StringVar(&e.password, "password", "", "the password to decrypt the document.")
	set.StringVar(&e.infile, "i", "", "the PDF file to export")
	set.StringVar(&e.infile, "input", "", "the PDF file to export")
	set.StringVar(&e.outfile, "o", "", "the XFDF data file")
	set.StringVar(&e.outfile, "output", "", "the XFDF data file")
}

func (e *ExportXFDF) validate(set *flag.FlagSet) error {
	if err := requireSet(set, "--input=<infile>", "i", "input"); err != nil {
		return err
	}
	return requireSet(set, "--output=<outfile>", "o", "output")
}

// Call exports the form data as XFDF.
func (e *ExportXFDF) Call() int {
	return exportForm(&e.streams, e.password, e.infile, &e.outfile, ".xfdf", "XFDF",
		func(document *fdf.FDFDocument, out *os.File) error { return document.SaveXFDF(out) })
}

// exportForm is the body ExportFDF and ExportXFDF share.
func exportForm(s *streams, password, infile string, outfile *string, extension, what string,
	save func(*fdf.FDFDocument, *os.File) error) int {
	document, err := pdfbox.LoadPDFWithPassword(infile, password)
	if err != nil {
		s.printlnErr("Error exporting " + what + " data: " + err.Error())
		return 4
	}
	defer document.Close()

	// PDFBOX-6395: the form data is content of the document, and a document that
	// does not let it be extracted does not let it be exported.
	if !document.CurrentAccessPermission().CanExtractContent() {
		s.printlnErr("You do not have permission to export the form data")
		return 1
	}

	acroForm := form.AcroFormOfCatalog(document.DocumentCatalog())
	if acroForm == nil {
		s.printlnErr("Error: This PDF does not contain a form.")
		// ExportXFDF answers 1 here in the Java since PDFBOX-6321. It fell out of
		// this branch before and reached the `return 0` at the end of the
		// method, so it reported the error and exited successfully without
		// writing a file; ExportFDF, which is the same class twice over,
		// answered 1.
		return 1
	}

	if *outfile == "" {
		*outfile = removeExtension(absolutePath(infile)) + extension
	}

	exported, err := form.ExportFDFDocument(acroForm)
	if err != nil {
		s.printlnErr("Error exporting " + what + " data: " + err.Error())
		return 4
	}
	defer exported.Close()

	out, err := os.Create(*outfile)
	if err != nil {
		s.printlnErr("Error exporting " + what + " data: " + err.Error())
		return 4
	}
	if err := save(exported, out); err != nil {
		out.Close()
		s.printlnErr("Error exporting " + what + " data: " + err.Error())
		return 4
	}
	if err := out.Close(); err != nil {
		s.printlnErr("Error exporting " + what + " data: " + err.Error())
		return 4
	}
	return ExitOK
}

// ImportFDF is the `import:fdf` command.
type ImportFDF struct {
	streams
	mixinStandardHelpOptions

	password      string
	ownerPassword optionalString
	infile        string
	outfile       string
	fdffile       string
}

var _ Command = (*ImportFDF)(nil)

// NewImportFDF returns the command.
func NewImportFDF() *ImportFDF { return &ImportFDF{} }

// Name is @Command(name = "import:fdf").
func (i *ImportFDF) Name() string { return "import:fdf" }

// Header is @Command(header = ...).
func (i *ImportFDF) Header() string { return "Imports AcroForm form data from FDF" }

// Flags declares -password, -ownerPassword, -i, -o and --data.
func (i *ImportFDF) Flags(set *flag.FlagSet) {
	set.StringVar(&i.password, "password", "", "the password to decrypt the document.")
	set.Var(&i.ownerPassword, "ownerPassword",
		"the owner password of the document, which the output keeps as owner password.")
	set.StringVar(&i.infile, "i", "", "the PDF file to import to")
	set.StringVar(&i.infile, "input", "", "the PDF file to import to")
	set.StringVar(&i.outfile, "o", "",
		"the PDF file to save to. If omitted the original file will be used")
	set.StringVar(&i.outfile, "output", "",
		"the PDF file to save to. If omitted the original file will be used")
	// Java declares only the long name for this one.
	set.StringVar(&i.fdffile, "data", "", "the FDF data file to import from")
}

func (i *ImportFDF) validate(set *flag.FlagSet) error {
	if err := requireSet(set, "--input=<infile>", "i", "input"); err != nil {
		return err
	}
	return requireSet(set, "--data=<fdffile>", "data")
}

// ImportFDFInto imports the FDF document into the PDF document.
//
// Port of the public importFDF(PDDocument, FDFDocument).
//
// It does not set /NeedAppearances, and nothing refreshes the appearances
// either. It did set the flag, with a note that it could go once appearance
// streams were created, until PDFBOX-6376 replaced it with a refresh
// (0e2028485) and then took the refresh out as well (800d7aabf). A document
// with no form is left as it is, which is where it differs from ImportXFDF's.
func (i *ImportFDF) ImportFDFInto(pdfDocument *pdmodel.PDDocument,
	fdfDocument *fdf.FDFDocument) error {
	acroForm := form.AcroFormOfCatalog(pdfDocument.DocumentCatalog())
	if acroForm == nil {
		return nil
	}
	acroForm.SetCacheFields(true)
	return form.ImportFDFDocument(acroForm, fdfDocument)
}

// Call imports the form data.
func (i *ImportFDF) Call() int {
	return importForm(&i.streams, "FDF", importArguments{
		password:      i.password,
		ownerPassword: &i.ownerPassword,
		infile:        i.infile,
		outfile:       i.outfile,
		datafile:      i.fdffile,
	}, pdfbox.LoadFDF, i.ImportFDFInto)
}

// ImportXFDF is the `import:xfdf` command.
type ImportXFDF struct {
	streams
	mixinStandardHelpOptions

	password      string
	ownerPassword optionalString
	infile        string
	outfile       string
	xfdffile      string
}

var _ Command = (*ImportXFDF)(nil)

// NewImportXFDF returns the command.
func NewImportXFDF() *ImportXFDF { return &ImportXFDF{} }

// Name is @Command(name = "import:xfdf").
func (i *ImportXFDF) Name() string { return "import:xfdf" }

// Header is @Command(header = ...).
func (i *ImportXFDF) Header() string { return "Imports AcroForm form data from XFDF" }

// Flags declares -password, -ownerPassword, -i, -o and --data.
func (i *ImportXFDF) Flags(set *flag.FlagSet) {
	set.StringVar(&i.password, "password", "", "the password to decrypt the document.")
	set.Var(&i.ownerPassword, "ownerPassword",
		"the owner password of the document, which the output keeps as owner password.")
	set.StringVar(&i.infile, "i", "", "the PDF file to import to")
	set.StringVar(&i.infile, "input", "", "the PDF file to import to")
	set.StringVar(&i.outfile, "o", "",
		"the PDF file to save to. If omitted the original file will be used")
	set.StringVar(&i.outfile, "output", "",
		"the PDF file to save to. If omitted the original file will be used")
	set.StringVar(&i.xfdffile, "data", "", "the XFDF data file to import from")
}

func (i *ImportXFDF) validate(set *flag.FlagSet) error {
	if err := requireSet(set, "--input=<infile>", "i", "input"); err != nil {
		return err
	}
	return requireSet(set, "--data=<xfdffile>", "data")
}

// errNoForm is what ImportXFDF.ImportFDFInto answers for a document with no
// form, after it has printed why. Java ends the process there with
// System.exit(1); a function cannot, and Call turns this back into the exit
// code, so that nothing is saved.
var errNoForm = errors.New("tools: the PDF does not contain a form")

// ImportFDFInto imports the FDF document into the PDF document.
//
// Port of ImportXFDF's own importFDF(PDDocument, FDFDocument).
//
// It differs from its twin's in one thing: since PDFBOX-6321 it prints "Error:
// This PDF does not contain a form." and calls System.exit(1) for a document
// with no form, where its twin returns and the document is saved unchanged. It
// dereferenced the form with no null check before, so it raised
// NullPointerException past the catch(IOException) around it. Here it prints
// the same message and answers errNoForm, which ends the command with the same
// exit code and without saving.
func (i *ImportXFDF) ImportFDFInto(pdfDocument *pdmodel.PDDocument,
	fdfDocument *fdf.FDFDocument) error {
	acroForm := form.AcroFormOfCatalog(pdfDocument.DocumentCatalog())
	if acroForm == nil {
		i.printlnErr("Error: This PDF does not contain a form.")
		return errNoForm
	}
	acroForm.SetCacheFields(true)
	return form.ImportFDFDocument(acroForm, fdfDocument)
}

// Call imports the form data.
func (i *ImportXFDF) Call() int {
	return importForm(&i.streams, "XFDF", importArguments{
		password:      i.password,
		ownerPassword: &i.ownerPassword,
		infile:        i.infile,
		outfile:       i.outfile,
		datafile:      i.xfdffile,
	}, pdfbox.LoadXFDF, i.ImportFDFInto)
}

// importArguments is what ImportFDF and ImportXFDF hand the body they share:
// the options the two have in common.
type importArguments struct {
	password      string
	ownerPassword *optionalString
	infile        string
	outfile       string
	datafile      string
}

// importForm is the body ImportFDF and ImportXFDF share.
func importForm(s *streams, what string, in importArguments,
	loadData func(string) (*fdf.FDFDocument, error),
	importInto func(*pdmodel.PDDocument, *fdf.FDFDocument) error) int {
	document, err := pdfbox.LoadPDFWithPassword(in.infile, in.ownerPassword.orElse(in.password))
	if err != nil {
		s.printlnErr("Error importing " + what + " data: " + err.Error())
		return 4
	}
	defer document.Close()

	data, err := loadData(in.datafile)
	if err != nil {
		s.printlnErr("Error importing " + what + " data: " + err.Error())
		return 4
	}
	defer data.Close()

	if in.ownerPassword.given() {
		owner, err := isOwner(document)
		if err != nil {
			s.printlnErr("Error importing " + what + " data: " + err.Error())
			return 4
		}
		if !owner {
			s.printlnErr("Error: The owner password is not correct.")
			return 1
		}
	}
	if !document.CurrentAccessPermission().CanFillInForm() {
		s.printlnErr("You do not have permission to fill in the form")
		return 1
	}
	encryption := newOutputEncryption(in.password, in.ownerPassword)
	if err := encryption.addInput(document); err != nil {
		s.printlnErr("Error importing " + what + " data: " + err.Error())
		return 4
	}
	if err := importInto(document, data); err != nil {
		if errors.Is(err, errNoForm) {
			return 1
		}
		s.printlnErr("Error importing " + what + " data: " + err.Error())
		return 4
	}

	outfile := in.outfile
	if outfile == "" {
		outfile = in.infile
	}

	if err := encryption.apply(document, s.err()); err != nil {
		s.printlnErr("Error importing " + what + " data: " + err.Error())
		return 4
	}
	if err := document.SaveToFile(outfile); err != nil {
		s.printlnErr("Error importing " + what + " data: " + err.Error())
		return 4
	}
	return ExitOK
}
