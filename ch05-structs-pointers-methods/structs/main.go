package main

import "fmt"

type Book struct {
	Title string
	Price int
	Read  bool
}

func main() {
	b := Book{Title: "Go入門", Price: 980}
	b.Read = true
	fmt.Println(b.Title, b.Price)
	fmt.Printf("%+v\n", b)

	var empty Book
	fmt.Printf("%+v\n", empty)
}
