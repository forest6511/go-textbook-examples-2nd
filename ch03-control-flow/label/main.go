package main

import "fmt"

func main() {
search:
	for a := 1; a <= 9; a++ {
		for b := 1; b <= 9; b++ {
			if a*b == 42 {
				fmt.Println(a, "x", b)
				break search // 外側の for を抜ける
			}
		}
	}
	fmt.Println("終わり")
}
