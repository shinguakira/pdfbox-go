package xml_test

// Port of org.apache.xmpbox.parser.DeserializationTest.
//
// Java gives the parser tests a package of their own; the port keeps them with
// the parser they exercise, because Go has no split between a class's package
// and its test's.

import (
	"bytes"
	"crypto/sha256"
	"math/big"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/shinguakira/pdfbox-go/go/xmpbox"
	xmpxml "github.com/shinguakira/pdfbox-go/go/xmpbox/xml"
	"github.com/shinguakira/pdfbox-go/go/xmpbox/xmptype"
)

// TestMain fixes the zone every date in this package is read and written in.
//
// Port of DeserializationTest's @BeforeAll, which sets the default TimeZone to
// UTC because date values would otherwise differ depending on test location,
// and of the @Isolated and @ResourceLock(TIME_ZONE) that keep it from clashing
// with the rest of the suite. Go's default zone is time.Local, and a Go test
// binary runs one package's tests in one process, so setting it here covers the
// package the way @BeforeAll covers the class.
func TestMain(m *testing.M) {
	defaultTZ := time.Local
	time.Local = time.UTC
	code := m.Run()
	time.Local = defaultTZ
	os.Exit(code)
}

// checkTransform writes the metadata out, checks the digest of what was
// written, and reads it back to check the schema count.
//
// Port of DeserializationTest.checkTransform. Java normalizes CRLF to LF before
// hashing, because its transformer writes the platform's line separator; the
// port always writes LF, so the digests are over the same bytes.
//
// Java reads the packet back with the test's own xdb, which a case may have set
// to lenient first. checkTransformWith takes that parser; checkTransform is for
// the cases that leave it as it was made.
func checkTransform(t *testing.T, metadata *xmpbox.XMPMetadata, expected string,
	expectedSchemaCount int) {
	t.Helper()
	checkTransformWith(t, xmpxml.NewDomXmpParser(), metadata, expected, expectedSchemaCount)
}

// checkTransformWith is checkTransform with the parser that reads the packet
// back.
func checkTransformWith(t *testing.T, xdb *xmpxml.DomXmpParser, metadata *xmpbox.XMPMetadata,
	expected string, expectedSchemaCount int) {
	t.Helper()
	var baos bytes.Buffer
	noError(t, "Serialize", xmpxml.NewXmpSerializer().Serialize(metadata, &baos, true))
	replaced := strings.ReplaceAll(baos.String(), "\r\n", "\n")
	digest := sha256.Sum256([]byte(replaced))
	result := new(big.Int).SetBytes(digest[:]).String()
	if result != expected {
		t.Errorf("digest = %s, want %s\noutput:\n%s", result, expected, replaced)
	}
	xmp, err := xdb.ParseBytes(baos.Bytes())
	noError(t, "parse", err)
	if got := len(xmp.AllSchemas()); got != expectedSchemaCount {
		t.Errorf("AllSchemas() held %d schemas, want %d", got, expectedSchemaCount)
	}
}

// parseFixture reads one of the Java test resources as a packet.
func parseFixture(t *testing.T, name string) *xmpbox.XMPMetadata {
	t.Helper()
	xmp, err := xmpxml.NewDomXmpParser().ParseBytes(readFixture(t, name))
	noError(t, "parse", err)
	return xmp
}

// fixtureErrorType reads one of the Java test resources and answers the kind of
// problem it is refused with.
func fixtureErrorType(t *testing.T, name string) xmpxml.ErrorType {
	t.Helper()
	_, err := xmpxml.NewDomXmpParser().ParseBytes(readFixture(t, name))
	if err == nil {
		t.Fatalf("parse of %s reported nothing, want a failure", name)
	}
	parsing, isParsing := err.(*xmpxml.XmpParsingError)
	if !isParsing {
		t.Fatalf("parse of %s = %T, want a parsing error", name, err)
	}
	return parsing.ErrorType
}

func TestStructuredRecursive(t *testing.T) {
	// not valid XMP according to the PDFLib free XMP validator
	metadata := parseFixture(t, "org/apache/xmpbox/parser/structured_recursive.xml")
	checkTransform(t, metadata,
		"90038777076745717257890054206348011916357471547890540999606661372415263196664",
		len(metadata.AllSchemas()))
}

func TestEmptyLi(t *testing.T) {
	metadata := parseFixture(t, "org/apache/xmpbox/parser/empty_list.xml")
	checkTransform(t, metadata,
		"111688626783540452923240282608150534731245537122280154732403312483295219710775",
		len(metadata.AllSchemas()))
}

func TestEmptyLi2(t *testing.T) {
	metadata := parseFixture(t, "validxmp/emptyli.xml")
	dc := metadata.DublinCoreSchema()
	if dc == nil {
		t.Fatal("DublinCoreSchema() = nil")
	}
	dc.CreatorsProperty()
	checkTransform(t, metadata,
		"39450703080437563739186076111811684356424147071014681699119272065568305393521",
		len(metadata.AllSchemas()))
}

func TestGetTitle(t *testing.T) {
	metadata := parseFixture(t, "validxmp/emptyli.xml")
	dc := metadata.DublinCoreSchema()
	if dc == nil {
		t.Fatal("DublinCoreSchema() = nil")
	}
	// Java passes null for the language, which the port spells as the empty
	// string.
	s, err := dc.TitleOfLanguage("")
	noError(t, "TitleOfLanguage", err)
	equal(t, "Title", s, "title value")
}

func TestAltBagSeq(t *testing.T) {
	metadata := parseFixture(t, "org/apache/xmpbox/parser/AltBagSeqTest.xml")
	checkTransform(t, metadata,
		"89123270336154452745819041017446278583816329940574853160909598044560152910018",
		len(metadata.AllSchemas()))
}

func TestIsartorStyleWithThumbs(t *testing.T) {
	metadata := parseFixture(t, "org/apache/xmpbox/parser/ThumbisartorStyle.xml")

	// <xmpMM:DocumentID>
	mm := metadata.XMPMediaManagementSchema()
	if mm == nil {
		t.Fatal("XMPMediaManagementSchema() = nil")
	}
	equal(t, "DocumentID()", mm.DocumentID(), "uuid:09C78666-2F91-3A9C-92AF-3691A6D594F7")

	// <xmp:CreateDate> <xmp:ModifyDate> <xmp:MetadataDate>
	basic := metadata.XMPBasicSchema()
	if basic == nil {
		t.Fatal("XMPBasicSchema() = nil")
	}
	want, err := xmpbox.ToCalendar("2008-01-18T16:59:54+01:00")
	noError(t, "ToCalendar", err)
	for _, dates := range []struct {
		what string
		read func() (time.Time, bool)
	}{
		{"CreateDate()", basic.CreateDate},
		{"ModifyDate()", basic.ModifyDate},
		{"MetadataDate()", basic.MetadataDate},
	} {
		got, held := dates.read()
		if !held || !got.Equal(want) {
			t.Errorf("%s = %v, %v, want %v", dates.what, got, held, want)
		}
	}

	// THUMBNAILS TEST
	thumbs, err := basic.ThumbnailsProperty()
	noError(t, "ThumbnailsProperty", err)
	if len(thumbs) != 2 {
		t.Fatalf("ThumbnailsProperty() held %d thumbnails, want 2", len(thumbs))
	}
	for i, thumb := range thumbs {
		height, held := thumb.Height()
		if !held || height != 162 {
			t.Errorf("thumbs[%d].Height() = %v, %v, want 162", i, height, held)
		}
		width, held := thumb.Width()
		if !held || width != 216 {
			t.Errorf("thumbs[%d].Width() = %v, %v, want 216", i, width, held)
		}
		equal(t, "Format()", thumb.Format(), "JPEG")
		equal(t, "Image()", thumb.Image(), "/9j/4AAQSkZJRgABAgEASABIAAD")
	}

	// Check the extension schema (also serves as example on how to retrieve)
	acmeMailSchema := metadata.Schema("http://www.acme.com/ns/email/1/")
	if acmeMailSchema == nil {
		t.Fatal("Schema(acme) = nil")
	}
	deliveryDate, isDate := acmeMailSchema.Base().Property("Delivery-Date").(*xmptype.DateType)
	if !isDate {
		t.Fatalf("Delivery-Date = %T, want a date",
			acmeMailSchema.Base().Property("Delivery-Date"))
	}
	equal(t, "Delivery-Date", deliveryDate.StringValue(), "2007-11-09T09:55:36+01:00")

	dst, isDefined := acmeMailSchema.Base().Property("From").(*xmptype.DefinedStructuredType)
	if !isDefined {
		t.Fatalf("From = %T, want a defined structured type",
			acmeMailSchema.Base().Property("From"))
	}
	equal(t, "name", propertyString(t, "name", dst.Property("name")),
		"[name=TextType:John Doe]")
	equal(t, "mailto", propertyString(t, "mailto", dst.Property("mailto")),
		"[mailto=TextType:john@acme.com]")

	checkTransform(t, metadata,
		"81895246961328143278751715248459898677570078916121147283379244662609192010754",
		len(metadata.AllSchemas()))
}

func TestWithNoXPacketStart(t *testing.T) {
	equal(t, "ErrorType", fixtureErrorType(t, "invalidxmp/noxpacket.xml"),
		xmpxml.XpacketBadStart)
}

func TestWithNoXPacketEnd(t *testing.T) {
	equal(t, "ErrorType", fixtureErrorType(t, "invalidxmp/noxpacketend.xml"),
		xmpxml.XpacketBadEnd)
}

func TestWithNoRDFElement(t *testing.T) {
	equal(t, "ErrorType", fixtureErrorType(t, "invalidxmp/noroot.xml"), xmpxml.Format)
}

func TestWithTwoRDFElement(t *testing.T) {
	equal(t, "ErrorType", fixtureErrorType(t, "invalidxmp/tworoot.xml"), xmpxml.Format)
}

func TestWithInvalidRDFElementPrefix(t *testing.T) {
	equal(t, "ErrorType", fixtureErrorType(t, "invalidxmp/invalidroot2.xml"), xmpxml.Format)
}

func TestWithRDFRootAsText(t *testing.T) {
	equal(t, "ErrorType", fixtureErrorType(t, "invalidxmp/invalidroot.xml"), xmpxml.Format)
}

func TestUndefinedSchema(t *testing.T) {
	equal(t, "ErrorType", fixtureErrorType(t, "invalidxmp/undefinedschema.xml"),
		xmpxml.NoSchema)
}

func TestUndefinedPropertyWithDefinedSchema(t *testing.T) {
	equal(t, "ErrorType",
		fixtureErrorType(t, "invalidxmp/undefinedpropertyindefinedschema.xml"),
		xmpxml.NoType)
}

func TestUndefinedStructuredWithDefinedSchema(t *testing.T) {
	equal(t, "ErrorType",
		fixtureErrorType(t, "invalidxmp/undefinedstructuredindefinedschema.xml"),
		xmpxml.NoValueType)
}

func TestRdfAboutFound(t *testing.T) {
	metadata := parseFixture(t, "validxmp/emptyli.xml")
	for _, xmpSchema := range metadata.AllSchemas() {
		if xmpSchema.Base().AboutAttribute() == nil {
			t.Errorf("%s has no rdf:about attribute", xmpSchema.Namespace())
		}
	}
}

func TestWithAttributesAsProperties(t *testing.T) {
	metadata := parseFixture(t, "validxmp/attr_as_props.xml")

	pdf := metadata.AdobePDFSchema()
	if pdf == nil {
		t.Fatal("AdobePDFSchema() = nil")
	}
	equal(t, "Producer()", pdf.Producer(), "GPL Ghostscript 8.64")

	dc := metadata.DublinCoreSchema()
	if dc == nil {
		t.Fatal("DublinCoreSchema() = nil")
	}
	equal(t, "Format()", dc.Format(), "application/pdf")

	basic := metadata.XMPBasicSchema()
	if basic == nil {
		t.Fatal("XMPBasicSchema() = nil")
	}
	if _, held := basic.CreateDate(); !held {
		t.Error("CreateDate() held nothing, want a date")
	}

	pdfaid := metadata.PDFAIdentificationSchema()
	if pdfaid == nil {
		t.Fatal("PDFAIdentificationSchema() = nil")
	}
	equal(t, "Conformance()", pdfaid.Conformance(), "B")
	part, held := pdfaid.Part()
	if !held || part != 1 {
		t.Errorf("Part() = %v, %v, want 1", part, held)
	}

	mm := metadata.XMPMediaManagementSchema()
	if mm == nil {
		t.Fatal("XMPMediaManagementSchema() = nil")
	}
	equal(t, "DocumentID()", mm.DocumentID(), "e7127190-445c-11ea-0000-b3bc74086807")

	checkTransform(t, metadata,
		"27499224985683016678197540524065114038595582230834506941950503218519476041225",
		len(metadata.AllSchemas()))
}

// TestSpaceTextValues checks values with spaces at the start or the end, which
// must not be trimmed.
func TestSpaceTextValues(t *testing.T) {
	metadata := parseFixture(t, "validxmp/only_space_fields.xmp")

	// check producer
	pdf := metadata.AdobePDFSchema()
	if pdf == nil {
		t.Fatal("AdobePDFSchema() = nil")
	}
	equal(t, "Producer()", pdf.Producer(), " ")

	// check creator tool
	basic := metadata.XMPBasicSchema()
	if basic == nil {
		t.Fatal("XMPBasicSchema() = nil")
	}
	equal(t, "CreatorTool()", basic.CreatorTool(), "Canon ")

	checkTransform(t, metadata,
		"9220923061800113567693538810355030344095407871190202111473587642358933618073",
		len(metadata.AllSchemas()))
}

func TestMetadataParsing(t *testing.T) {
	metadata := xmpbox.CreateXMPMetadata()
	dc, err := metadata.CreateAndAddDublinCoreSchema()
	noError(t, "CreateAndAddDublinCoreSchema", err)
	noError(t, "SetCoverage", dc.SetCoverage("coverage"))
	noError(t, "AddContributor", dc.AddContributor("contributor1"))
	noError(t, "AddContributor", dc.AddContributor("contributor2"))
	noError(t, "AddDescription", dc.AddDescription("x-default", "Description"))

	pdf, err := metadata.CreateAndAddAdobePDFSchema()
	noError(t, "CreateAndAddAdobePDFSchema", err)
	noError(t, "SetProducer", pdf.SetProducer("Producer"))
	noError(t, "SetPDFVersion", pdf.SetPDFVersion("1.4"))

	checkTransform(t, metadata,
		"24727341753942351260821151680330022244742411666459385225917195999704816908515",
		len(metadata.AllSchemas()))
}

// TestEmptyDate serializes an empty date property, which brought a
// NullPointerException before PDFBOX-6029.
func TestEmptyDate(t *testing.T) {
	xmpmeta := `<?xpacket begin="` + bom + `" id="W5M0MpCehiHzreSzNTczkc9d"?>
<x:xmpmeta x:xmptk="Adobe XMP Core 4.2.1-c041 52.342996, 2008/05/07-20:48:00" xmlns:x="adobe:ns:meta/">
  <rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">
   <rdf:Description rdf:about="" xmlns:xmp="http://ns.adobe.com/xap/1.0/">
    <xmp:CreateDate></xmp:CreateDate>
   </rdf:Description>
  </rdf:RDF>
</x:xmpmeta>
<?xpacket end="w"?>`
	metadata := parse(t, xmpmeta)
	checkTransform(t, metadata,
		"19030153876683461724958694183980892665426846590791273142114566290124997390122",
		len(metadata.AllSchemas()))
}

func TestEmptyPrefix(t *testing.T) {
	metadata := parseFixture(t, "org/apache/xmpbox/xml/PDFBOX-5835.xml")
	checkTransform(t, metadata,
		"76342288951380061561202214589873663091763541862780996172492623482850733867723",
		len(metadata.AllSchemas()))
}

func TestPDFBOX5835full(t *testing.T) {
	// ZUGFeRD format schemata are apache licensed
	// https://www.ferd-net.de/en/ueber-uns/ressourcen-1/veroeffentlichungen/disclaimer-and-rights-of-use-zugferd
	xmpmeta := `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
<?xpacket begin="` + bom + `" id="W5M0MpCehiHzreSzNTczkc9d"?><x:xmpmeta xmlns:x="adobe:ns:meta/" x:xmptk="FIS/xee">
 <rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">
 <rdf:Description xmlns:pdfaid="http://www.aiim.org/pdfa/ns/id/">
   <pdfaid:part>3</pdfaid:part>
   <pdfaid:conformance>A</pdfaid:conformance>
  </rdf:Description>
  <rdf:Description xmlns:pdfaExtension="http://www.aiim.org/pdfa/ns/extension/" xmlns:pdfaField="http://www.aiim.org/pdfa/ns/field#" xmlns:pdfaProperty="http://www.aiim.org/pdfa/ns/property#" xmlns:pdfaSchema="http://www.aiim.org/pdfa/ns/schema#" xmlns:pdfaType="http://www.aiim.org/pdfa/ns/type#" rdf:about=""/>
  <rdf:Description>
   <schemas xmlns="http://www.aiim.org/pdfa/ns/extension/">
    <rdf:Bag>
     <rdf:li rdf:parseType="Resource">
      <schema xmlns="http://www.aiim.org/pdfa/ns/schema#">ZUGFeRD PDFA Extension Schema</schema>
      <namespaceURI xmlns="http://www.aiim.org/pdfa/ns/schema#">urn:ferd:pdfa:CrossIndustryDocument:invoice:1p0#</namespaceURI>
      <prefix xmlns="http://www.aiim.org/pdfa/ns/schema#">zf</prefix>
      <property xmlns="http://www.aiim.org/pdfa/ns/schema#">
       <rdf:Seq>
        <rdf:li rdf:parseType="Resource">
         <name xmlns="http://www.aiim.org/pdfa/ns/property#">DocumentFileName</name>
         <valueType xmlns="http://www.aiim.org/pdfa/ns/property#">Text</valueType>
         <category xmlns="http://www.aiim.org/pdfa/ns/property#">external</category>
         <description xmlns="http://www.aiim.org/pdfa/ns/property#">name of the embedded XML invoice file</description>
        </rdf:li>
        <rdf:li rdf:parseType="Resource">
         <name xmlns="http://www.aiim.org/pdfa/ns/property#">DocumentType</name>
         <valueType xmlns="http://www.aiim.org/pdfa/ns/property#">Text</valueType>
         <category xmlns="http://www.aiim.org/pdfa/ns/property#">external</category>
         <description xmlns="http://www.aiim.org/pdfa/ns/property#">INVOICE</description>
        </rdf:li>
        <rdf:li rdf:parseType="Resource">
         <name xmlns="http://www.aiim.org/pdfa/ns/property#">Version</name>
         <valueType xmlns="http://www.aiim.org/pdfa/ns/property#">Text</valueType>
         <category xmlns="http://www.aiim.org/pdfa/ns/property#">external</category>
         <description xmlns="http://www.aiim.org/pdfa/ns/property#">The actual version of the ZUGFeRD data</description>
        </rdf:li>
        <rdf:li rdf:parseType="Resource">
         <name xmlns="http://www.aiim.org/pdfa/ns/property#">ConformanceLevel</name>
         <valueType xmlns="http://www.aiim.org/pdfa/ns/property#">Text</valueType>
         <category xmlns="http://www.aiim.org/pdfa/ns/property#">external</category>
         <description xmlns="http://www.aiim.org/pdfa/ns/property#">The conformance level of the ZUGFeRD data</description>
        </rdf:li>
       </rdf:Seq>
      </property>
     </rdf:li>
    </rdf:Bag>
   </schemas>
  </rdf:Description>
  <rdf:Description xmlns:zf="urn:ferd:pdfa:CrossIndustryDocument:invoice:1p0#" rdf:about="" zf:ConformanceLevel="EXTENDED" zf:DocumentFileName="ZUGFeRD-invoice.xml" zf:DocumentType="INVOICE" zf:Version="1.0"/>
 </rdf:RDF>
</x:xmpmeta><?xpacket end="w"?>
`
	xmpParser := xmpxml.NewDomXmpParser()
	xmpParser.SetStrictParsing(false) // because of urn:ferd:pdfa:CrossIndustryDocument:invoice:1p0#
	xmp, err := xmpParser.ParseBytes([]byte(xmpmeta))
	noError(t, "parse", err)
	equal(t, "AllSchemas()", len(xmp.AllSchemas()), 3)
	// Java sets the test's parser lenient here, and reads the packet back with it.
	xdb := xmpxml.NewDomXmpParser()
	xdb.SetStrictParsing(false)
	checkTransformWith(t, xdb, xmp,
		"24184050253482598519717049591928808068361084729810048071472983378913631802817",
		len(xmp.AllSchemas()))
}

func TestEmptyPrefixInStructuredProperty(t *testing.T) {
	// XMP by Claude Sonnet 5.6
	xmpmeta := `<?xpacket begin="" id="W5M0MpCehiHzreSzNTczkc9d"?>
<rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#"
         xmlns:xmpMM="http://ns.adobe.com/xap/1.0/mm/"
         xmlns:stEvt="http://ns.adobe.com/xap/1.0/sType/ResourceEvent#">
  <rdf:Description rdf:about="" xmlns="http://ns.adobe.com/xap/1.0/sType/Version#">
    <xmpMM:Versions>
      <rdf:Seq>
        <rdf:li rdf:parseType="Resource">
          <event rdf:parseType="Resource">
            <stEvt:action>saved</stEvt:action>
          </event>
        </rdf:li>
      </rdf:Seq>
    </xmpMM:Versions>
  </rdf:Description>
</rdf:RDF>
<?xpacket end="w"?>`
	xmp, err := xmpxml.NewDomXmpParser().ParseBytes([]byte(xmpmeta))
	noError(t, "parse", err)
	equal(t, "AllSchemas()", len(xmp.AllSchemas()), 1)
	mm := xmp.XMPMediaManagementSchema()
	if mm == nil {
		t.Fatal("XMPMediaManagementSchema() = nil")
	}
	ap := mm.VersionsProperty()
	if ap == nil {
		t.Fatal("VersionsProperty() = nil")
	}
	versions := ap.AllProperties()
	if len(versions) == 0 {
		t.Fatal("VersionsProperty() holds no version")
	}
	vt, isVersion := versions[0].(*xmptype.VersionType)
	if !isVersion {
		t.Fatalf("the first version = %T, want a VersionType", versions[0])
	}
	event := vt.Event()
	if event == nil {
		t.Fatal("Event() = nil")
	}
	equal(t, "Event().Action()", event.Action(), "saved")
	checkTransform(t, xmp,
		"19150107935162277606154305705908524946832562102643634043211014705810745586744",
		len(xmp.AllSchemas()))
}
