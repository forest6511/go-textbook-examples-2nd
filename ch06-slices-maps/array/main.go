package main

import "fmt"

func main() {
	a := [3]int{10, 20, 30}
	b := a // 3つの要素がすべてコピーされる
	b[0] = 99

	fmt.Println("a:", a)
	fmt.Println("b:", b)
}
