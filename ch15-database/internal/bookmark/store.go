package bookmark

import "context"

// #region interface
// Store は、ブックマークの保存先
type Store interface {
	Add(ctx context.Context, b Bookmark) (Bookmark, error)
	Get(ctx context.Context, id int64) (Bookmark, error)
	List(ctx context.Context) ([]Bookmark, error)
	Update(ctx context.Context, b Bookmark) error
	Delete(ctx context.Context, id int64) error
}

// #endregion
