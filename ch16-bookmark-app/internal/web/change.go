package web

import "net/http"

// #region update
func (h *handler) apiUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	var in input
	if err := readJSON(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	b, err := h.store.Get(r.Context(), id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	b.Title, b.URL, b.Tags = in.Title, in.URL, in.Tags
	if err := h.store.Update(r.Context(), b); err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, r, http.StatusOK, b)
}

// #endregion

// #region delete
func (h *handler) apiDelete(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	if err := h.store.Delete(r.Context(), id); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// #endregion
