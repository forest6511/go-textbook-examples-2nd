package shipping

import "testing"

func TestFee(t *testing.T) {
	got := Fee(5000)
	want := 0
	if got != want {
		t.Errorf("Fee(5000) = %d, want %d", got, want)
	}
}
