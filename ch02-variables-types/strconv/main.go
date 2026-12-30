package main

import (
	"fmt"
	"strconv"
)

func main() {
	n, err := strconv.Atoi("42")
	fmt.Println(n+1, err)

	_, err = strconv.Atoi("42円")
	if err != nil {
		fmt.Println("変換できない:", err)
	}

	s := strconv.Itoa(42)
	fmt.Println(s + "円")
}
