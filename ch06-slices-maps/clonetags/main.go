package main

import (
	"fmt"
	"slices"
)

type Bookmark struct {
	Title string
	Tags  []string
}

func main() {
	saved := []Bookmark{
		{Title: "Go公式", Tags: []string{"go", "docs"}},
	}
	copied := slices.Clone(saved)

	copied[0].Title = "変更後"
	copied[0].Tags[0] = "rust"
	fmt.Println("saved: ", saved)
	fmt.Println("copied:", copied)

	// タグの配列も分ける
	copied[0].Tags = slices.Clone(saved[0].Tags)
	copied[0].Tags[0] = "python"
	fmt.Println("saved: ", saved)
	fmt.Println("copied:", copied)
}
