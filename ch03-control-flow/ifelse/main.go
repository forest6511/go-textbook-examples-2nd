package main

import "fmt"

func main() {
	score := 72
	if score >= 80 {
		fmt.Println("合格（優）")
	} else if score >= 60 {
		fmt.Println("合格")
	} else {
		fmt.Println("不合格")
	}
}
