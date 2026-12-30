package web

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"example.com/bm/internal/store"
)

// #region send
func TestCreateFromForm(t *testing.T) {
	srv := httptest.NewTestServer(t, New(store.NewMemory()))
	client := srv.Client()
	form := url.Values{
		"title": {"<b>Go</b>"}, "url": {"https://go.dev/"},
	}
	resp, err := client.PostForm(srv.URL+"/bookmarks", form)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	// #endregion
	// #region check
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	path := resp.Request.URL.Path
	if resp.StatusCode != http.StatusOK || path != "/" {
		t.Errorf("%d %s", resp.StatusCode, path)
	}
	if !strings.Contains(string(body), "&lt;b&gt;Go&lt;/b&gt;") {
		t.Errorf("エスケープした題名が無い:\n%s", body)
	}
}

// #endregion
