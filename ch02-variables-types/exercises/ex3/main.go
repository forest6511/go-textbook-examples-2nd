package main

import (
	"fmt"
	"strconv"
)

func main() {
	input := "1500"
	yen, err := strconv.Atoi(input)
	if err != nil {
		fmt.Println("数ではありません:", err)
		return
	}
	fmt.Println(yen*2, "円")
}
