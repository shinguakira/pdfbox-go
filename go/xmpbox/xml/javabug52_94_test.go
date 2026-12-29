package xml_test

// JAVA-BUGS 52 and 94: `XMPSchema.reorganizeAltOrder` and
// `setUnqualifiedLanguagePropertyValue` read
// `getAttribute(LANG_NAME).getValue()` of an alternative that carries no
// `xml:lang`, which is a NullPointerException in Java before Apache's e6071ae77
// and eddffeada.
//
// Not a port of a Java test: neither fix came with one. The expected values are
// what Java answers for this packet with both fixes in.

import (
	"strings"
	"testing"
)

// TestSettingALanguageOnAnAlternativeWithoutLang sets a second language on an
// alternative whose only item has no xml:lang. The item is read as x-default,
// the new language is added behind it, and nothing is raised.
func TestSettingALanguageOnAnAlternativeWithoutLang(t *testing.T) {
	xmp := parseLenient(t, `<?xpacket begin="" id="W5M0MpCehiHzreSzNTczkc9d"?>
<x:xmpmeta xmlns:x="adobe:ns:meta/">
 <rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">
  <rdf:Description rdf:about="" xmlns:dc="http://purl.org/dc/elements/1.1/">
   <dc:title><rdf:Alt><rdf:li>Title</rdf:li></rdf:Alt></dc:title>
  </rdf:Description>
 </rdf:RDF>
</x:xmpmeta>
<?xpacket end="w"?>`)
	dc := xmp.DublinCoreSchema()
	if dc == nil {
		t.Fatal("DublinCoreSchema() = nil")
	}

	before, err := dc.TitleLanguages()
	noError(t, "TitleLanguages", err)
	equal(t, "languages before", strings.Join(before, ","), "x-default")

	noError(t, "SetTitleOfLanguage", dc.SetTitleOfLanguage("fr", "Titre"))

	after, err := dc.TitleLanguages()
	noError(t, "TitleLanguages", err)
	equal(t, "languages after", strings.Join(after, ","), "x-default,fr")
	title, err := dc.TitleOfLanguage("fr")
	noError(t, "TitleOfLanguage", err)
	equal(t, "title in fr", title, "Titre")
}
