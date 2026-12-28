package pdfio

// ScratchFile.java declares `pageCount` and `inMemoryPages` volatile
// (ScratchFile.java:71 and :76), and readPage and writePage read them without a
// lock, while getNewPage, enlarge and close write them under the page lock and
// ioLock. A volatile read sees the value from before or from after a write.
//
// Go has no such field: a plain read that no lock orders against the write is a
// data race, and for the slice header of inMemoryPages or one of its elements,
// which are three words each, a torn value besides. The race detector names
// both, so the page count, the table and each page are atomic here.
//
// The tests are only conclusive under `go test -race`, as the one for entry 72
// is: without the fix the detector names the unlocked read and the write.
// Run without it each probe still exercises the window and must not fail.

import (
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"
)

// useUpAllButTheLastPage takes every page of the first table but the last, so
// that the next allocation after one reaches enlarge. Taking them through
// getNewPage would scan the free page record from its start 100000 times.
func useUpAllButTheLastPage(s *ScratchFile) {
	s.pagesLock.Lock()
	defer s.pagesLock.Unlock()
	s.initPages()
	for i := 0; i < initUnrestrictedMainMemPageCount-1; i++ {
		s.freePages[i] = false
	}
}

// pageOf is a page whose first byte is the given one.
func pageOf(first byte) []byte {
	page := make([]byte, scratchPageSize)
	page[0] = first
	return page
}

// TestReadPageDuringEnlargeIsNotARace reads a page while getNewPage raises the
// page count and enlarge replaces the table of in-memory pages.
//
// The expected behaviour is Java's: the reader gets the page it wrote, from the
// old table or the new one, and the page count it reads is one that was stored.
// The page that is read is the last of the first table, which is the one the
// copy into the larger table has to carry over.
func TestReadPageDuringEnlargeIsNotARace(t *testing.T) {
	const allocations = 100

	scratchFile, err := NewScratchFile(SetupMainMemoryOnly())
	noError(t, "NewScratchFile", err)
	defer scratchFile.Close()

	useUpAllButTheLastPage(scratchFile)
	pageIdx, err := scratchFile.getNewPage()
	noError(t, "getNewPage", err)
	noError(t, "writePage", scratchFile.writePage(pageIdx, pageOf(7)))

	var allocated atomic.Bool
	var lastIdx int
	failed := make(chan error, 1)
	go func() {
		defer allocated.Store(true)
		for i := 0; i < allocations; i++ {
			idx, err := scratchFile.getNewPage()
			if err != nil {
				failed <- fmt.Errorf("getNewPage %d: %w", i, err)
				return
			}
			lastIdx = idx
		}
	}()

	deadline := time.Now().Add(30 * time.Second)
	for {
		page, err := scratchFile.readPage(pageIdx)
		if err != nil {
			t.Fatalf("readPage: %v", err)
		}
		if page[0] != 7 {
			t.Fatalf("readPage: first byte is %d, want 7", page[0])
		}
		if allocated.Load() {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the allocations did not finish")
		}
	}
	select {
	case err := <-failed:
		t.Fatal(err)
	default:
	}

	// The allocations ended in the larger table, which still holds the page
	// that was written to the first and takes one of its own.
	if lastIdx < initUnrestrictedMainMemPageCount {
		t.Fatalf("the last page is %d, which is in the first table", lastIdx)
	}
	page, err := scratchFile.readPage(pageIdx)
	noError(t, "readPage", err)
	if page[0] != 7 {
		t.Fatalf("readPage after the table grew: first byte is %d, want 7", page[0])
	}
	noError(t, "writePage", scratchFile.writePage(lastIdx, pageOf(9)))
	page, err = scratchFile.readPage(lastIdx)
	noError(t, "readPage", err)
	if page[0] != 9 {
		t.Fatalf("readPage of a page of the larger table: first byte is %d, want 9", page[0])
	}
}

// TestReadPageDuringMarkPagesAsFreeIsNotARace reads a page while the buffer
// that held it releases it, which empties its place in the table.
//
// Java's markPagesAsFree stores null there without ioLock, "since behavior
// won't change even in case of parallel called 'enlarge' method", and readPage
// loads it without any lock: it gets the page or null, and null is "not written
// before" or, where the file was closed in between, the closed error.
func TestReadPageDuringMarkPagesAsFreeIsNotARace(t *testing.T) {
	const rounds = 100

	for round := 0; round < rounds; round++ {
		scratchFile, err := NewScratchFile(SetupMainMemoryOnlyMax(4 * scratchPageSize))
		noError(t, "NewScratchFile", err)

		pageIdx, err := scratchFile.getNewPage()
		noError(t, "getNewPage", err)
		noError(t, "writePage", scratchFile.writePage(pageIdx, pageOf(7)))

		var released atomic.Bool
		go func() {
			defer released.Store(true)
			scratchFile.markPagesAsFree([]int{pageIdx}, 0, 1)
		}()

		for {
			page, err := scratchFile.readPage(pageIdx)
			if err == nil && page[0] != 7 {
				t.Fatalf("round %d: readPage: first byte is %d, want 7", round, page[0])
			}
			if released.Load() {
				break
			}
		}
		noError(t, "Close", scratchFile.Close())
	}
}

// TestReadPageDuringCloseIsNotARace reads a page while the scratch file is
// closed, which stores a page count of zero and releases the page of every
// buffer that is still open.
//
// This is the case Java's readPage has "handle case that we are closed" for:
// the reader gets the page, or the closed error.
func TestReadPageDuringCloseIsNotARace(t *testing.T) {
	const rounds = 100

	for round := 0; round < rounds; round++ {
		scratchFile, err := NewScratchFile(SetupMainMemoryOnly())
		noError(t, "NewScratchFile", err)

		buffer, isScratchFileBuffer := createBuffer(t, scratchFile).(*ScratchFileBuffer)
		if !isScratchFileBuffer {
			t.Fatal("CreateBuffer did not answer a *ScratchFileBuffer")
		}
		pageIdx := buffer.pageIndexes[0]
		noError(t, "writePage", scratchFile.writePage(pageIdx, pageOf(7)))

		read := make(chan error, 1)
		go func() {
			for {
				page, err := scratchFile.readPage(pageIdx)
				if err != nil {
					if !errors.Is(err, ErrScratchFileClosed) {
						read <- fmt.Errorf("readPage: %w, want %w", err, ErrScratchFileClosed)
						return
					}
					read <- nil
					return
				}
				if page[0] != 7 {
					read <- fmt.Errorf("readPage: first byte is %d, want 7", page[0])
					return
				}
			}
		}()

		noError(t, "Close", scratchFile.Close())
		select {
		case err := <-read:
			if err != nil {
				t.Fatalf("round %d: %v", round, err)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("round %d: the reader did not see the close", round)
		}
	}
}
