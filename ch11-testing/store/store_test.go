package main

import (
	"errors"
	"testing"
)

// #region helper
// mustAdd は、ブックマークを追加する。失敗したらテストを止める
func mustAdd(t *testing.T, s Store, title string) Bookmark {
	t.Helper()
	b, err := s.Add(t.Context(), Bookmark{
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
// testStore は、どの Store も守る決まりを確かめる
func testStore(t *testing.T, newStore func(t *testing.T) Store) {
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

func testOrder(t *testing.T, s Store) {
	a, b := mustAdd(t, s, "A"), mustAdd(t, s, "B")
	if a.ID == b.ID {
		t.Errorf("番号が重なった: %d", a.ID)
	}
	list, err := s.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].ID >= list[1].ID {
		t.Errorf("一覧が番号の順ではない: %v", list)
	}
}

// #endregion

// #region update
func testUpdate(t *testing.T, s Store) {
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
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("%s: err = %v, want ErrNotFound", name, err)
	}
}

func testErrors(t *testing.T, s Store) {
	b := mustAdd(t, s, "消すページ")
	if err := s.Delete(t.Context(), b.ID); err != nil {
		t.Fatal(err)
	}
	_, err := s.Get(t.Context(), b.ID)
	wantNotFound(t, "Get", err)
	wantNotFound(t, "Update", s.Update(t.Context(), b))
	wantNotFound(t, "Delete", s.Delete(t.Context(), b.ID))

	_, err = s.Add(t.Context(), Bookmark{URL: "https://example.com/"})
	e, ok := errors.AsType[*InputError](err)
	if !ok || e.Field != "title" {
		t.Errorf("Add: err = %v, want title の InputError", err)
	}
}

// #endregion

// #region copy
func testCopy(t *testing.T, s Store) {
	b := mustAdd(t, s, "A")
	b.Tags[0] = "渡した側で変更"
	for range 2 {
		got, err := s.Get(t.Context(), b.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Tags[0] != "go" {
			t.Errorf("保存したタグが変わった: %v", got.Tags)
		}
		got.Tags[0] = "受け取った側で変更"
	}
}

// #endregion
