package web

import (
	"encoding/json/v2"
	"errors"
	"log/slog"
	"net/http"

	"example.com/bm/internal/bookmark"
)

// #region write
const internalError = "サーバー内部のエラー"

func writeJSON(
	w http.ResponseWriter, r *http.Request, status int, v any,
) {
	data, err := json.Marshal(v)
	if err != nil {
		slog.ErrorContext(r.Context(), "JSONにできない", "err", err)
		http.Error(w, internalError, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(append(data, '\n')); err != nil {
		slog.WarnContext(r.Context(), "応答を送れない", "err", err)
	}
}

// #endregion

// #region error
// errorStatus は、ステータスコードと外に見せる文を選ぶ
func errorStatus(r *http.Request, err error) (int, string) {
	if e, ok := errors.AsType[*bookmark.InputError](err); ok {
		return http.StatusBadRequest, e.Error()
	}
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		return http.StatusRequestEntityTooLarge, "大きすぎます"
	}
	if errors.Is(err, bookmark.ErrNotFound) {
		return http.StatusNotFound, "見つかりません"
	}
	slog.ErrorContext(r.Context(), "処理に失敗した", "err", err)
	return http.StatusInternalServerError, internalError
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	status, message := errorStatus(r, err)
	writeJSON(w, r, status, map[string]string{"error": message})
}

// #endregion

// #region read
const maxBody = 64 * 1024 // 64KB

func readJSON(w http.ResponseWriter, r *http.Request, v any) error {
	body := http.MaxBytesReader(w, r.Body, maxBody)
	strict := json.RejectUnknownMembers(true)
	err := json.UnmarshalRead(body, v, strict)
	if err != nil {
		return bodyError(err)
	}
	return nil
}

// bodyError は、大きすぎるとき以外を、入力のエラーに変える
func bodyError(err error) error {
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		return err
	}
	return &bookmark.InputError{Field: "body", Reason: "読めません"}
}

// #endregion
