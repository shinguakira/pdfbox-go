package pdfio

// The page handler behind a scratch file: fixed-size pages held in memory, and
// spilled to a temporary file once the memory allowance runs out.
//
// Port of org.apache.pdfbox.io.ScratchFile.

import (
	"errors"
	"fmt"
	"math"
	"os"
	"sync"
	"sync/atomic"
)

// The three sizes ScratchFile declares.
const (
	// enlargePageCount is how many pages the scratch file grows by.
	enlargePageCount = 16

	// initUnrestrictedMainMemPageCount is the page count inMemoryPages starts
	// at where main memory is not restricted.
	initUnrestrictedMainMemPageCount = 100000

	// scratchFilePageSize is the size of one page.
	scratchFilePageSize = 4096
)

// ErrScratchFileClosed is returned by every operation on a scratch file that
// has already been closed.
//
// Java raises IOException("Scratch file already closed").
var ErrScratchFileClosed = errors.New("pdfio: scratch file already closed")

// ScratchFile hands out fixed-size pages, holding as many in memory as the
// setting allows and writing the rest to a temporary file.
//
// Port of ScratchFile, which implements RandomAccessStreamCache.
//
// Safe for concurrent use. Java's close takes no ioLock while it closes the
// buffers since PDFBOX-6372: closing a buffer takes the page lock, which
// getNewPage holds when it reaches ioLock through enlarge, so the two orders
// deadlocked. The buffer list is read and cleared under the lock it has, and
// closeLock serializes Close.
//
// readPage and writePage read the page count and the table of in-memory pages
// without a lock, which Java can do because both fields are volatile. They are
// atomic here, so a reader sees a value from before or after a write and the
// race detector has nothing to name.
type ScratchFile struct {
	// closeLock serializes Close; never acquired while holding another lock.
	closeLock sync.Mutex

	// ioLock guards the temporary file, and keeps the table of in-memory pages
	// from being replaced while writePage stores a page in it, which is Java's
	// ioLock.
	ioLock sync.Mutex

	scratchFileDirectory string
	file                 *os.File
	fileName             string

	// pagesLock guards freePages and every store of pageCount and of a whole
	// table of in-memory pages, which is Java's synchronization on freePages.
	pagesLock sync.Mutex

	// pageCount is Java's `volatile int pageCount`, which readPage and
	// writePage read without a lock.
	pageCount atomic.Int32
	freePages []bool

	// inMemoryPages is Java's `volatile byte[][] inMemoryPages`: a table with a
	// slot for each page, which is empty for a page not written yet. There is no
	// table until initPages makes one. It is sized to inMemoryMaxPageCount where
	// main memory is restricted, and grows from
	// initUnrestrictedMainMemPageCount where it is not, by being replaced with a
	// larger one.
	inMemoryPages atomic.Pointer[inMemoryPageTable]

	inMemoryMaxPageCount      int
	maxPageCount              int
	useScratchFile            bool
	maxMainMemoryIsRestricted bool

	// buffersLock guards buffers, which is Java's synchronization on it.
	buffersLock sync.Mutex
	buffers     []*ScratchFileBuffer

	// isClosed is Java's `volatile boolean isClosed`: checkClosed reads it
	// without taking a lock, so it needs the visibility the volatile gives.
	isClosed atomic.Bool
}

var _ StreamCache = (*ScratchFile)(nil)

// NewScratchFileInDir returns a page handler that stores every page in a
// scratch file made in the given directory, or in the default temporary
// directory where it is empty.
//
// Port of ScratchFile(File).
func NewScratchFileInDir(scratchFileDirectory string) (*ScratchFile, error) {
	return NewScratchFile(SetupTempFileOnly().SetTempDir(scratchFileDirectory))
}

// NewScratchFile returns a page handler set up by the given memory usage
// setting: as many pages as it allows are held in memory and the rest are
// written to a scratch file.
//
// Port of ScratchFile(MemoryUsageSetting).
func NewScratchFile(memUsageSetting *MemoryUsageSetting) (*ScratchFile, error) {
	s := &ScratchFile{}
	s.maxMainMemoryIsRestricted = !memUsageSetting.UseMainMemory() ||
		memUsageSetting.IsMainMemoryRestricted()
	s.useScratchFile = s.maxMainMemoryIsRestricted && memUsageSetting.UseTempFile()
	if s.useScratchFile {
		s.scratchFileDirectory = memUsageSetting.TempDir()
	}
	if s.scratchFileDirectory != "" {
		info, err := os.Stat(s.scratchFileDirectory)
		if err != nil || !info.IsDir() {
			return nil, fmt.Errorf("Scratch file directory does not exist: %s",
				s.scratchFileDirectory)
		}
	}

	s.maxPageCount = math.MaxInt32
	if memUsageSetting.IsStorageRestricted() {
		s.maxPageCount = clampToInt32(memUsageSetting.MaxStorageBytes() / scratchFilePageSize)
	}

	switch {
	case !memUsageSetting.UseMainMemory():
		s.inMemoryMaxPageCount = 0
	case memUsageSetting.IsMainMemoryRestricted():
		s.inMemoryMaxPageCount = clampToInt32(
			memUsageSetting.MaxMainMemoryBytes() / scratchFilePageSize)
	default:
		s.inMemoryMaxPageCount = math.MaxInt32
	}
	return s, nil
}

// clampToInt32 is Java's `(int) Math.min(Integer.MAX_VALUE, value)`.
func clampToInt32(value int64) int {
	if value > math.MaxInt32 {
		return math.MaxInt32
	}
	return int(value)
}

// inMemoryPageTable holds the in-memory pages, a slot for each page index. A
// slot holds the page, or nil where it has not been written yet or was released.
//
// Java's is a `byte[][]`, and the JVM loads and stores one of its references as
// a unit, which is what readPage relies on when it reads a slot while
// markPagesAsFree or writePage stores to it. A Go slice is three words and
// would tear, so a slot points at the array of the page, which is always
// scratchFilePageSize long.
type inMemoryPageTable []atomic.Pointer[[scratchFilePageSize]byte]

// initPages makes the table of in-memory pages on first use, and marks every
// slot of it free.
//
// Only to be called under pagesLock.
func (s *ScratchFile) initPages() {
	if s.inMemoryPages.Load() != nil {
		return
	}
	size := initUnrestrictedMainMemPageCount
	if s.maxMainMemoryIsRestricted {
		size = s.inMemoryMaxPageCount
	}
	table := make(inMemoryPageTable, size)
	s.inMemoryPages.Store(&table)
	s.setFreePages(0, size)
}

// inMemoryPage returns the page in the given slot of the table, or nil where
// the slot is empty. The page is the one writePage stored, not a copy.
//
// The slot must be in the table, which it is for a page index below the page
// count and below inMemoryMaxPageCount: getNewPage makes the table before it
// raises the count, and the table only ever grows.
func (s *ScratchFile) inMemoryPage(pageIdx int) []byte {
	page := (*s.inMemoryPages.Load())[pageIdx].Load()
	if page == nil {
		return nil
	}
	return page[:]
}

// setInMemoryPage stores the page in the given slot of the table, or empties
// the slot where the page is nil. The page, which must be scratchFilePageSize
// long, is stored as it is, not copied.
//
// The table is loaded here, so a caller that must not store into one that
// enlarge is replacing calls this under ioLock.
func (s *ScratchFile) setInMemoryPage(pageIdx int, page []byte) {
	slot := &(*s.inMemoryPages.Load())[pageIdx]
	if page == nil {
		slot.Store(nil)
		return
	}
	slot.Store((*[scratchFilePageSize]byte)(page))
}

// setFreePages marks the pages in [from, to) free, growing the record as
// needed. Java's freePages is a BitSet, which grows of itself.
func (s *ScratchFile) setFreePages(from, to int) {
	if to > len(s.freePages) {
		grown := make([]bool, to)
		copy(grown, s.freePages)
		s.freePages = grown
	}
	for i := from; i < to; i++ {
		s.freePages[i] = true
	}
}

// nextFreePage is BitSet.nextSetBit(0): the lowest free page, or -1.
func (s *ScratchFile) nextFreePage() int {
	for i, free := range s.freePages {
		if free {
			return i
		}
	}
	return -1
}

// MainMemoryOnlyScratchFile returns a page handler using unrestricted main
// memory, which is NewScratchFile(SetupMainMemoryOnly()).
//
// Port of getMainMemoryOnlyInstance(). Java catches the IOException that cannot
// happen for a main memory setup, logs it and answers null; the port's
// constructor cannot fail for this setting, so there is nothing to catch.
func MainMemoryOnlyScratchFile() *ScratchFile {
	s, _ := NewScratchFile(SetupMainMemoryOnly())
	return s
}

// MainMemoryOnlyScratchFileMax returns a page handler using main memory with
// the given maximum.
//
// Port of getMainMemoryOnlyInstance(long).
func MainMemoryOnlyScratchFileMax(maxMainMemoryBytes int64) *ScratchFile {
	s, _ := NewScratchFile(SetupMainMemoryOnlyMax(maxMainMemoryBytes))
	return s
}

// getNewPage returns a free page, either from the free page pool or by
// enlarging the scratch file, which may create it.
func (s *ScratchFile) getNewPage() (int, error) {
	s.pagesLock.Lock()
	defer s.pagesLock.Unlock()

	s.initPages()
	idx := s.nextFreePage()

	if idx < 0 {
		if err := s.enlarge(); err != nil {
			return 0, err
		}
		idx = s.nextFreePage()
		if idx < 0 {
			return 0, errors.New("Maximum allowed scratch file memory exceeded.")
		}
	}

	s.freePages[idx] = false

	if idx >= int(s.pageCount.Load()) {
		s.pageCount.Store(int32(idx + 1))
	}
	return idx, nil
}

// enlarge provides new free pages, by growing the scratch file where one is
// allowed or the table of in-memory pages where main memory is not restricted.
// Where neither holds the free page count is unchanged.
//
// Only to be called under pagesLock. Taking ioLock while pagesLock is held is
// why Close closes the buffers without ioLock: closing a buffer takes pagesLock.
func (s *ScratchFile) enlarge() error {
	s.ioLock.Lock()
	defer s.ioLock.Unlock()

	if err := s.checkClosed(); err != nil {
		return err
	}
	// Only getNewPage and Close store the count, and both hold pagesLock, which
	// the caller of enlarge holds, so one read stands for each of Java's.
	pageCount := s.pageCount.Load()
	if int(pageCount) >= s.maxPageCount {
		return nil
	}

	if s.useScratchFile {
		// create scratch file if needed.
		//
		// Java creates the file and then opens a RandomAccessFile over it,
		// deleting it again where that second step throws
		// FileNotFoundException. os.CreateTemp does both at once and hands
		// back an open read-write file, so there is no window between them
		// and nothing to undo.
		if s.file == nil {
			file, err := createProtectedTempFile(s.scratchFileDirectory, "PDFBox", ".tmp")
			if err != nil {
				return err
			}
			s.file = file
			s.fileName = file.Name()
		}

		info, err := s.file.Stat()
		if err != nil {
			return err
		}
		fileLen := info.Size()
		expectedFileLen := (int64(pageCount) - int64(s.inMemoryMaxPageCount)) *
			scratchFilePageSize

		if expectedFileLen != fileLen {
			return fmt.Errorf("Expected scratch file size of %d but found %d",
				expectedFileLen, fileLen)
		}

		// enlarge if we do not overflow. pageCount is an int32 as Java's is an
		// int, so the sum wraps where Java's does.
		if pageCount+enlargePageCount > pageCount {
			fileLen += enlargePageCount * scratchFilePageSize
			if err := s.file.Truncate(fileLen); err != nil {
				return err
			}
			s.setFreePages(int(pageCount), int(pageCount)+enlargePageCount)
		}
		return nil
	}

	if !s.maxMainMemoryIsRestricted {
		// increase number of in-memory pages
		table := s.inMemoryPages.Load()
		oldSize := len(*table)
		// this handles integer overflow
		newSize := clampToInt32(int64(oldSize) * 2)
		if newSize > oldSize {
			grown := make(inMemoryPageTable, newSize)
			for i := range *table {
				grown[i].Store((*table)[i].Load())
			}
			s.inMemoryPages.Store(&grown)
			s.setFreePages(oldSize, newSize)
		}
	}
	return nil
}

// getPageSize returns the size of one page.
func (s *ScratchFile) getPageSize() int { return scratchFilePageSize }

// readPage returns the page of the given index, which is a page-sized slice.
func (s *ScratchFile) readPage(pageIdx int) ([]byte, error) {
	if pageIdx < 0 || pageIdx >= int(s.pageCount.Load()) {
		if err := s.checkClosed(); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("Page index out of range: %d. Max value: %d",
			pageIdx, int(s.pageCount.Load())-1)
	}

	// check if we have the page in memory
	if pageIdx < s.inMemoryMaxPageCount {
		page := s.inMemoryPage(pageIdx)

		// handle case that we are closed
		if page == nil {
			if err := s.checkClosed(); err != nil {
				return nil, err
			}
			return nil, fmt.Errorf(
				"Requested page with index %d was not written before.", pageIdx)
		}
		return page, nil
	}

	s.ioLock.Lock()
	defer s.ioLock.Unlock()

	if s.file == nil {
		if err := s.checkClosed(); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf(
			"Missing scratch file to read page with index %d from.", pageIdx)
	}

	page := make([]byte, scratchFilePageSize)
	at := (int64(pageIdx) - int64(s.inMemoryMaxPageCount)) * scratchFilePageSize
	if _, err := readFullyAt(s.file, page, at); err != nil {
		return nil, err
	}
	return page, nil
}

// writePage stores the page of the given index, in memory where its index is
// below the in-memory maximum and in the scratch file otherwise.
//
// The page must not be re-used for another page: an in-memory one is stored as
// it is.
func (s *ScratchFile) writePage(pageIdx int, page []byte) error {
	if pageIdx < 0 || pageIdx >= int(s.pageCount.Load()) {
		if err := s.checkClosed(); err != nil {
			return err
		}
		return fmt.Errorf("Page index out of range: %d. Max value: %d",
			pageIdx, int(s.pageCount.Load())-1)
	}

	if len(page) != scratchFilePageSize {
		return fmt.Errorf("Wrong page size to write: %d. Expected: %d",
			len(page), scratchFilePageSize)
	}

	if pageIdx < s.inMemoryMaxPageCount {
		if s.maxMainMemoryIsRestricted {
			s.setInMemoryPage(pageIdx, page)
		} else {
			// need synchronization since inMemoryPages may change
			s.ioLock.Lock()
			s.setInMemoryPage(pageIdx, page)
			s.ioLock.Unlock()
		}
		// in case we were closed in between report it
		return s.checkClosed()
	}

	s.ioLock.Lock()
	defer s.ioLock.Unlock()
	if err := s.checkClosed(); err != nil {
		return err
	}
	at := (int64(pageIdx) - int64(s.inMemoryMaxPageCount)) * scratchFilePageSize
	_, err := s.file.WriteAt(page, at)
	return err
}

// checkClosed reports whether this page handler has already been closed.
func (s *ScratchFile) checkClosed() error {
	if s.isClosed.Load() {
		return ErrScratchFileClosed
	}
	return nil
}

// CreateBuffer returns a new buffer using this page handler.
//
// Port of createBuffer(), which is RandomAccessStreamCache's method.
func (s *ScratchFile) CreateBuffer() (RandomAccess, error) {
	newBuffer, err := newScratchFileBuffer(s)
	if err != nil {
		return nil, err
	}
	s.buffersLock.Lock()
	defer s.buffersLock.Unlock()
	// Close sets the flag before it takes its snapshot of the buffers
	if err := s.checkClosed(); err != nil {
		return nil, err
	}
	s.buffers = append(s.buffers, newBuffer)
	return newBuffer, nil
}

// removeBuffer forgets a buffer that has closed itself.
func (s *ScratchFile) removeBuffer(buffer *ScratchFileBuffer) {
	s.buffersLock.Lock()
	defer s.buffersLock.Unlock()
	for i, held := range s.buffers {
		if held == buffer {
			s.buffers = append(s.buffers[:i], s.buffers[i+1:]...)
			return
		}
	}
}

// markPagesAsFree lets a buffer that was cleared or closed release its pages
// for re-use.
func (s *ScratchFile) markPagesAsFree(pageIndexes []int, off, count int) {
	s.pagesLock.Lock()
	defer s.pagesLock.Unlock()

	// Java walks from off to off+count since PDFBOX-6371. It walked to count, so a
	// release that started past the first index freed fewer pages than it was
	// given -- and Clear passes an offset of 1, so every clear leaked the
	// buffer's last page.
	for aIdx := off; aIdx < off+count; aIdx++ {
		pageIdx := pageIndexes[aIdx]
		if pageIdx >= 0 && pageIdx < int(s.pageCount.Load()) && !s.freePages[pageIdx] {
			s.freePages[pageIdx] = true
			if pageIdx < s.inMemoryMaxPageCount {
				// remark: not under ioLock since behavior won't change even in
				// case of a parallel call to enlarge
				s.setInMemoryPage(pageIdx, nil)
			}
		}
	}
}

// Close closes and deletes the temporary file, releases the in-memory pages,
// and closes every buffer that is still open.
//
// No further interaction with the scratch file or its buffers can happen after
// this.
func (s *ScratchFile) Close() error {
	s.closeLock.Lock()
	defer s.closeLock.Unlock()

	s.ioLock.Lock()
	if s.isClosed.Load() {
		s.ioLock.Unlock()
		return nil
	}
	s.isClosed.Store(true)
	s.ioLock.Unlock()

	s.buffersLock.Lock()
	openBuffers := s.buffers
	s.buffers = nil
	s.buffersLock.Unlock()

	// no ioLock here: closing a buffer takes pagesLock, which comes before ioLock
	for _, buffer := range openBuffers {
		buffer.closeBuffer(false)
	}
	ioexc := s.closeScratchFile()
	s.pagesLock.Lock()
	s.freePages = nil
	s.pageCount.Store(0)
	s.pagesLock.Unlock()

	return ioexc
}

// closeScratchFile closes and deletes the temporary file, and answers what went
// wrong, or nil.
func (s *ScratchFile) closeScratchFile() error {
	var ioexc error
	s.ioLock.Lock()
	defer s.ioLock.Unlock()
	if s.file != nil {
		if err := s.file.Close(); err != nil {
			ioexc = err
		}
		if err := os.Remove(s.fileName); err != nil && !os.IsNotExist(err) &&
			ioexc == nil {
			// Java has only File.delete()'s boolean and so no cause to
			// report; os.Remove has one, and dropping it would lose why.
			ioexc = fmt.Errorf("Error deleting scratch file: %s: %w",
				s.fileName, err)
		}
	}
	return ioexc
}
