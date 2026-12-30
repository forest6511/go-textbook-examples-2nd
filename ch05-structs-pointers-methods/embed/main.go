package main

import "fmt"

type Item struct {
	Title string
	Price int
}

func (i Item) Label() string {
	return fmt.Sprintf("%s（%d円）", i.Title, i.Price)
}

type Book struct {
	Item  // 型の名前だけを書く
	Pages int
}

func main() {
	b := Book{Title: "Go入門", Price: 980, Pages: 320}
	fmt.Println(b.Title, b.Pages)
	fmt.Println(b.Label())

	item := b.Item // 埋め込んだ値を取り出す
	fmt.Println(item.Title)
}
