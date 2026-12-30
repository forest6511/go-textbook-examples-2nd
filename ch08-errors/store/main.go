package main

import (
	"errors"
	"fmt"
)

// #region main
func report(err error) {
	if e, ok := errors.AsType[*InputError](err); ok {
		fmt.Println("入力を直してください。項目:", e.Field)
		return
	}
	if errors.Is(err, ErrNotFound) {
		fmt.Println("ありません:", err)
		return
	}
	fmt.Println("結果:", err)
}

func main() {
	var s Store = NewMemoryStore()

	_, err := s.Add(Bookmark{Title: "Go公式", URL: "go.dev"})
	report(err)

	b, err := s.Add(Bookmark{Title: "Go公式", URL: "https://go.dev/"})
	report(err)

	b.Title = "Goの公式サイト"
	report(s.Update(b))
	report(s.Delete(b.ID))
	report(s.Delete(b.ID))
}

// #endregion
