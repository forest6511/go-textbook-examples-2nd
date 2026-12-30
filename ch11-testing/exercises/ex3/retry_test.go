package retry

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestDo(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		calls := 0
		err := Do(func() error {
			calls++
			return errors.New("失敗")
		})
		if err == nil || calls != 3 {
			t.Errorf("err = %v, calls = %d, want 3回", err, calls)
		}
		if got := time.Since(start); got != 20*time.Second {
			t.Errorf("待った時間 = %v, want 20s", got)
		}
	})
}
