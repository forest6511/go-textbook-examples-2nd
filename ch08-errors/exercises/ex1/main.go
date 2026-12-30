package main

import (
	"errors"
	"fmt"
)

var ErrEmpty = errors.New("空です")

func main() {
	a := fmt.Errorf("読む: %w", ErrEmpty)
	b := fmt.Errorf("読む: %v", ErrEmpty)

	fmt.Println(a)
	fmt.Println(b)
	fmt.Println(errors.Is(a, ErrEmpty), errors.Is(b, ErrEmpty))
}
