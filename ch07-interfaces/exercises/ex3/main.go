package main

import (
	"errors"
	"fmt"
)

type Sender interface {
	Send(message string) error
}

func notify(s Sender, name string) error {
	return s.Send(name + "さん、発送しました")
}

// failing は、必ず失敗する Sender
type failing struct{}

func (failing) Send(message string) error {
	return errors.New("つながりません")
}

func main() {
	fmt.Println(notify(failing{}, "佐藤"))
}
