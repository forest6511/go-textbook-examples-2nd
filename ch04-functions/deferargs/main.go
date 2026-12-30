package main

import "fmt"

func main() {
	n := 1
	defer fmt.Println("引数で渡した値:", n)
	defer func() {
		fmt.Println("関数の中で読んだ値:", n)
	}()
	n = 100
}
