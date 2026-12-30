package main

import (
	"fmt"
	"os"
	"strconv"
)

// #region limit
func loadLimit() (int, error) {
	s := os.Getenv("BM_LIMIT")
	if s == "" {
		return 3, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("BM_LIMIT: %w", err)
	}
	if n < 1 {
		return 0, fmt.Errorf("BM_LIMIT: %d は1以上ではありません", n)
	}
	return n, nil
}

// #endregion

func main() {
	fmt.Println(loadLimit())
}
