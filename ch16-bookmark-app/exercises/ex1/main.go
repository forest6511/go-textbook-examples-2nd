package main

import (
	"fmt"
	"slices"
	"time"
)

type Bookmark struct {
	Title     string
	CreatedAt time.Time
}

// #region newest
func newest(list []Bookmark) []Bookmark {
	return slices.SortedFunc(slices.Values(list),
		func(a, b Bookmark) int {
			return b.CreatedAt.Compare(a.CreatedAt)
		})
}

// #endregion

func main() {
	day := func(d int) time.Time {
		return time.Date(2026, time.April, d, 0, 0, 0, 0, time.UTC)
	}
	list := []Bookmark{
		{"Go公式", day(1)}, {"SQLite", day(3)},
		{"標準ライブラリ", day(2)},
	}
	for _, b := range newest(list) {
		fmt.Println(b.CreatedAt.Format(time.DateOnly), b.Title)
	}
	fmt.Println("元の1件目:", list[0].Title)
}
