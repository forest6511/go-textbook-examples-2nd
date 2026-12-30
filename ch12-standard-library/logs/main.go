package main

import (
	"log/slog"
	"os"
)

func main() {
	h := slog.NewJSONHandler(os.Stdout, nil)
	logger := slog.New(h)

	logger.Info("保存した", "id", 12, "title", "Go公式")
	logger.Error("保存できない", "err", os.ErrPermission)
}
