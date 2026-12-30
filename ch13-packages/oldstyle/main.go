package main

import (
	"fmt"
	"strings"
)

func show(v interface{}) {
	fmt.Println(v)
}

func main() {
	for i := 0; i < 3; i++ {
		show(i)
	}
	line := "key=value"
	i := strings.Index(line, "=")
	if i >= 0 {
		show(line[:i])
	}
}
