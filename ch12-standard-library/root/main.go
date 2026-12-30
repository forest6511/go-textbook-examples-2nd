package main

import (
	"fmt"
	"os"
)

func main() {
	if err := os.MkdirAll("data", 0o700); err != nil {
		fmt.Println(err)
		return
	}
	root, err := os.OpenRoot("data")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer root.Close()

	fmt.Println(root.WriteFile("memo.txt", []byte("牛乳\n"), 0o600))
	_, err = root.ReadFile("../go.mod")
	fmt.Println(err)
}
