package main

import (
	"context"
	"fmt"
	"time"
)

func fetch(ctx context.Context, wait time.Duration) (string, error) {
	select {
	case <-time.After(wait):
		return "OK", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func main() {
	ctx, cancel := context.WithTimeout(
		context.Background(), 300*time.Millisecond)
	defer cancel()

	fmt.Println(fetch(ctx, 100*time.Millisecond))
	fmt.Println(fetch(ctx, time.Second))
}
