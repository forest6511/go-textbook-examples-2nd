package main

import "fmt"

type InputError struct {
	Field string
}

func (e *InputError) Error() string {
	return e.Field + "が正しくありません"
}

func check(age int) error {
	var e *InputError // まだ nil
	if age < 0 {
		e = &InputError{Field: "年齢"}
	}
	return e
}

func main() {
	err := check(20)
	fmt.Println(err == nil)
	fmt.Printf("%T\n", err)
}
