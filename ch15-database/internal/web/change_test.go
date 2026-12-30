package web

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/bm/internal/bookmark"
)

// #region broken
// brokenStore は、List がいつも失敗する
type brokenStore struct {
	bookmark.Store
}

func (brokenStore) List(
	context.Context,
) ([]bookmark.Bookmark, error) {
	return nil, errors.New("disk I/O error: /secret/bookmarks.db")
}

// #endregion

// #region test
func TestInternalErrorIsHidden(t *testing.T) {
	r := httptest.NewRequestWithContext(t.Context(),
		http.MethodGet, "/api/bookmarks", nil)
	w := httptest.NewRecorder()
	New(brokenStore{}).ServeHTTP(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", w.Code)
	}
	if strings.Contains(w.Body.String(), "secret") {
		t.Errorf("内部の情報が出ている: %s", w.Body)
	}
}

// #endregion
