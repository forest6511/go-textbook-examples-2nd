package poll

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestWaitTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Hour)
		defer cancel()

		start := time.Now()
		err := Wait(ctx, func() bool { return false })
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("err = %v, want 時間切れ", err)
		}
		if got := time.Since(start); got != time.Hour {
			t.Errorf("待った時間 = %v, want 1時間", got)
		}
	})
}
