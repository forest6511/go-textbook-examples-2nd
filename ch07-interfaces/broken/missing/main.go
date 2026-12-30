package main

import "fmt"

type Sender interface {
	Send(message string) error
}

type Mail struct{}

func (m Mail) Send(message string) { // error を返していない
	fmt.Println("メール:", message)
}

func main() {
	var s Sender = Mail{}
	fmt.Println(s)
}
