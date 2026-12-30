package main

import (
	"cmp"
	"fmt"
	"slices"
)

// #region type
type MemoryStore struct {
	bookmarks map[int64]Bookmark
	lastID    int64
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{bookmarks: map[int64]Bookmark{}}
}

// #endregion

// #region add
func (s *MemoryStore) Add(b Bookmark) (Bookmark, error) {
	s.lastID++
	b.ID = s.lastID
	s.bookmarks[b.ID] = copyTags(b)
	return b, nil
}

func (s *MemoryStore) Get(id int64) (Bookmark, error) {
	b, ok := s.bookmarks[id]
	if !ok {
		return Bookmark{}, fmt.Errorf("ID %d は見つかりません", id)
	}
	return copyTags(b), nil
}

// #endregion

// #region list
func (s *MemoryStore) List() ([]Bookmark, error) {
	list := make([]Bookmark, 0, len(s.bookmarks))
	for _, b := range s.bookmarks {
		list = append(list, copyTags(b))
	}
	slices.SortFunc(list, func(a, b Bookmark) int {
		return cmp.Compare(a.ID, b.ID)
	})
	return list, nil
}

// copyTags は、タグのスライスを複製した Bookmark を返す
func copyTags(b Bookmark) Bookmark {
	b.Tags = slices.Clone(b.Tags)
	return b
}

// #endregion
