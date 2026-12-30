package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	r := strings.NewReader("Go言語の教科書\n")
	n, err := io.Copy(os.Stdout, r)
	fmt.Println(n, err)
}
