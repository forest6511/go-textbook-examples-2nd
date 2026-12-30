package store

import (
	"testing"

	"example.com/bm/internal/bookmark"
)

func TestMemory(t *testing.T) {
	testStore(t, func(t *testing.T) bookmark.Store {
		return NewMemory()
	})
}
