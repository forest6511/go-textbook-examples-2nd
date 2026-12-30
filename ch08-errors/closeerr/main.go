package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

func save(name, text string) (err error) {
	f, err := os.Create(name)
	if err != nil {
		return fmt.Errorf("保存先を作る: %w", err)
	}
	defer func() {
		err = errors.Join(err, f.Close())
	}()

	if _, err := io.WriteString(f, text); err != nil {
		return fmt.Errorf("書き込む: %w", err)
	}
	return nil
}

func main() {
	fmt.Println(save(os.DevNull, "メモ"))
	fmt.Println(save("no-such-dir/memo.txt", "メモ"))
}
