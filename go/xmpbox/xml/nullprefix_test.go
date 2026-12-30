package xml_test

// What the serializer does with a property whose element had no prefix.
//
// Not a port of a Java test. DomXmpParserTest.testPDFBox5835 only parses
// PDFBOX-5835, and DeserializationTest.testEmptyPrefix pins what is written back
// by its digest alone; this reads the same output as text. See
// migration/JAVA-BUGS.md 59 and the track's section in migration/STATUS.md.

import (
	"strings"
	"testing"
)

// TestSerializingAnUnprefixedProperty writes back the packet PDFBOX-5835 is
// about, whose pdfaExtension properties are written without a prefix.
//
// Java's serializeFields read `field.getPrefix().isEmpty()` on a prefix that is
// null for such a property, and raised NullPointerException, so the packet could
// not be written at all. PDFBOX-6381 (47de90fee) creates the element in its own
// namespace instead, and the output carries that namespace as a default
// declaration on it. The port writes the same: its prefix is the empty string
// where Java's is null.
func TestSerializingAnUnprefixedProperty(t *testing.T) {
	metadata := parseFixture(t, "org/apache/xmpbox/xml/PDFBOX-5835.xml")
	written := string(serialized(t, metadata))

	for _, want := range []string{
		`<schemas xmlns="http://www.aiim.org/pdfa/ns/extension/">`,
		`<schema xmlns="http://www.aiim.org/pdfa/ns/schema#">Some Schema</schema>`,
	} {
		if !strings.Contains(written, want) {
			t.Errorf("serialized packet does not hold %q:\n%s", want, written)
		}
	}
	// The prefixed properties of the same packet are unaffected.
	if !strings.Contains(written, "<pdfaid:part>3</pdfaid:part>") {
		t.Errorf("serialized packet does not hold the pdfaid:part property:\n%s", written)
	}
}
