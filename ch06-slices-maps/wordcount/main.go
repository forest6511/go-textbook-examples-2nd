package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// #region count
type Word struct {
	Text  string
	Count int
}

func countWords(text string) []Word {
	counts := map[string]int{}
	for _, w := range strings.Fields(text) {
		counts[w]++ // 無いキーは 0 から始まる
	}

	words := make([]Word, 0, len(counts))
	for w, n := range counts {
		words = append(words, Word{Text: w, Count: n})
	}
	slices.SortFunc(words, compareWords)
	return words
}

// #endregion

// #region compare
func compareWords(a, b Word) int {
	return cmp.Or(
		cmp.Compare(b.Count, a.Count), // 回数の多い順
		cmp.Compare(a.Text, b.Text),   // 同じ回数なら文字の順
	)
}

// #endregion

// #region main
func main() {
	text := "go run go build go test build"
	for _, w := range countWords(text) {
		fmt.Println(w.Count, w.Text)
	}
}

// #endregion
