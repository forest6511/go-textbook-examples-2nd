package linecount

import (
	"fmt"
	"io"
	"strings"
)

// Count は改行の数を返す
func Count(r io.Reader) (int, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return 0, fmt.Errorf("行を数える: %w", err)
	}
	return strings.Count(string(data), "\n"), nil
}
