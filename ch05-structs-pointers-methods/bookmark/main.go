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

// #region new
func NewBookmark(title, url string, tags ...string) Bookmark {
	return Bookmark{
		Title:     strings.TrimSpace(title), // 前後の空白を除く
		URL:       strings.TrimSpace(url),
		Tags:      tags,
		CreatedAt: time.Now(),
	}
}

// #endregion

// #region use
func (b Bookmark) HasTag(tag string) bool {
	return slices.Contains(b.Tags, tag)
}

func main() {
	b := NewBookmark(" Go公式 ", "https://go.dev/", "go", "公式")
	fmt.Println(b.ID, b.Title, b.URL, b.Tags)
	fmt.Println(b.HasTag("go"), b.HasTag("rust"))
}

// #endregion
