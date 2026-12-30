package main

import "fmt"

type Book struct {
	Title string
	Price int
}

func main() {
	a := Book{Title: "Go入門", Price: 980}
	b := a
	b.Price = 500
	fmt.Println(a)
	fmt.Println(b)
	fmt.Println(a == b)
}
