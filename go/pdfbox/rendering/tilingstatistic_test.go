package rendering

// PDFBOX-6393, Apache 0099bdc10 "add statistic" with its Sonar fix d59480d80.
//
// TilingPaintFactory counts the times its cache finds a paint and the times it
// has to make one, and `getStatistic` answers the two as "hits: 1, misses: 3",
// or nothing at all where no pattern was painted. PageDrawer.drawPage asks for
// it when the page is done, and only when the log is on at debug level, and
// logs it.
//
// The cache is the surface's here -- see raster/tilingcache.go -- so the count
// is the backend's, and a backend that has one says so through
// TilingStatisticProvider. What is pinned here is what PageDrawer does with the
// answer. The commit has no test in Java, and these are not ported from one.

import (
	"context"
	"log/slog"
	"testing"
)

// statisticBackend is a backend that keeps a statistic of its tiling paints.
type statisticBackend struct {
	*recordingBackend
	statistic string
	asked     int
}

var _ TilingStatisticProvider = (*statisticBackend)(nil)

func (b *statisticBackend) TilingStatistic() string {
	b.asked++
	return b.statistic
}

// capturedLogs is a log handler that keeps what it is given at or above its
// level.
type capturedLogs struct {
	level   slog.Level
	records []slog.Record
}

func (c *capturedLogs) Enabled(_ context.Context, level slog.Level) bool {
	return level >= c.level
}

func (c *capturedLogs) Handle(_ context.Context, record slog.Record) error {
	c.records = append(c.records, record.Clone())
	return nil
}

func (c *capturedLogs) WithAttrs([]slog.Attr) slog.Handler { return c }

func (c *capturedLogs) WithGroup(string) slog.Handler { return c }

// statistics returns what was logged as the tiling statistic.
func (c *capturedLogs) statistics() []string {
	var statistics []string
	for _, record := range c.records {
		if record.Message != "rendering: TilingPaintFactory statistic" {
			continue
		}
		record.Attrs(func(attr slog.Attr) bool {
			if attr.Key == "statistic" {
				statistics = append(statistics, attr.Value.String())
			}
			return true
		})
	}
	return statistics
}

// captureLogs makes the given level the default logger's, for the test.
func captureLogs(t *testing.T, level slog.Level) *capturedLogs {
	t.Helper()
	logs := &capturedLogs{level: level}
	previous := slog.Default()
	slog.SetDefault(slog.New(logs))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return logs
}

// drawAnEmptyPage draws a page onto the given backend, which is all PageDrawer
// needs to be done with it.
func drawAnEmptyPage(t *testing.T, backend Backend) {
	t.Helper()
	document, _ := pageWithContent(t, 100, 100, "")
	defer document.Close()
	if err := NewPDFRenderer(document).RenderPageToBackend(0, backend, 1, 1, Export); err != nil {
		t.Fatalf("RenderPageToBackend: %v", err)
	}
}

// TestDrawPageLogsTheTilingStatistic is the commit: when the page is done, the
// statistic goes to the log at debug level.
func TestDrawPageLogsTheTilingStatistic(t *testing.T) {
	logs := captureLogs(t, slog.LevelDebug)
	backend := &statisticBackend{recordingBackend: newRecordingBackend(),
		statistic: "hits: 5, misses: 2"}

	drawAnEmptyPage(t, backend)

	statistics := logs.statistics()
	if len(statistics) != 1 || statistics[0] != "hits: 5, misses: 2" {
		t.Errorf("logged statistics = %q, want [\"hits: 5, misses: 2\"]", statistics)
	}
}

// TestDrawPageLogsNothingWhereNoPatternWasPainted is `if (!statistic.isEmpty())`:
// getStatistic answers the empty string while the factory has not been asked
// for anything, and an empty line is not logged.
func TestDrawPageLogsNothingWhereNoPatternWasPainted(t *testing.T) {
	logs := captureLogs(t, slog.LevelDebug)
	backend := &statisticBackend{recordingBackend: newRecordingBackend()}

	drawAnEmptyPage(t, backend)

	if statistics := logs.statistics(); len(statistics) != 0 {
		t.Errorf("logged statistics = %q, want none", statistics)
	}
	if backend.asked == 0 {
		t.Error("the backend was never asked for its statistic with debug on")
	}
}

// TestDrawPageDoesNotAskForTheStatisticUnlessDebugIsOn is `if
// (LOG.isDebugEnabled())`, which Sonar made the commit after it: the statistic
// is worked out and logged only where the line would be read.
func TestDrawPageDoesNotAskForTheStatisticUnlessDebugIsOn(t *testing.T) {
	logs := captureLogs(t, slog.LevelInfo)
	backend := &statisticBackend{recordingBackend: newRecordingBackend(),
		statistic: "hits: 5, misses: 2"}

	drawAnEmptyPage(t, backend)

	if backend.asked != 0 {
		t.Errorf("the backend was asked for its statistic %d times with debug off",
			backend.asked)
	}
	if statistics := logs.statistics(); len(statistics) != 0 {
		t.Errorf("logged statistics = %q, want none", statistics)
	}
}

// TestDrawPageWithABackendThatKeepsNoStatistic is every other backend: one that
// does not cache its tiling paints has nothing to count, and the page is drawn
// all the same.
func TestDrawPageWithABackendThatKeepsNoStatistic(t *testing.T) {
	logs := captureLogs(t, slog.LevelDebug)

	drawAnEmptyPage(t, newRecordingBackend())

	if statistics := logs.statistics(); len(statistics) != 0 {
		t.Errorf("logged statistics = %q, want none", statistics)
	}
}
