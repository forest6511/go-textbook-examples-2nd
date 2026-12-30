package main

import "fmt"

var appName = "bookmarks" // 関数の外では var を使う

func main() {
	var count int   // 型だけを書く
	var price = 980 // 値から型が決まる
	title := "Go入門" // 関数の中だけの短い書き方
	fmt.Println(appName, count, price, title)

	count = 5 // 値を入れ直す
	fmt.Println(count)
}
