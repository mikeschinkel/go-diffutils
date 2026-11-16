package test

import (
	"errors"
	"testing"

	"github.com/mikeschinkel/go-diffutils"
)

var errWriteFailed = errors.New("write failed")

// failingWriter fails every write. A diff smaller than bufio's buffer reaches
// it only when the buffer is flushed, so it catches a dropped flush error.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errWriteFailed
}

func TestWriteUnifiedDiff_ReportsFlushError(t *testing.T) {
	err := diffutils.WriteUnifiedDiff(failingWriter{}, diffutils.UnifiedDiff{
		A:        []string{"a\n"},
		B:        []string{"b\n"},
		FromFile: "old",
		ToFile:   "new",
	})
	if !errors.Is(err, errWriteFailed) {
		t.Errorf("expected %v, got %v", errWriteFailed, err)
	}
}

func TestWriteContextDiff_ReportsFlushError(t *testing.T) {
	err := diffutils.WriteContextDiff(failingWriter{}, diffutils.ContextDiff{
		A:        []string{"a\n"},
		B:        []string{"b\n"},
		FromFile: "old",
		ToFile:   "new",
	})
	if !errors.Is(err, errWriteFailed) {
		t.Errorf("expected %v, got %v", errWriteFailed, err)
	}
}
