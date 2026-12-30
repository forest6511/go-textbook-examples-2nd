package main

import "fmt"

type Book struct {
	Title string
	Price int
}

func (b Book) Label() string {
	return fmt.Sprintf("%s（%d円）", b.Title, b.Price)
}

func main() {
	b := Book{Title: "Go入門", Price: 980}
	fmt.Println(b.Label())
}
