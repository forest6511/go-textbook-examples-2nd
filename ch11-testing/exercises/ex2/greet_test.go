package greet

import (
	"testing"
	"time"
)

type fakeClock struct{ hour int }

func (c fakeClock) Now() time.Time {
	return time.Date(2027, 1, 1, c.hour, 0, 0, 0, time.UTC)
}

func TestGreet(t *testing.T) {
	if got := Greet(fakeClock{11}); got != "おはようございます" {
		t.Errorf("11時: %q", got)
	}
	if got := Greet(fakeClock{12}); got != "こんにちは" {
		t.Errorf("12時: %q", got)
	}
}
