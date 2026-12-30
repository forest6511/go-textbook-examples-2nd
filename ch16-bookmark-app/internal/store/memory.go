// Package store は、ブックマークの保存先を持つ
package store

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sync"

	"example.com/bm/internal/bookmark"
)

// #region type
// Memory は、メモリに保存する
type Memory struct {
	mu        sync.Mutex
	bookmarks map[int64]bookmark.Bookmark
	lastID    int64
}

// NewMemory は、空の Memory を作る
func NewMemory() *Memory {
	return &Memory{bookmarks: map[int64]bookmark.Bookmark{}}
}

// #endregion

// #region add
func (s *Memory) Add(
	ctx context.Context, b bookmark.Bookmark,
) (bookmark.Bookmark, error) {
	if err := ctx.Err(); err != nil {
		return bookmark.Bookmark{}, err
	}
	if err := b.Validate(); err != nil {
		return bookmark.Bookmark{}, err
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
func (s *Memory) Get(
	ctx context.Context, id int64,
) (bookmark.Bookmark, error) {
	if err := ctx.Err(); err != nil {
		return bookmark.Bookmark{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.bookmarks[id]
	if !ok {
		return bookmark.Bookmark{}, fmt.Errorf("ID %d: %w", id, bookmark.ErrNotFound)
	}
	return copyTags(b), nil
}

// #endregion

// #region list
func (s *Memory) List(ctx context.Context) ([]bookmark.Bookmark, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	list := make([]bookmark.Bookmark, 0, len(s.bookmarks))
	for _, b := range s.bookmarks {
		list = append(list, copyTags(b))
	}
	slices.SortFunc(list, func(a, b bookmark.Bookmark) int {
		return cmp.Compare(a.ID, b.ID)
	})
	return list, nil
}

// copyTags は、タグのスライスを複製した bookmark.Bookmark を返す
func copyTags(b bookmark.Bookmark) bookmark.Bookmark {
	b.Tags = slices.Clone(b.Tags)
	return b
}

// #endregion

// #region update
func (s *Memory) Update(ctx context.Context, b bookmark.Bookmark) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := b.Validate(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.bookmarks[b.ID]; !ok {
		return fmt.Errorf("ID %d: %w", b.ID, bookmark.ErrNotFound)
	}
	s.bookmarks[b.ID] = copyTags(b)
	return nil
}

// #endregion

// #region delete
func (s *Memory) Delete(ctx context.Context, id int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.bookmarks[id]; !ok {
		return fmt.Errorf("ID %d: %w", id, bookmark.ErrNotFound)
	}
	delete(s.bookmarks, id)
	return nil
}

// #endregion
