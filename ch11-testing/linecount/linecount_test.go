// #region helper
package linecount

import (
	"os"
	"path/filepath"
	"testing"
)

// openFile は、text を書いた一時ファイルを開いて返す
func openFile(t *testing.T, text string) *os.File {
	t.Helper()
	name := filepath.Join(t.TempDir(), "memo.txt")
	if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

// #endregion

// #region test
func TestCount(t *testing.T) {
	f := openFile(t, "牛乳\n卵\n")
	got, err := Count(f)
	if err != nil {
		t.Fatal(err)
	}
	if got != 2 {
		t.Errorf("Count = %d, want 2", got)
	}
}

// #endregion
