package web

import (
	"net/http"
	"strconv"
	"time"

	"example.com/bm/internal/bookmark"
)

// #region read
func (h *handler) apiList(w http.ResponseWriter, r *http.Request) {
	list, err := h.store.List(r.Context())
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, r, http.StatusOK, list)
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, &bookmark.InputError{
			Field: "id", Reason: "整数ではありません",
		}
	}
	return id, nil
}

// #endregion

// #region get
func (h *handler) apiGet(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	b, err := h.store.Get(r.Context(), id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, r, http.StatusOK, b)
}

// #endregion

// #region add
// input は、クライアントが決められる項目だけを持つ
type input struct {
	Title string   `json:"title"`
	URL   string   `json:"url"`
	Tags  []string `json:"tags"`
}

func (h *handler) apiAdd(w http.ResponseWriter, r *http.Request) {
	var in input
	if err := readJSON(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	b, err := h.store.Add(r.Context(), bookmark.Bookmark{
		Title: in.Title, URL: in.URL, Tags: in.Tags,
		CreatedAt: time.Now(),
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, r, http.StatusCreated, b)
}

// #endregion
