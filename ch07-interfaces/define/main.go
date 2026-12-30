// #region types
package main

import "fmt"

type Sender interface {
	Send(message string) error
}

type Console struct{}

func (c Console) Send(message string) error {
	fmt.Println("画面:", message)
	return nil
}

type History struct {
	messages []string
}

func (h *History) Send(message string) error {
	h.messages = append(h.messages, message)
	return nil
}

// #endregion

// #region use
func notify(s Sender, name string) error {
	return s.Send(name + "さん、発送しました")
}

func main() {
	if err := notify(Console{}, "佐藤"); err != nil {
		fmt.Println("エラー:", err)
	}

	h := &History{}
	if err := notify(h, "鈴木"); err != nil {
		fmt.Println("エラー:", err)
	}
	fmt.Println("記録:", h.messages)
}

// #endregion
