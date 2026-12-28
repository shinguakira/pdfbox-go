package font_test

// PDFBOX-6287, Apache 22a0133f5 "initialize all maps for caching the same way".
//
// PDFont(FontName), the constructor of the fourteen standard fonts, gives all
// three of its caches -- codeToWidthMap, codepointToEncodingMap and
// codepointToWidthMap -- a ConcurrentHashMap, with the comment "standard 14
// fonts may be accessed concurrently, as they are singletons". The other two
// constructors give them a HashMap.
//
// A Go map is not just wrong under concurrent use but fatal ("fatal error:
// concurrent map writes"), and no test can recover from that, so this one
// reports a failure by killing the test binary.

import (
	"sync"
	"testing"

	"github.com/shinguakira/pdfbox-go/go/pdfbox/pdmodel/font"
)

func TestStandard14FontIsSafeForConcurrentUse(t *testing.T) {
	var characters []rune
	for r := rune(32); r < 127; r++ {
		characters = append(characters, r)
	}

	const goroutines = 16
	// a font starts every round with empty caches, because it is the first
	// fill that writes
	for round := 0; round < 40; round++ {
		f, err := font.NewPDType1FontStandard14(font.Helvetica)
		if err != nil {
			t.Fatalf("Helvetica: %v", err)
		}
		start := make(chan struct{})
		var finished sync.WaitGroup
		for g := 0; g < goroutines; g++ {
			finished.Add(1)
			go func(g int) {
				defer finished.Done()
				// each goroutine takes the same characters from a different one
				// on, so that they meet at the keys of the three caches
				from := g * 5 % len(characters)
				text := string(characters[from:]) + string(characters[:from])
				<-start
				if _, err := f.StringWidth(text); err != nil {
					t.Errorf("StringWidth: %v", err)
				}
				if _, err := f.Encode(text); err != nil {
					t.Errorf("Encode: %v", err)
				}
				for code := 0; code < 256; code++ {
					if _, err := f.Width(code); err != nil {
						t.Errorf("Width(%d): %v", code, err)
					}
				}
			}(g)
		}
		close(start)
		finished.Wait()
	}
}
