package main

import (
	"fmt"
	"os"
)

func run() error {
	text := []byte("牛乳\n卵\n")
	if err := os.WriteFile("memo.txt", text, 0o600); err != nil {
		return fmt.Errorf("メモを書く: %w", err)
	}
	data, err := os.ReadFile("memo.txt")
	if err != nil {
		return fmt.Errorf("メモを読む: %w", err)
	}
	fmt.Print(string(data))
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "エラー:", err)
		os.Exit(1)
	}
}
