package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	a := "が"       // 1つの rune
	b := "か\u3099" // 「か」と濁点の2つの rune
	fmt.Println(a, b)
	fmt.Println(utf8.RuneCountInString(a), utf8.RuneCountInString(b))
	fmt.Println(a == b)
}
