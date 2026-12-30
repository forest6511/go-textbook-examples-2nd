package main

import (
	"errors"
	"fmt"
)

type ShortageError struct {
	Need, Have int
}

func (e *ShortageError) Error() string {
	return fmt.Sprintf("在庫不足: 必要 %d、在庫 %d", e.Need, e.Have)
}

func order(need, have int) error {
	if need > have {
		return &ShortageError{Need: need, Have: have}
	}
	return nil
}

func main() {
	err := fmt.Errorf("注文: %w", order(5, 3))
	if e, ok := errors.AsType[*ShortageError](err); ok {
		fmt.Println(err)
		fmt.Println("あと", e.Need-e.Have, "個足りません")
	}
}
