package main

import (
	"fmt"
	"strconv"
)

func main() {
	if n, err := strconv.Atoi("42"); err != nil {
		fmt.Println("変換できない:", err)
	} else {
		fmt.Println("2倍:", n*2)
	}
	// ここでは n も err も使えない
}
