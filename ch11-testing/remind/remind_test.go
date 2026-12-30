// #region fake
package remind

import (
	"errors"
	"slices"
	"testing"
)

type fakeSender struct {
	sent []string
	err  error
}

func (f *fakeSender) Send(to, message string) error {
	if f.err != nil {
		return f.err
	}
	f.sent = append(f.sent, to)
	return nil
}

// #endregion

// #region test
func TestRemind(t *testing.T) {
	f := &fakeSender{}
	names := []string{"佐藤", "鈴木"}
	if err := Remind(f, names); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(f.sent, names) {
		t.Errorf("sent = %v, want %v", f.sent, names)
	}
}

func TestRemindError(t *testing.T) {
	errDown := errors.New("つながりません")
	err := Remind(&fakeSender{err: errDown}, []string{"佐藤"})
	if !errors.Is(err, errDown) {
		t.Errorf("err = %v, want %v", err, errDown)
	}
}

// #endregion
