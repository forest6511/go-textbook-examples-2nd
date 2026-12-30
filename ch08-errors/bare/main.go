package main

import (
	"fmt"
	"strconv"
)

func load(port, timeout string) (int, int, error) {
	p, err := strconv.Atoi(port)
	if err != nil {
		return 0, 0, err
	}
	t, err := strconv.Atoi(timeout)
	if err != nil {
		return 0, 0, err
	}
	return p, t, nil
}

func main() {
	_, _, err := load("8080", "3O")
	fmt.Println("エラー:", err)
}
