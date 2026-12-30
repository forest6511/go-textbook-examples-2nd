package main

import "fmt"

type Book struct {
	Title string
	Price int
}

func main() {
	var b *Book
	fmt.Println(b == nil)
	fmt.Println(b.Title)
}
