package main

import (
	"fmt"

	"github.com/forest6511/go-textbook-examples-2nd/ch05-structs-pointers-methods/visible/account"
)

func main() {
	a := account.Account{Owner: "佐藤"}
	a.Deposit(1000)
	a.Deposit(-500)
	fmt.Println(a.Owner, a.Balance())
}
