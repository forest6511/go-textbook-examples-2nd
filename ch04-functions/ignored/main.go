package main

import (
	"fmt"
	"strconv"
)

func main() {
	n, _ := strconv.Atoi("12O") // 数字の0ではなく英字のO
	fmt.Println("注文数:", n)
}
