// #region new
package main

import (
	"errors"
	"fmt"
)

type Book struct {
	Title string
	Price int
}

// NewBook は、値を確かめてから Book を作る
func NewBook(title string, price int) (*Book, error) {
	if title == "" {
		return nil, errors.New("書名がありません")
	}
	if price < 0 {
		return nil, errors.New("価格は0以上にしてください")
	}
	return &Book{Title: title, Price: price}, nil
}

// #endregion

// #region use
func main() {
	b, err := NewBook("Go入門", 980)
	if err != nil {
		fmt.Println("エラー:", err)
		return
	}
	fmt.Println(b.Title, b.Price)

	_, err = NewBook("", 980)
	fmt.Println("エラー:", err)
}

// #endregion
