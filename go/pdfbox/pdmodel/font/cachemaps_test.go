package font

// PDFBOX-6287, Apache 22a0133f5 "initialize all maps for caching the same way".
//
// PDFont has three constructors and each makes the three caches. The Standard
// 14 one makes ConcurrentHashMaps -- "standard 14 fonts may be accessed
// concurrently, as they are singletons" -- and the other two make HashMaps.

import (
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/cos"
)

func TestEveryConstructorMakesTheThreeCaches(t *testing.T) {
	standard14, err := newPDFontStandard14(Helvetica)
	if err != nil {
		t.Fatalf("newPDFontStandard14: %v", err)
	}
	cases := []struct {
		constructor string
		state       pdFont
		concurrent  bool
	}{
		{"PDFont()", newPDFont(), false},
		{"PDFont(FontName)", standard14, true},
		{"PDFont(COSDictionary, ResourceCache)", newPDFontFromDictionary(cos.NewDictionary()), false},
	}
	for _, c := range cases {
		if c.state.codeToWidthMap == nil || c.state.codepointToEncodingMap == nil ||
			c.state.codepointToWidthMap == nil {
			t.Errorf("%s: a cache is missing: codeToWidthMap %v, codepointToEncodingMap %v, codepointToWidthMap %v",
				c.constructor, c.state.codeToWidthMap, c.state.codepointToEncodingMap,
				c.state.codepointToWidthMap)
			continue
		}
		if got := c.state.codeToWidthMap.concurrent; got != c.concurrent {
			t.Errorf("%s: codeToWidthMap concurrent = %v, want %v", c.constructor, got, c.concurrent)
		}
		if got := c.state.codepointToEncodingMap.concurrent; got != c.concurrent {
			t.Errorf("%s: codepointToEncodingMap concurrent = %v, want %v", c.constructor, got, c.concurrent)
		}
		if got := c.state.codepointToWidthMap.concurrent; got != c.concurrent {
			t.Errorf("%s: codepointToWidthMap concurrent = %v, want %v", c.constructor, got, c.concurrent)
		}
	}
}
