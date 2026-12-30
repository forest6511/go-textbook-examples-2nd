package web

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"example.com/bm/internal/bookmark"
)

// #region render
func render(
	w http.ResponseWriter, r *http.Request,
	status int, name string, data any,
) {
	var buf bytes.Buffer
	if err := pages.ExecuteTemplate(&buf, name, data); err != nil {
		pageError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := buf.WriteTo(w); err != nil {
		slog.WarnContext(r.Context(), "応答を送れない", "err", err)
	}
}

func pageError(w http.ResponseWriter, r *http.Request, err error) {
	status, message := errorStatus(r, err)
	http.Error(w, message, status)
}

// #endregion

// #region index
type listData struct {
	Query     bookmark.Query
	Bookmarks []bookmark.Bookmark
}

// find は、URL の tag と q で絞り込んだ一覧を返す。画面と API で使う
func (h *handler) find(
	r *http.Request,
) ([]bookmark.Bookmark, bookmark.Query, error) {
	v := r.URL.Query()
	q := bookmark.Query{Tag: v.Get("tag"), Text: v.Get("q")}
	list, err := h.store.List(r.Context())
	if err != nil {
		return nil, q, err
	}
	return bookmark.Filter(list, q), q, nil
}

func (h *handler) index(w http.ResponseWriter, r *http.Request) {
	list, q, err := h.find(r)
	if err != nil {
		pageError(w, r, err)
		return
	}
	render(w, r, http.StatusOK, "index.html", listData{q, list})
}

// #endregion

// #region form
// formData は、フォームに表示する値。ID が 0 なら追加、ほかは編集
type formData struct {
	ID                      int64
	Title, URL, Tags, Error string
}

func readForm(
	w http.ResponseWriter, r *http.Request,
) (formData, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	if err := r.ParseForm(); err != nil {
		return formData{}, bodyError(err)
	}
	return formData{Title: r.FormValue("title"),
		URL: r.FormValue("url"), Tags: r.FormValue("tags")}, nil
}

// #endregion

// #region finish
// finish は、保存できたら一覧に移動し、入力の誤りならフォームに戻す
func finish(
	w http.ResponseWriter, r *http.Request, d formData, err error,
) {
	if e, ok := errors.AsType[*bookmark.InputError](err); ok {
		d.Error = e.Error()
		render(w, r, http.StatusBadRequest, "form.html", d)
		return
	}
	if err != nil {
		pageError(w, r, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// #endregion

// #region create
func (h *handler) newForm(w http.ResponseWriter, r *http.Request) {
	render(w, r, http.StatusOK, "form.html", formData{})
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	d, err := readForm(w, r)
	if err != nil {
		pageError(w, r, err)
		return
	}
	_, err = h.store.Add(r.Context(), bookmark.Bookmark{
		Title: d.Title, URL: d.URL, Tags: strings.Fields(d.Tags),
		CreatedAt: time.Now(),
	})
	finish(w, r, d, err)
}

// #endregion

// #region edit
// target は、URL の番号のブックマークを読む
func (h *handler) target(
	r *http.Request,
) (bookmark.Bookmark, error) {
	id, err := pathID(r)
	if err != nil {
		return bookmark.Bookmark{}, err
	}
	return h.store.Get(r.Context(), id)
}

func (h *handler) editForm(w http.ResponseWriter, r *http.Request) {
	b, err := h.target(r)
	if err != nil {
		pageError(w, r, err)
		return
	}
	render(w, r, http.StatusOK, "form.html", formData{
		ID: b.ID, Title: b.Title, URL: b.URL,
		Tags: strings.Join(b.Tags, " "),
	})
}

// #endregion

// #region update
func (h *handler) update(w http.ResponseWriter, r *http.Request) {
	d, err := readForm(w, r)
	if err != nil {
		pageError(w, r, err)
		return
	}
	b, err := h.target(r)
	if err != nil {
		pageError(w, r, err)
		return
	}
	d.ID = b.ID
	b.Title, b.URL, b.Tags = d.Title, d.URL, strings.Fields(d.Tags)
	finish(w, r, d, h.store.Update(r.Context(), b))
}

// #endregion

// #region remove
func (h *handler) remove(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err == nil {
		err = h.store.Delete(r.Context(), id)
	}
	if err != nil {
		pageError(w, r, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// #endregion
