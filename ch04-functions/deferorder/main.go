package main

import "fmt"

func main() {
	defer fmt.Println("1番目に予約")
	defer fmt.Println("2番目に予約")
	defer fmt.Println("3番目に予約")
	fmt.Println("本体の処理")
}
