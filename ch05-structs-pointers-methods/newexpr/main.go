package main

import "fmt"

type Book struct {
	Title string
	Price *int // nil なら価格は未定
}

func show(b Book) {
	if b.Price == nil {
		fmt.Println(b.Title, "価格未定")
		return
	}
	fmt.Println(b.Title, *b.Price, "円")
}

func main() {
	show(Book{Title: "Go入門", Price: new(980)})
	show(Book{Title: "Go実践"})
}
