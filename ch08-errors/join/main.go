package main

import (
	"errors"
	"fmt"
)

func validate(name string, age int) error {
	var errs []error
	if name == "" {
		errs = append(errs, errors.New("名前を入力してください"))
	}
	if age < 0 {
		errs = append(errs, errors.New("年齢は0以上にしてください"))
	}
	return errors.Join(errs...)
}

func main() {
	fmt.Println(validate("", -1))
	fmt.Println(validate("佐藤", 30) == nil)
}
