package bookmark

import "testing"

func TestValidateTags(t *testing.T) {
	for tag, ok := range map[string]bool{
		"go": true, "": false, "go web": false, " go": false,
	} {
		b := Bookmark{Title: "Go", URL: "https://go.dev/"}
		b.Tags = []string{tag}
		if got := b.Validate() == nil; got != ok {
			t.Errorf("%q が正しいか = %t, want %t", tag, got, ok)
		}
	}
}
