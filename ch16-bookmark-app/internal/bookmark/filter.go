package bookmark

import (
	"slices"
	"strings"
)

// #region query
// Query は、一覧を絞り込む条件。空の項目は使わない
type Query struct {
	Tag  string
	Text string
}

// #endregion

// #region filter
// Filter は、keep が true を返した要素だけを、新しいスライスで返す
func Filter[T any](list []T, keep func(T) bool) []T {
	result := make([]T, 0, len(list))
	for _, v := range list {
		if keep(v) {
			result = append(result, v)
		}
	}
	return result
}

// #endregion

// #region search
// Search は、条件に合うブックマークだけを返す
func Search(list []Bookmark, q Query) []Bookmark {
	text := strings.ToLower(q.Text)
	return Filter(list, func(b Bookmark) bool {
		return (q.Tag == "" || slices.Contains(b.Tags, q.Tag)) &&
			strings.Contains(strings.ToLower(b.Title), text)
	})
}

// #endregion
