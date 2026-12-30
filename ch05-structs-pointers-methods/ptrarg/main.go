package main

import "fmt"

type Book struct {
	Title string
	Price int
}

func raise(b *Book) {
	b.Price += 100
}

func main() {
	b := Book{Title: "Go入門", Price: 980}
	raise(&b)
	fmt.Println(b.Price)
}
