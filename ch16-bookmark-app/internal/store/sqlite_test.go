package store

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"example.com/bm/internal/bookmark"
)

// #region common
func openTest(t *testing.T, name string) *SQLite {
	t.Helper()
	s, err := OpenSQLite(t.Context(), name)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	return s
}

func TestSQLite(t *testing.T) {
	testStore(t, func(t *testing.T) bookmark.Store {
		return openTest(t, filepath.Join(t.TempDir(), "test.db"))
	})
}

// #endregion

// #region reopen
func TestSQLiteReopen(t *testing.T) {
	name := filepath.Join(t.TempDir(), "test.db")
	in := bookmark.Bookmark{
		Title: "A", URL: "https://example.com/",
		Tags: []string{"web", "go"}, CreatedAt: time.Now(),
	}
	b, err := openTest(t, name).Add(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	got, err := openTest(t, name).Get(t.Context(), b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !got.CreatedAt.Equal(in.CreatedAt) {
		t.Errorf("CreatedAt = %v", got.CreatedAt)
	}
	if !slices.Equal(got.Tags, in.Tags) {
		t.Errorf("Tags = %q, want %q", got.Tags, in.Tags)
	}
}

// #endregion
