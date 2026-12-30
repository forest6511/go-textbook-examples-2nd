package main

import (
	"fmt"
	"os"
)

func firstBytes(name string) (string, error) {
	f, err := os.Open(name)
	if err != nil {
		return "", err
	}
	defer f.Close() // この関数が終わるときに閉じる

	buf := make([]byte, 7)
	n, err := f.Read(buf)
	if err != nil {
		return "", err
	}
	return string(buf[:n]), nil
}

func main() {
	s, err := firstBytes("go.mod")
	fmt.Printf("%q %v\n", s, err)
}
