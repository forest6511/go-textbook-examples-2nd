package greet

import "time"

type Clock interface {
	Now() time.Time
}

func Greet(c Clock) string {
	if c.Now().Hour() < 12 {
		return "おはようございます"
	}
	return "こんにちは"
}
