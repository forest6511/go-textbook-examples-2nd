package store

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"sync"

	"example.com/bm/internal/bookmark"
)

// #region type
// fileData は、ファイルに書く内容
type fileData struct {
	LastID    int64               `json:"last_id"`
	Bookmarks []bookmark.Bookmark `json:"bookmarks"`
}

// File は、JSONファイルに保存する
type File struct {
	mu   sync.Mutex
	name string
}

// NewFile は、name に保存する File を作る
func NewFile(name string) *File {
	return &File{name: name}
}

// #endregion

// #region loadsave
func (s *File) load() (fileData, error) {
	var d fileData
	data, err := os.ReadFile(s.name)
	if errors.Is(err, fs.ErrNotExist) {
		return d, nil // 最初はファイルが無い
	}
	if err != nil {
		return d, fmt.Errorf("保存先を読む: %w", err)
	}
	if err := json.Unmarshal(data, &d); err != nil {
		return d, fmt.Errorf("保存先を読み取る: %w", err)
	}
	return d, nil
}

func (s *File) save(d fileData) error {
	data, err := json.Marshal(d, jsontext.WithIndent("  "))
	if err != nil {
		return fmt.Errorf("JSONにする: %w", err)
	}
	tmp := s.name + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("保存先に書く: %w", err)
	}
	if err := os.Rename(tmp, s.name); err != nil {
		return fmt.Errorf("保存先を入れ替える: %w", err)
	}
	return nil
}

// #endregion

// #region add
func (s *File) Add(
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
	d, err := s.load()
	if err != nil {
		return bookmark.Bookmark{}, err
	}
	d.LastID++
	b.ID = d.LastID
	d.Bookmarks = append(d.Bookmarks, b)
	if err := s.save(d); err != nil {
		return bookmark.Bookmark{}, err
	}
	return b, nil
}

// #endregion

// #region read
func (s *File) List(
	ctx context.Context,
) ([]bookmark.Bookmark, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	d, err := s.load()
	return d.Bookmarks, err
}

func (s *File) Get(
	ctx context.Context, id int64,
) (bookmark.Bookmark, error) {
	list, err := s.List(ctx)
	if err != nil {
		return bookmark.Bookmark{}, err
	}
	i, err := find(list, id)
	if err != nil {
		return bookmark.Bookmark{}, err
	}
	return list[i], nil
}

// #endregion

// #region change
func find(list []bookmark.Bookmark, id int64) (int, error) {
	i := slices.IndexFunc(list, func(b bookmark.Bookmark) bool {
		return b.ID == id
	})
	if i < 0 {
		return 0, fmt.Errorf("ID %d: %w", id, bookmark.ErrNotFound)
	}
	return i, nil
}

// change は、id のブックマークを f で変えて保存する
func (s *File) change(
	ctx context.Context, id int64, f func(d *fileData, i int),
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	d, err := s.load()
	if err != nil {
		return err
	}
	i, err := find(d.Bookmarks, id)
	if err != nil {
		return err
	}
	f(&d, i)
	return s.save(d)
}

// #endregion

// #region update
func (s *File) Update(ctx context.Context, b bookmark.Bookmark) error {
	if err := b.Validate(); err != nil {
		return err
	}
	return s.change(ctx, b.ID, func(d *fileData, i int) {
		d.Bookmarks[i] = b
	})
}

func (s *File) Delete(ctx context.Context, id int64) error {
	return s.change(ctx, id, func(d *fileData, i int) {
		d.Bookmarks = slices.Delete(d.Bookmarks, i, i+1)
	})
}

// #endregion
