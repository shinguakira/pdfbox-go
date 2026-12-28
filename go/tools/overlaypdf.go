package tools

// Adds an overlay to an existing PDF document.
//
// Port of org.apache.pdfbox.tools.OverlayPDF. "Based on code contributed by
// Balazs Jerk."

import (
	"flag"
	"fmt"
	"sort"
	"strconv"
	"strings"

	pdfbox "github.com/shinguakira/pdfbox-go/go/pdfbox"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/multipdf"
	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel"
)

// OverlayPDF adds an overlay to a PDF document.
type OverlayPDF struct {
	streams
	mixinStandardHelpOptions

	oddPageOverlay          string
	evenPageOverlay         string
	firstPageOverlay        string
	lastPageOverlay         string
	useAllPages             string
	adjustRotation          bool
	specificPageOverlayFile pageOverlays
	defaultOverlay          string
	position                string
	password                string
	ownerPassword           optionalString
	infile                  string
	outfile                 string
}

var _ Command = (*OverlayPDF)(nil)

// NewOverlayPDF returns the command with its one non-zero default.
func NewOverlayPDF() *OverlayPDF {
	return &OverlayPDF{
		position:                "BACKGROUND",
		specificPageOverlayFile: pageOverlays{},
	}
}

// Name is @Command(name = "overlay").
func (o *OverlayPDF) Name() string { return "overlay" }

// Header is @Command(header = ...).
func (o *OverlayPDF) Header() string { return "Adds an overlay to a PDF document" }

// Flags declares the thirteen options.
func (o *OverlayPDF) Flags(set *flag.FlagSet) {
	set.StringVar(&o.oddPageOverlay, "odd", "", "overlay file used for odd pages")
	set.StringVar(&o.evenPageOverlay, "even", "", "overlay file used for even pages")
	set.StringVar(&o.firstPageOverlay, "first", "", "overlay file used for the first page")
	set.StringVar(&o.lastPageOverlay, "last", "", "overlay file used for the last page")
	set.StringVar(&o.useAllPages, "useAllPages", "",
		"overlay file used for overlay, all pages are used by simply repeating them")
	set.BoolVar(&o.adjustRotation, "adjustRotation", false,
		"adjust rotation for rotated source pages (applies only if default overlay file is used)")
	set.Var(&o.specificPageOverlayFile, "page",
		"overlay file used for the given page number, may occur more than once")
	set.StringVar(&o.defaultOverlay, "default", "", "the default overlay file")
	set.StringVar(&o.position, "position", "BACKGROUND",
		"where to put the overlay file: FOREGROUND or BACKGROUND (default: BACKGROUND)")
	set.StringVar(&o.password, "password", "", "the password to decrypt the documents.")
	set.Var(&o.ownerPassword, "ownerPassword",
		"the owner password of the documents, which the output keeps as owner password.")
	set.StringVar(&o.infile, "i", "", "the PDF input file")
	set.StringVar(&o.infile, "input", "", "the PDF input file")
	set.StringVar(&o.outfile, "o", "", "the PDF output file")
	set.StringVar(&o.outfile, "output", "", "the PDF output file")
}

// validate is `required = true` on the input and the output, and picocli's
// conversion of the -position value to the enum.
func (o *OverlayPDF) validate(set *flag.FlagSet) error {
	if err := requireSet(set, "--input=<infile>", "i", "input"); err != nil {
		return err
	}
	if err := requireSet(set, "--output=<outfile>", "o", "output"); err != nil {
		return err
	}
	if _, err := overlayPosition(o.position); err != nil {
		return err
	}
	return nil
}

// overlayInput is one document the command opened, and the file it came from.
type overlayInput struct {
	document *pdmodel.PDDocument
	file     string
}

// Call overlays the document and writes out the result.
func (o *OverlayPDF) Call() (retcode int) {
	overlayer := multipdf.NewOverlay()
	position, err := overlayPosition(o.position)
	if err != nil {
		o.reportOverlayError(err)
		return 4
	}
	overlayer.SetOverlayPosition(position)
	overlayer.SetAdjustRotation(o.adjustRotation)

	encryption := newOutputEncryption(o.password, &o.ownerPassword)
	// the input document comes first, the overlay documents follow
	var documents []overlayInput
	// Java's finally, which runs whether the try ends by a return or by an
	// exception: a panic is the exception here, and it goes on to the caller
	// after the documents are closed.
	defer func() {
		// close the input files AFTER saving the resulting file as some
		// streams are shared among the input and the output files
		for _, each := range documents {
			if err := each.document.Close(); err != nil {
				o.reportOverlayError(err)
				// Java sets its retcode here, and a return inside the try has chosen
				// its value already: only a run that got to the end answers it.
				if retcode == ExitOK {
					retcode = 4
				}
			}
		}
	}()
	return o.overlay(overlayer, encryption, &documents)
}

// overlay is the body of Java's try, and answers its exit code: 1 for the
// refusals, and 4 for a failure, after the message.
func (o *OverlayPDF) overlay(overlayer *multipdf.Overlay, encryption *outputEncryption,
	documents *[]overlayInput) int {
	input, err := o.loadPDF(o.infile, documents)
	if err != nil {
		return o.failed(err)
	}
	overlayer.SetInputPDF(input)
	for _, each := range []struct {
		file string
		set  func(*pdmodel.PDDocument)
	}{
		{o.firstPageOverlay, overlayer.SetFirstPageOverlayPDF},
		{o.lastPageOverlay, overlayer.SetLastPageOverlayPDF},
		{o.oddPageOverlay, overlayer.SetOddPageOverlayPDF},
		{o.evenPageOverlay, overlayer.SetEvenPageOverlayPDF},
		{o.useAllPages, overlayer.SetAllPagesOverlayPDF},
		{o.defaultOverlay, overlayer.SetDefaultOverlayPDF},
	} {
		if each.file == "" {
			continue
		}
		document, err := o.loadPDF(each.file, documents)
		if err != nil {
			return o.failed(err)
		}
		each.set(document)
	}

	// A file named for several pages is opened once. Java walks a HashMap, which
	// holds small page numbers in ascending order, and so does this.
	specificPageOverlays := map[int]*pdmodel.PDDocument{}
	specificPageDocuments := map[string]*pdmodel.PDDocument{}
	pages := make([]int, 0, len(o.specificPageOverlayFile))
	for page := range o.specificPageOverlayFile {
		pages = append(pages, page)
	}
	sort.Ints(pages)
	for _, page := range pages {
		file := o.specificPageOverlayFile[page]
		document := specificPageDocuments[file]
		if document == nil {
			document, err = o.loadPDF(file, documents)
			if err != nil {
				return o.failed(err)
			}
			specificPageDocuments[file] = document
		}
		specificPageOverlays[page] = document
	}

	for _, each := range *documents {
		if o.ownerPassword.given() {
			owner, err := isOwner(each.document)
			if err != nil {
				return o.failed(err)
			}
			if !owner {
				o.printlnErr("Error: The owner password is not correct for " + each.file)
				return 1
			}
		}
		permission := each.document.CurrentAccessPermission()
		if each.document == input && !permission.CanModify() {
			o.printlnErr("You do not have permission to modify " + each.file)
			return 1
		}
		if each.document != input && !permission.CanExtractContent() {
			o.printlnErr("You do not have permission to use " + each.file + " as overlay")
			return 1
		}
		if err := encryption.addInput(each.document); err != nil {
			return o.failed(err)
		}
	}

	result, err := overlayer.OverlayDocuments(specificPageOverlays)
	if err != nil {
		return o.failed(err)
	}
	if err := encryption.apply(result, o.err()); err != nil {
		return o.failed(err)
	}
	if err := result.SaveToFile(o.outfile); err != nil {
		return o.failed(err)
	}
	return ExitOK
}

// loadPDF opens a file with the owner password where there is one, and notes it
// among the documents the command has to close.
func (o *OverlayPDF) loadPDF(file string, documents *[]overlayInput) (*pdmodel.PDDocument, error) {
	document, err := pdfbox.LoadPDFWithPassword(file, o.ownerPassword.orElse(o.password))
	if err != nil {
		return nil, err
	}
	*documents = append(*documents, overlayInput{document: document, file: file})
	return document, nil
}

// failed is the catch(IOException) of Java's try.
func (o *OverlayPDF) failed(err error) int {
	o.reportOverlayError(err)
	return 4
}

// reportOverlayError is Java's two identical catch blocks.
func (o *OverlayPDF) reportOverlayError(err error) {
	o.printlnErr(fmt.Sprintf("Error adding overlay(s) to PDF [%T]: %v", err, err))
}

// overlayPosition is picocli's conversion of the -position value to the enum,
// which fails the command where the name is not one of the two.
func overlayPosition(name string) (multipdf.Position, error) {
	switch strings.ToUpper(name) {
	case "BACKGROUND":
		return multipdf.Background, nil
	case "FOREGROUND":
		return multipdf.Foreground, nil
	}
	return multipdf.Background, fmt.Errorf(
		"Invalid value for option '-position': expected one of [FOREGROUND, BACKGROUND] "+
			"but was '%s'", name)
}

// pageOverlays is the `Map<Integer, String>` of -page, which picocli fills from
// repeated `-page=<number>=<file>` arguments.
type pageOverlays map[int]string

func (p *pageOverlays) String() string {
	var pairs []string
	for page, file := range *p {
		pairs = append(pairs, strconv.Itoa(page)+"="+file)
	}
	return strings.Join(pairs, ",")
}

func (p *pageOverlays) Set(value string) error {
	page, file, found := strings.Cut(value, "=")
	if !found {
		return fmt.Errorf("expected <pageNumber>=<file> but was '%s'", value)
	}
	number, err := strconv.Atoi(page)
	if err != nil {
		return fmt.Errorf("expected <pageNumber>=<file> but was '%s'", value)
	}
	if *p == nil {
		*p = pageOverlays{}
	}
	(*p)[number] = file
	return nil
}
