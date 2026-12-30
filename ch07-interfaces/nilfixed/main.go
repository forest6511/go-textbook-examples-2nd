package main

import "fmt"

type InputError struct {
	Field string
}

func (e *InputError) Error() string {
	return e.Field + "が正しくありません"
}

func check(age int) error {
	if age < 0 {
		return &InputError{Field: "年齢"}
	}
	return nil
}

func main() {
	fmt.Println(check(20) == nil)
	fmt.Println(check(-1))
}
