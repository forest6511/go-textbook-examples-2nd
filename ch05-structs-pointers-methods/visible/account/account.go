// Package account は、残高を持つ口座を扱います。
package account

// Account は口座です。
type Account struct {
	Owner   string
	balance int
}

// Deposit は、正の金額だけを残高に足します。
func (a *Account) Deposit(yen int) {
	if yen > 0 {
		a.balance += yen
	}
}

// Balance は残高を返します。
func (a *Account) Balance() int {
	return a.balance
}
