package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/bm/internal/store"
)

// #region cases
func TestAPIAdd(t *testing.T) {
	big := `{"title": "` + strings.Repeat("a", maxBody) + `"}`
	tests := []struct {
		name, body string
		want       int
	}{
		{"正しい", `{"title": "Go", "url": "https://go.dev/"}`, 201},
		{"タイトルが空", `{"url": "https://go.dev/"}`, 400},
		{"JSONではない", `title=Go`, 400},
		{"知らないキー", `{"titel": "Go"}`, 400},
		{"大きすぎる", big, 413},
	}
	// #endregion
	// #region run
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := New(store.NewMemory())
			body := strings.NewReader(tt.body)
			r := httptest.NewRequestWithContext(t.Context(),
				http.MethodPost, "/api/bookmarks", body)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tt.want {
				t.Errorf("status = %d, want %d", w.Code, tt.want)
			}
		})
	}
}

// #endregion
