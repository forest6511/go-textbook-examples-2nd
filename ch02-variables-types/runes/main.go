package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "Go言語"
	fmt.Println("バイト数:", len(s))
	fmt.Println("rune の数:", utf8.RuneCountInString(s))

	for i, r := range s {
		fmt.Println(i, string(r), r)
	}
}
