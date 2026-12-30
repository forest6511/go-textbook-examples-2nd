package web

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"example.com/bm/internal/store"
)

// #region client
type client struct {
	t   *testing.T
	srv *httptest.Server
}

func newClient(t *testing.T) client {
	t.Helper()
	name := filepath.Join(t.TempDir(), "test.db")
	s, err := store.OpenSQLite(t.Context(), name)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	return client{t: t, srv: httptest.NewTestServer(t, New(s))}
}

// #endregion

// #region do
// do は、ステータスコードを確かめ、本文を返す
func (c client) do(r *http.Request, want int) string {
	c.t.Helper()
	resp, err := c.srv.Client().Do(r)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	if resp.StatusCode != want {
		c.t.Fatalf("%s %s = %d, want %d\n%s",
			r.Method, r.URL.Path, resp.StatusCode, want, body)
	}
	return string(body)
}

// #endregion

// #region request
func (c client) request(
	method, path string, form url.Values,
) *http.Request {
	c.t.Helper()
	c.srv.Client() // URL を決める
	r, err := http.NewRequestWithContext(c.t.Context(), method,
		c.srv.URL+path, strings.NewReader(form.Encode()))
	if err != nil {
		c.t.Fatal(err)
	}
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return r
}

// #endregion

// #region story
func TestApp(t *testing.T) {
	c := newClient(t)
	post := func(path string, form url.Values, want int) string {
		t.Helper()
		return c.do(c.request("POST", path, form), want)
	}
	get := func(path string, want int) string {
		t.Helper()
		return c.do(c.request("GET", path, nil), want)
	}
	check := func(body, text string, want bool) {
		t.Helper()
		if got := strings.Contains(body, text); got != want {
			t.Errorf("%q があるか = %t, want %t", text, got, want)
		}
	}
	form := url.Values{"title": {"Go公式"},
		"url": {"https://go.dev/"}, "tags": {"go web"}}

	// #endregion
	// #region steps
	check(post("/bookmarks", form, 200), "Go公式", true)
	check(get("/?tag=web", 200), "Go公式", true)
	check(get("/?q=sql", 200), "Go公式", false)

	form.Set("title", "Go")
	check(post("/bookmarks/1", form, 200), "Go公式", false)
	check(get("/api/bookmarks", 200), `"title":"Go"`, true)

	form.Set("url", "javascript:alert(1)")
	check(post("/bookmarks/1", form, 400), "https://", true)

	post("/bookmarks/1/delete", nil, 200)
	get("/bookmarks/1/edit", 404)
}

// #endregion

// #region csrf
func TestCrossSiteIsRejected(t *testing.T) {
	c := newClient(t)
	r := c.request("POST", "/bookmarks/1/delete", nil)
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	c.do(r, http.StatusForbidden)
}

// #endregion
