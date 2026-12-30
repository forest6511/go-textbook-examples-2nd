package main

import (
	"path/filepath"
	"testing"
)

func TestFileStore(t *testing.T) {
	testStore(t, func(t *testing.T) Store {
		return NewFileStore(filepath.Join(t.TempDir(), "test.json"))
	})
}

func TestFileStoreReopen(t *testing.T) {
	name := filepath.Join(t.TempDir(), "test.json")
	b := mustAdd(t, NewFileStore(name), "A")

	got, err := NewFileStore(name).Get(t.Context(), b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "A" {
		t.Errorf("Title = %q, want A", got.Title)
	}
}
