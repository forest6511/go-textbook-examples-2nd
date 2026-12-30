package main

import "fmt"

// #region print
func printTitles(s Store) error {
	list, err := s.List()
	if err != nil {
		return err
	}
	for _, b := range list {
		fmt.Println(b.ID, b.Title, b.Tags)
	}
	return nil
}

// #endregion

// #region main
func main() {
	s := NewMemoryStore()
	samples := []Bookmark{
		{Title: "Go公式", URL: "https://go.dev/", Tags: []string{"go"}},
		{Title: "標準ライブラリ", URL: "https://pkg.go.dev/std"},
	}
	for _, b := range samples {
		if _, err := s.Add(b); err != nil {
			fmt.Println("エラー:", err)
			return
		}
	}

	if err := printTitles(s); err != nil {
		fmt.Println("エラー:", err)
	}
	_, err := s.Get(99)
	fmt.Println("エラー:", err)
}

// #endregion
