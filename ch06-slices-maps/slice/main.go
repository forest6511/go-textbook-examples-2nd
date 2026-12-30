package main

import "fmt"

func main() {
	langs := []string{"Go", "Rust"}
	fmt.Println(langs, "長さ:", len(langs))

	langs = append(langs, "Python")
	fmt.Println(langs, "長さ:", len(langs))
	fmt.Println("先頭:", langs[0])

	for i, lang := range langs {
		fmt.Println(i, lang)
	}
}
