package main

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// #region type
type Bookmark struct {
	ID        int64
	Title     string
	URL       string
	Tags      []string
	CreatedAt time.Time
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

// #region use
func byTag(tag string) func(Bookmark) bool {
	return func(b Bookmark) bool {
		return slices.Contains(b.Tags, tag)
	}
}

func byTitle(word string) func(Bookmark) bool {
	return func(b Bookmark) bool {
		return strings.Contains(b.Title, word)
	}
}

func main() {
	list := []Bookmark{
		{ID: 1, Title: "Go公式", Tags: []string{"go"}},
		{ID: 2, Title: "Goの仕様", Tags: []string{"go", "仕様"}},
		{ID: 3, Title: "SQLite公式", Tags: []string{"db"}},
	}
	for _, b := range Filter(list, byTag("go")) {
		fmt.Println("タグ:", b.Title)
	}
	for _, b := range Filter(list, byTitle("公式")) {
		fmt.Println("タイトル:", b.Title)
	}
}

// #endregion
