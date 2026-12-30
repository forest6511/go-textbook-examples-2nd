package main

import "fmt"

func main() {
	score := 72
	switch {
	case score >= 80:
		fmt.Println("合格（優）")
	case score >= 60:
		fmt.Println("合格")
	default:
		fmt.Println("不合格")
	}
}
