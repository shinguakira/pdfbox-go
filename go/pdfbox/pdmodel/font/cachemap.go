package font

import "sync"

// cacheMap is a map a font keeps what it has worked out in, by character code
// or by code point.
//
// Java declares the three caches of PDFont -- codeToWidthMap,
// codepointToEncodingMap and codepointToWidthMap -- as Map<Integer, ...> and
// makes each a HashMap, except in the constructor of the fourteen standard
// fonts, which makes each a ConcurrentHashMap because those fonts "may be
// accessed concurrently, as they are singletons". Go does not leave a map
// written from two goroutines merely wrong: the program dies with "concurrent
// map writes". So the same split is kept, with concurrent saying which of the
// two a cacheMap is: a concurrent one is safe for concurrent use and any other
// is not, like the HashMap.
type cacheMap[V any] struct {
	concurrent bool
	mu         sync.RWMutex
	entries    map[int]V
}

// newCacheMap returns an empty cache.
func newCacheMap[V any](concurrent bool) *cacheMap[V] {
	return &cacheMap[V]{concurrent: concurrent, entries: map[int]V{}}
}

// get returns what the cache holds for the key, and false where it holds
// nothing, which is where Java's get returns null.
func (c *cacheMap[V]) get(key int) (V, bool) {
	if c.concurrent {
		c.mu.RLock()
		defer c.mu.RUnlock()
	}
	value, ok := c.entries[key]
	return value, ok
}

// put keeps the value for the key.
func (c *cacheMap[V]) put(key int, value V) {
	if c.concurrent {
		c.mu.Lock()
		defer c.mu.Unlock()
	}
	c.entries[key] = value
}
