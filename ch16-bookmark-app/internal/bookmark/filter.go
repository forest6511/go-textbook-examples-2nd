package bookmark

import (
	"slices"
	"strings"
)

// Query は、一覧を絞り込む条件。空の項目は使わない
type Query struct {
	Tag  string
	Text string
}

// Filter は、条件に合うブックマークだけを返す
func Filter(list []Bookmark, q Query) []Bookmark {
	text := strings.ToLower(q.Text)
	found := []Bookmark{}
	for _, b := range list {
		if q.Tag != "" && !slices.Contains(b.Tags, q.Tag) {
			continue
		}
		if !strings.Contains(strings.ToLower(b.Title), text) {
			continue
		}
		found = append(found, b)
	}
	return found
}
