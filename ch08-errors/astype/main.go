// #region type
package main

import (
	"errors"
	"fmt"
)

type InputError struct {
	Field  string
	Reason string
}

func (e *InputError) Error() string {
	return e.Field + ": " + e.Reason
}

func register(age int) error {
	if age < 0 {
		return &InputError{Field: "年齢", Reason: "0以上で入力"}
	}
	return nil
}

// #endregion

// #region use
func signUp(age int) error {
	if err := register(age); err != nil {
		return fmt.Errorf("登録: %w", err)
	}
	return nil
}

func main() {
	err := signUp(-1)
	fmt.Println(err)

	if e, ok := errors.AsType[*InputError](err); ok {
		fmt.Println("直してほしい項目:", e.Field)
	}
}

// #endregion
