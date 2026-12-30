package main

import "fmt"

func main() {
	var a []int  // nil スライス
	b := []int{} // 空スライス
	fmt.Println(a == nil, len(a), a)
	fmt.Println(b == nil, len(b), b)

	a = append(a, 1) // nil のままでも足せる
	fmt.Println(a)
}
