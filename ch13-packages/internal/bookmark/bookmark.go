// Package bookmark は、ブックマークの型と保存先の決まりを持つ
package bookmark

import "time"

// #region bookmark
// Bookmark は、保存するページ1件
type Bookmark struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	URL       string    `json:"url"`
	Tags      []string  `json:"tags"`
	CreatedAt time.Time `json:"created_at,omitzero"`
}

// #endregion
