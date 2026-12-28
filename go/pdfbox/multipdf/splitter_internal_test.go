package multipdf

// Ported from
// pdfbox/src/test/java/org/apache/pdfbox/multipdf/SplitterTest.java, the case
// testSplitClosesCreatedDocumentsOnFailure. The Java test overrides the
// protected createNewDocument(); the port reaches it through the field
// Splitter.createNewDocument, which only this package can set, so the test is
// in the package.

import (
	"errors"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel"
)

// TestSplitClosesCreatedDocumentsOnFailure is
// testSplitClosesCreatedDocumentsOnFailure: "All documents created so far must
// be closed when splitting fails, and the original exception must reach the
// caller."
func TestSplitClosesCreatedDocumentsOnFailure(t *testing.T) {
	var created []*pdmodel.PDDocument
	splitter := NewSplitter()
	splitter.createNewDocument = func() (*pdmodel.PDDocument, error) {
		if len(created) == 2 {
			return nil, errors.New("simulated failure")
		}
		newDocument, err := splitter.CreateNewDocument()
		if err != nil {
			return nil, err
		}
		created = append(created, newDocument)
		return newDocument, nil
	}
	source := pdmodel.NewPDDocument()
	defer source.Close()
	for i := 0; i < 3; i++ {
		source.AddPage(pdmodel.NewPDPage())
	}
	_, err := splitter.Split(source)
	if err == nil || err.Error() != "simulated failure" {
		t.Errorf("Split failed with %v, want \"simulated failure\"", err)
	}
	if len(created) != 2 {
		t.Fatalf("%d documents were created, want 2", len(created))
	}
	for i, newDocument := range created {
		if !newDocument.Document().IsClosed() {
			t.Errorf("created document %d is not closed", i)
		}
	}
}

// TestSplitClosesCreatedDocumentsOnPanic is the same with an unchecked
// exception, which Java's finally block also runs for: the documents created so
// far are closed, and the panic reaches the caller.
func TestSplitClosesCreatedDocumentsOnPanic(t *testing.T) {
	var created []*pdmodel.PDDocument
	splitter := NewSplitter()
	splitter.createNewDocument = func() (*pdmodel.PDDocument, error) {
		if len(created) == 2 {
			panic("simulated failure")
		}
		newDocument, err := splitter.CreateNewDocument()
		if err != nil {
			return nil, err
		}
		created = append(created, newDocument)
		return newDocument, nil
	}
	source := pdmodel.NewPDDocument()
	defer source.Close()
	for i := 0; i < 3; i++ {
		source.AddPage(pdmodel.NewPDPage())
	}
	thrown := func() (value any) {
		defer func() { value = recover() }()
		_, _ = splitter.Split(source)
		return nil
	}()
	if thrown != "simulated failure" {
		t.Errorf("Split panicked with %v, want \"simulated failure\"", thrown)
	}
	if len(created) != 2 {
		t.Fatalf("%d documents were created, want 2", len(created))
	}
	for i, newDocument := range created {
		if !newDocument.Document().IsClosed() {
			t.Errorf("created document %d is not closed", i)
		}
	}
}
