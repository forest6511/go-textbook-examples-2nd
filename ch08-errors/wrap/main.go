// #region load
package main

import (
	"fmt"
	"os"
	"strconv"
)

func load(port, timeout string) (int, int, error) {
	p, err := strconv.Atoi(port)
	if err != nil {
		return 0, 0, fmt.Errorf("ポート番号を読む: %w", err)
	}
	t, err := strconv.Atoi(timeout)
	if err != nil {
		return 0, 0, fmt.Errorf("待ち時間を読む: %w", err)
	}
	return p, t, nil
}

// #endregion

// #region use
func start() error {
	_, _, err := load("8080", "3O")
	if err != nil {
		return fmt.Errorf("設定を読み込む: %w", err)
	}
	return nil
}

func main() {
	if err := start(); err != nil {
		fmt.Fprintln(os.Stderr, "エラー:", err)
		os.Exit(1)
	}
}

// #endregion
