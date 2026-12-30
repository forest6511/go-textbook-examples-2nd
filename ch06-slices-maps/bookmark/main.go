package main

import (
	"fmt"
	"maps"
	"slices"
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

// #region count
func countTags(bookmarks []Bookmark) map[string]int {
	counts := map[string]int{}
	for _, b := range bookmarks {
		for _, tag := range b.Tags {
			counts[tag]++
		}
	}
	return counts
}

// #endregion

// #region main
func main() {
	bookmarks := []Bookmark{
		{ID: 1, Title: "Go公式", URL: "https://go.dev",
			Tags: []string{"go", "docs"}},
		{ID: 2, Title: "Go Playground", URL: "https://go.dev/play",
			Tags: []string{"go"}},
	}

	for _, b := range bookmarks {
		fmt.Println(b.ID, b.Title, b.Tags)
	}

	counts := countTags(bookmarks)
	for _, tag := range slices.Sorted(maps.Keys(counts)) {
		fmt.Println(tag, counts[tag])
	}
}

// #endregion
