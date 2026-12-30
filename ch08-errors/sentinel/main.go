package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("見つかりません")

func find(id int) error {
	if id != 1 {
		return fmt.Errorf("ID %d を探す: %w", id, ErrNotFound)
	}
	return nil
}

func main() {
	err := find(99)
	fmt.Println(err)
	fmt.Println(err == ErrNotFound)
	fmt.Println(errors.Is(err, ErrNotFound))
}
