package main

import (
	"fmt"
	"io"
	"os"
)

// 型パラメータを使わなくてよい
func writeGeneric[W io.Writer](w W, text string) error {
	_, err := io.WriteString(w, text)
	return err
}

// インターフェースで受け取れば十分
func write(w io.Writer, text string) error {
	_, err := io.WriteString(w, text)
	return err
}

func main() {
	fmt.Println(writeGeneric(os.Stdout, "A\n"))
	fmt.Println(write(os.Stdout, "B\n"))
}
