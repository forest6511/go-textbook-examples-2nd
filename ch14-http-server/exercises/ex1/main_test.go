package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAdd(t *testing.T) {
	tests := []struct {
		target string
		code   int
		body   string
	}{
		{"/add?a=3&b=4", 200, "7\n"},
		{"/add?a=3", 400, "整数にしてください\n"},
		{"/add?a=3&b=x", 400, "整数にしてください\n"},
	}
	for _, tt := range tests {
		t.Run(tt.target, func(t *testing.T) {
			r := httptest.NewRequestWithContext(t.Context(),
				http.MethodGet, tt.target, nil)
			w := httptest.NewRecorder()
			add(w, r)
			if w.Code != tt.code || w.Body.String() != tt.body {
				t.Errorf("%d %q", w.Code, w.Body)
			}
		})
	}
}
