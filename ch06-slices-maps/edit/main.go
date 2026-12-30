package main

import (
	"fmt"
	"slices"
)

func main() {
	langs := []string{"Go", "Rust", "Python"}

	langs = slices.Insert(langs, 1, "Zig") // 添字1の位置に入れる
	fmt.Println(langs)

	langs = slices.Delete(langs, 0, 2) // 添字0から、2の手前まで消す
	fmt.Println(langs)
}
