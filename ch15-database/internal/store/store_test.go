package store

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"example.com/bm/internal/bookmark"
)

// #region helper
// mustAdd は、ブックマークを追加する。失敗したらテストを止める
func mustAdd(t *testing.T, s bookmark.Store, title string) bookmark.Bookmark {
	t.Helper()
	b, err := s.Add(t.Context(), bookmark.Bookmark{
		Title: title,
		URL:   "https://example.com/",
		Tags:  []string{"go"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// #endregion

// #region suite
// testStore は、どの bookmark.Store も守る決まりを確かめる
func testStore(t *testing.T, newStore func(t *testing.T) bookmark.Store) {
	t.Run("番号と一覧の順", func(t *testing.T) {
		testOrder(t, newStore(t))
	})
	t.Run("更新", func(t *testing.T) {
		testUpdate(t, newStore(t))
	})
	t.Run("エラー", func(t *testing.T) {
		testErrors(t, newStore(t))
	})
	t.Run("コピー", func(t *testing.T) {
		testCopy(t, newStore(t))
	})
}

// #endregion

// #region order
func testOrder(t *testing.T, s bookmark.Store) {
	for i := range 10 {
		mustAdd(t, s, fmt.Sprintf("ページ%d", i))
	}
	list, err := s.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 10 {
		t.Fatalf("件数 = %d, want 10", len(list))
	}
	for i := 1; i < len(list); i++ {
		if list[i-1].ID >= list[i].ID {
			t.Fatalf("番号 %d の次が %d", list[i-1].ID, list[i].ID)
		}
	}
}

// #endregion

// #region update
func testUpdate(t *testing.T, s bookmark.Store) {
	b := mustAdd(t, s, "前")
	b.Title = "後"
	if err := s.Update(t.Context(), b); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(t.Context(), b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "後" {
		t.Errorf("Title = %q, want 後", got.Title)
	}
}

// #endregion

// #region errors
func wantNotFound(t *testing.T, name string, err error) {
	t.Helper()
	if !errors.Is(err, bookmark.ErrNotFound) {
		t.Errorf("%s: err = %v, want ErrNotFound", name, err)
	}
}

func testErrors(t *testing.T, s bookmark.Store) {
	b := mustAdd(t, s, "消すページ")
	if err := s.Delete(t.Context(), b.ID); err != nil {
		t.Fatal(err)
	}
	_, err := s.Get(t.Context(), b.ID)
	wantNotFound(t, "Get", err)
	wantNotFound(t, "Update", s.Update(t.Context(), b))
	wantNotFound(t, "Delete", s.Delete(t.Context(), b.ID))

	_, err = s.Add(t.Context(), bookmark.Bookmark{URL: "https://example.com/"})
	e, ok := errors.AsType[*bookmark.InputError](err)
	if !ok || e.Field != "title" {
		t.Errorf("Add: err = %v, want title の InputError", err)
	}
}

// #endregion

// #region copy
// wantTag は、保存したタグが go のままかを確かめる
func wantTag(t *testing.T, s bookmark.Store, id int64) {
	t.Helper()
	b, err := s.Get(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(b.Tags, []string{"go"}) {
		t.Errorf("保存したタグ = %q, want go だけ", b.Tags)
	}
	clear(b.Tags) // 受け取った側で変更する
}

// #endregion

// #region copytest
func testCopy(t *testing.T, s bookmark.Store) {
	in := bookmark.Bookmark{Title: "A", URL: "https://example.com/"}
	in.Tags = []string{"go"}
	b, err := s.Add(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	clear(in.Tags)
	clear(b.Tags)
	wantTag(t, s, b.ID)
	wantTag(t, s, b.ID) // 1回目の Get で受け取ったタグは変更済み

	list, err := s.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range list {
		clear(v.Tags)
	}
	wantTag(t, s, b.ID)

	b.Tags = []string{"go"}
	if err := s.Update(t.Context(), b); err != nil {
		t.Fatal(err)
	}
	clear(b.Tags)
	wantTag(t, s, b.ID)
}

// #endregion
