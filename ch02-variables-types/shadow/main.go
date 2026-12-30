package main

import "fmt"

func main() {
	total := 100
	if total > 50 {
		total := total * 2 // 新しい変数を作っている
		fmt.Println("中:", total)
	}
	fmt.Println("外:", total)
}
