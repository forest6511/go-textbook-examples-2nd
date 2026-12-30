package poll

import (
	"context"
	"time"
)

// Wait は、ready が true を返すまで1秒ごとに調べる
func Wait(ctx context.Context, ready func() bool) error {
	for !ready() {
		select {
		case <-time.After(time.Second):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}
