package store

import (
	"path/filepath"
	"testing"

	"example.com/bm/internal/bookmark"
)

func TestFile(t *testing.T) {
	testStore(t, func(t *testing.T) bookmark.Store {
		return NewFile(filepath.Join(t.TempDir(), "test.json"))
	})
}

func TestFileReopen(t *testing.T) {
	name := filepath.Join(t.TempDir(), "test.json")
	b := mustAdd(t, NewFile(name), "A")

	got, err := NewFile(name).Get(t.Context(), b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "A" {
		t.Errorf("Title = %q, want A", got.Title)
	}
}
