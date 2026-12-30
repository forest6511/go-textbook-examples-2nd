// #region type
package main

import (
	"errors"
	"fmt"
)

type Wallet struct {
	balance int
}

func (w *Wallet) Deposit(yen int) error {
	if yen <= 0 {
		return errors.New("金額は1円以上にしてください")
	}
	w.balance += yen
	return nil
}

func (w *Wallet) Pay(yen int) error {
	if yen <= 0 {
		return errors.New("金額は1円以上にしてください")
	}
	if yen > w.balance {
		return errors.New("残高が足りません")
	}
	w.balance -= yen
	return nil
}

// #endregion

// #region use
func main() {
	var w Wallet
	err := w.Deposit(1000)
	fmt.Println(err, w.balance)

	err = w.Pay(300)
	fmt.Println(err, w.balance)

	err = w.Pay(900)
	fmt.Println(err, w.balance)
}

// #endregion
