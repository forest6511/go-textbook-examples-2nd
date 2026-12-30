package main

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sync"
)

// #region type
type MemoryStore struct {
	mu        sync.Mutex
	bookmarks map[int64]Bookmark
	lastID    int64
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{bookmarks: map[int64]Bookmark{}}
}

// #endregion

// #region add
func (s *MemoryStore) Add(
	ctx context.Context, b Bookmark,
) (Bookmark, error) {
	if err := ctx.Err(); err != nil {
		return Bookmark{}, err
	}
	if err := b.Validate(); err != nil {
		return Bookmark{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastID++
	b.ID = s.lastID
	s.bookmarks[b.ID] = copyTags(b)
	return b, nil
}

// #endregion

// #region get
func (s *MemoryStore) Get(
	ctx context.Context, id int64,
) (Bookmark, error) {
	if err := ctx.Err(); err != nil {
		return Bookmark{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.bookmarks[id]
	if !ok {
		return Bookmark{}, fmt.Errorf("ID %d: %w", id, ErrNotFound)
	}
	return copyTags(b), nil
}

// #endregion

// #region list
func (s *MemoryStore) List(ctx context.Context) ([]Bookmark, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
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

// #region update
func (s *MemoryStore) Update(ctx context.Context, b Bookmark) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := b.Validate(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.bookmarks[b.ID]; !ok {
		return fmt.Errorf("ID %d: %w", b.ID, ErrNotFound)
	}
	s.bookmarks[b.ID] = copyTags(b)
	return nil
}

// #endregion

// #region delete
func (s *MemoryStore) Delete(ctx context.Context, id int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.bookmarks[id]; !ok {
		return fmt.Errorf("ID %d: %w", id, ErrNotFound)
	}
	delete(s.bookmarks, id)
	return nil
}

// #endregion
