package main

import "fmt"

type Sender interface {
	Send(message string) error
}

type History struct {
	messages []string
}

func (h *History) Send(message string) error {
	h.messages = append(h.messages, message)
	return nil
}

func main() {
	var s Sender = History{}
	fmt.Println(s)
}
