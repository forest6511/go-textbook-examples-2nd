// #region table
package shipping

import (
	"errors"
	"testing"
)

func TestFee(t *testing.T) {
	tests := []struct {
		name    string
		total   int
		want    int
		wantErr error
	}{
		{"0円", 0, 500, nil},
		{"無料の直前", 4999, 500, nil},
		{"ちょうど無料", 5000, 0, nil},
		{"負の数", -1, 0, ErrNegative},
	}
	// #endregion

	// #region loop
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Fee(tt.total)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Fee(%d) err = %v, want %v",
					tt.total, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Fee(%d) = %d, want %d",
					tt.total, got, tt.want)
			}
		})
	}
}

// #endregion
