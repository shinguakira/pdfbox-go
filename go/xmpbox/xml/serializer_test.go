package xml_test

// Port of org.apache.xmpbox.xml.XmpSerializerTest.
//
// An external test, for the reason domxmpparser_test.go gives: it builds metadata
// through the root package, which imports this one.
//
// PDFBOX-6426 wrote a structured property as one element, and PDFBOX-6428 gave a
// structure inside a structure the prefix of its own namespace; the three cases
// below are theirs.

import (
	"bytes"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/xmpbox"
	"github.com/shinguakira/pdfbox-go/go/xmpbox/schema"
	xmpxml "github.com/shinguakira/pdfbox-go/go/xmpbox/xml"
	"github.com/shinguakira/pdfbox-go/go/xmpbox/xmptype"
)

// newSerializerMetadata builds what XmpSerializerTest's two fields hold. JUnit
// makes a new test instance for each test method, so each Go test builds its
// own.
func newSerializerMetadata(t *testing.T) (*xmpbox.XMPMetadata, *schema.XMPMediaManagementSchema) {
	t.Helper()
	metadata := xmpbox.CreateXMPMetadata()
	mm, err := metadata.CreateAndAddXMPMediaManagementSchema()
	noError(t, "CreateAndAddXMPMediaManagementSchema", err)
	return metadata, mm
}

func TestSerializesStructuredProperty(t *testing.T) {
	metadata, mm := newSerializerMetadata(t)

	reference := xmptype.NewResourceRefType(metadata)
	mm.AddNamespace(reference.Namespace(), reference.Prefix())
	reference.SetPropertyName(schema.MMDerivedFrom)
	noError(t, "SetInstanceID", reference.SetInstanceID("uuid:1"))
	mm.SetDerivedFromProperty(reference)

	property := serializedProperty(t, metadata, mm, schema.MMDerivedFrom)
	equal(t, "rdf:parseType", attributeNS(property, xmptype.RDFNamespace, "parseType"),
		"Resource")
	id := onlyChild(t, property, reference.Namespace(), "instanceID")
	equal(t, "instanceID", id.TextContent(), "uuid:1")
}

func TestSerializesStructuredArrayItem(t *testing.T) {
	metadata, mm := newSerializerMetadata(t)

	history := metadata.TypeMapping().CreateArrayProperty(mm.Namespace(), mm.Prefix(),
		schema.MMHistory, xmptype.Seq)
	event := xmptype.NewResourceEventType(metadata)
	mm.AddNamespace(event.Namespace(), event.Prefix())
	noError(t, "SetAction", event.SetAction("saved"))
	history.AddProperty(event)
	mm.AddProperty(history)

	property := serializedProperty(t, metadata, mm, schema.MMHistory)
	seq := onlyChild(t, property, xmptype.RDFNamespace, "Seq")
	item := onlyChild(t, seq, xmptype.RDFNamespace, "li")
	equal(t, "rdf:parseType", attributeNS(item, xmptype.RDFNamespace, "parseType"), "Resource")
	action := onlyChild(t, item, event.Namespace(), "action")
	equal(t, "action", action.TextContent(), "saved")
}

func TestSerializesStructureInStructure(t *testing.T) {
	_, mm := newSerializerMetadata(t)

	// a Version whose only field is its event, so no other field declares the stVer prefix
	xmp := `<?xpacket begin="` + bom + `" id="W5M0MpCehiHzreSzNTczkc9d"?>` +
		`<x:xmpmeta xmlns:x="adobe:ns:meta/"><rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">` +
		`<rdf:Description rdf:about="" xmlns:xmpMM="http://ns.adobe.com/xap/1.0/mm/"` +
		` xmlns:stVer="http://ns.adobe.com/xap/1.0/sType/Version#"` +
		` xmlns:stEvt="http://ns.adobe.com/xap/1.0/sType/ResourceEvent#">` +
		`<xmpMM:Versions><rdf:Seq><rdf:li rdf:parseType="Resource">` +
		`<stVer:event rdf:parseType="Resource"><stEvt:action>saved</stEvt:action></stVer:event>` +
		`</rdf:li></rdf:Seq></xmpMM:Versions>` +
		`</rdf:Description></rdf:RDF></x:xmpmeta><?xpacket end="w"?>`
	parsed := parse(t, xmp)

	// Java's serializedProperty(XMPMetadata, String) reads the namespace of the
	// test's own schema, not of the one it serializes; they are the same URI.
	property := serializedProperty(t, parsed, mm, schema.MMVersions)
	seq := onlyChild(t, property, xmptype.RDFNamespace, "Seq")
	item := onlyChild(t, seq, xmptype.RDFNamespace, "li")
	event := onlyChild(t, item, "http://ns.adobe.com/xap/1.0/sType/Version#",
		xmptype.VersionEvent)
	action := onlyChild(t, event, "http://ns.adobe.com/xap/1.0/sType/ResourceEvent#", "action")
	equal(t, "action", action.TextContent(), "saved")
}

// serializedProperty serializes the metadata, reads the packet back, and returns
// the element of the named property in its first rdf:Description, which must be
// the only element in it.
//
// Port of serializedProperty(XMPMetadata, String), and of the one-argument form
// that serializes the test's own metadata.
func serializedProperty(t *testing.T, xmp *xmpbox.XMPMetadata,
	mm *schema.XMPMediaManagementSchema, name string) *xmpxml.Element {
	t.Helper()
	doc, err := xmpxml.Parse(bytes.NewReader(serialized(t, xmp)))
	noError(t, "parse of the serialized packet", err)
	description := firstElementNS(doc.DocumentElement(), xmptype.RDFNamespace, "Description")
	if description == nil {
		t.Fatal("the serialized packet holds no rdf:Description")
	}
	return onlyChild(t, description, mm.Namespace(), name)
}

// onlyChild returns the one element child of the parent, after checking its
// namespace and local name.
//
// Port of onlyChild(Element, String, String).
func onlyChild(t *testing.T, parent *xmpxml.Element, namespace, name string) *xmpxml.Element {
	t.Helper()
	child, err := xmpxml.UniqueElementChild(parent)
	noError(t, "UniqueElementChild", err)
	if child == nil {
		t.Fatalf("%s holds no element", parent.TagName())
	}
	equal(t, "NamespaceURI()", child.NamespaceURI(), namespace)
	equal(t, "LocalName()", child.LocalName(), name)
	return child
}

// firstElementNS returns the first element, in document order, of the given
// namespace and local name at or below the root, and nil where there is none.
//
// Port of Document.getElementsByTagNameNS(namespace, name).item(0).
func firstElementNS(root *xmpxml.Element, namespace, name string) *xmpxml.Element {
	if root.NamespaceURI() == namespace && root.LocalName() == name {
		return root
	}
	for _, child := range root.ChildNodes() {
		if element, isElement := child.(*xmpxml.Element); isElement {
			if found := firstElementNS(element, namespace, name); found != nil {
				return found
			}
		}
	}
	return nil
}

// attributeNS returns the value of the attribute of the given namespace and local
// name, and the empty string where the element has none.
//
// Port of Element.getAttributeNS(String, String).
func attributeNS(element *xmpxml.Element, namespace, name string) string {
	if attribute := element.AttributeNodeNS(namespace, name); attribute != nil {
		return attribute.Value()
	}
	return ""
}
