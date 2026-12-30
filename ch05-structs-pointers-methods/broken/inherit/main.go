package main

import "fmt"

type Item struct {
	Title string
}

type Book struct {
	Item
	Pages int
}

func show(i Item) {
	fmt.Println(i.Title)
}

func main() {
	b := Book{Title: "Go入門", Pages: 320}
	show(b)
}
