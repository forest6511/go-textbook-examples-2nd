package main

import (
	"errors"
	"fmt"
)

func discount(price, percent int) (int, error) {
	if percent < 0 || percent > 100 {
		return 0, errors.New("割引率は0から100までです")
	}
	return price * (100 - percent) / 100, nil
}

func main() {
	fmt.Println(discount(2000, 15))
	fmt.Println(discount(2000, 120))
}
