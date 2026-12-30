package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func printLines(r io.Reader) error {
	sc := bufio.NewScanner(r)
	for n := 1; sc.Scan(); n++ {
		fmt.Printf("%d: %s\n", n, sc.Text())
	}
	return sc.Err()
}

func main() {
	r := strings.NewReader("牛乳\n卵\nパン")
	if err := printLines(r); err != nil {
		fmt.Println("エラー:", err)
	}
}
