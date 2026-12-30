package leap

import "testing"

func TestIsLeap(t *testing.T) {
	tests := []struct {
		name string
		year int
		want bool
	}{
		{"4で割り切れない", 2027, false},
		{"4で割り切れる", 2028, true},
		{"100で割り切れる", 2100, false},
		{"400で割り切れる", 2000, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsLeap(tt.year); got != tt.want {
				t.Errorf("IsLeap(%d) = %t, want %t",
					tt.year, got, tt.want)
			}
		})
	}
}
