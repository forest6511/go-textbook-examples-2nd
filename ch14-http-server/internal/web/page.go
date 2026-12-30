package web

import (
	"bytes"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"example.com/bm/internal/bookmark"
)

// #region template
const pageHTML = `<!doctype html>
<html lang="ja">
<meta charset="utf-8">
<title>ブックマーク</title>
<h1>ブックマーク</h1>
{{with .Error}}<p>入力エラー: {{.}}</p>{{end}}
<form method="post" action="/bookmarks">
  <p>タイトル <input name="title" value="{{.Title}}"></p>
  <p>URL <input name="url" value="{{.URL}}"></p>
  <p>タグ <input name="tags" value="{{.Tags}}"></p>
  <button>追加</button>
</form>
<ul>
{{range .Bookmarks}}
<li><a href="{{.URL}}">{{.Title}}</a> {{.Tags}}</li>
{{else}}
<li>まだありません</li>
{{end}}
</ul>
</html>
`

var page = template.Must(template.New("page").Parse(pageHTML))

type pageData struct {
	Error, Title, URL, Tags string
	Bookmarks               []bookmark.Bookmark
}

// #endregion

// #region render
func (h *handler) render(
	w http.ResponseWriter, r *http.Request, status int, d pageData,
) {
	list, err := h.store.List(r.Context())
	if err != nil {
		pageError(w, r, err)
		return
	}
	d.Bookmarks = list
	var buf bytes.Buffer
	if err := page.Execute(&buf, d); err != nil {
		pageError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := buf.WriteTo(w); err != nil {
		slog.Warn("応答を送れない", "err", err)
	}
}

func pageError(w http.ResponseWriter, r *http.Request, err error) {
	status, message := errorStatus(r, err)
	http.Error(w, message, status)
}

// #endregion

// #region index
func (h *handler) index(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, http.StatusOK, pageData{})
}

// #endregion

// #region create
func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	if err := r.ParseForm(); err != nil {
		pageError(w, r, bodyError(err))
		return
	}
	d := pageData{Title: r.FormValue("title"),
		URL: r.FormValue("url"), Tags: r.FormValue("tags")}
	_, err := h.store.Add(r.Context(), bookmark.Bookmark{
		Title: d.Title, URL: d.URL, Tags: strings.Fields(d.Tags),
		CreatedAt: time.Now(),
	})
	// #endregion
	// #region result
	if e, ok := errors.AsType[*bookmark.InputError](err); ok {
		d.Error = e.Error()
		h.render(w, r, http.StatusBadRequest, d)
		return
	}
	if err != nil {
		pageError(w, r, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// #endregion
