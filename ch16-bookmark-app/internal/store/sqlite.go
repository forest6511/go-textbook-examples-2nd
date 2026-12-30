package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"

	_ "modernc.org/sqlite"

	"example.com/bm/internal/bookmark"
)

// #region open
const schema = `
CREATE TABLE IF NOT EXISTS bookmarks (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  title      TEXT NOT NULL,
  url        TEXT NOT NULL,
  created_at DATETIME NOT NULL
);
CREATE TABLE IF NOT EXISTS tags (
  bookmark_id INTEGER NOT NULL
              REFERENCES bookmarks (id) ON DELETE CASCADE,
  position    INTEGER NOT NULL,
  name        TEXT NOT NULL,
  PRIMARY KEY (bookmark_id, position)
);`

const options = "?_pragma=busy_timeout(5000)" +
	"&_pragma=foreign_keys(1)&_time_format=sqlite"

// #endregion

// #region type
// SQLite は、SQLite のデータベースに保存する
type SQLite struct {
	db *sql.DB
}

// OpenSQLite は、name を開き、表が無ければ作る
func OpenSQLite(ctx context.Context, name string) (*SQLite, error) {
	path := url.URL{Path: name}
	db, err := sql.Open("sqlite", "file:"+path.EscapedPath()+options)
	if err != nil {
		return nil, fmt.Errorf("データベースを開く: %w", err)
	}
	db.SetMaxOpenConns(1) // このプログラムの中では、順番に実行する
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return nil, errors.Join(
			fmt.Errorf("表を作る: %w", err), db.Close())
	}
	return &SQLite{db: db}, nil
}

func (s *SQLite) Close() error {
	return s.db.Close()
}

// #endregion

// #region tx
// inTx は、f の変更をすべて保存するか、すべて取り消す
func (s *SQLite) inTx(
	ctx context.Context, f func(tx *sql.Tx) error,
) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := f(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func insertTags(
	ctx context.Context, tx *sql.Tx, id int64, tags []string,
) error {
	for i, tag := range tags {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO tags (bookmark_id, position, name)
			VALUES (?, ?, ?)`, id, i, tag)
		if err != nil {
			return err
		}
	}
	return nil
}

// #endregion

// #region add
func (s *SQLite) Add(
	ctx context.Context, b bookmark.Bookmark,
) (bookmark.Bookmark, error) {
	if err := b.Validate(); err != nil {
		return bookmark.Bookmark{}, err
	}
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`INSERT INTO bookmarks (title, url, created_at)
			VALUES (?, ?, ?)`, b.Title, b.URL, b.CreatedAt)
		if err != nil {
			return err
		}
		if b.ID, err = res.LastInsertId(); err != nil {
			return err
		}
		return insertTags(ctx, tx, b.ID, b.Tags)
	})
	if err != nil {
		return bookmark.Bookmark{}, fmt.Errorf("追加する: %w", err)
	}
	return b, nil
}

// #endregion

// #region query
// query は、where に合うブックマークを番号の順に返す
func (s *SQLite) query(
	ctx context.Context, where string, args ...any,
) ([]bookmark.Bookmark, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT b.id, b.title, b.url, b.created_at, t.name
		FROM bookmarks b LEFT JOIN tags t ON t.bookmark_id = b.id
		`+where+` ORDER BY b.id, t.position`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []bookmark.Bookmark{}
	for rows.Next() {
		var b bookmark.Bookmark
		var tag sql.NullString
		err := rows.Scan(&b.ID, &b.Title, &b.URL, &b.CreatedAt, &tag)
		if err != nil {
			return nil, err
		}
		if n := len(list); n == 0 || list[n-1].ID != b.ID {
			list = append(list, b)
		}
		if last := &list[len(list)-1]; tag.Valid {
			last.Tags = append(last.Tags, tag.String)
		}
	}
	return list, rows.Err()
}

// #endregion

// #region read
func (s *SQLite) List(
	ctx context.Context,
) ([]bookmark.Bookmark, error) {
	return s.query(ctx, "")
}

func (s *SQLite) Get(
	ctx context.Context, id int64,
) (bookmark.Bookmark, error) {
	list, err := s.query(ctx, "WHERE b.id = ?", id)
	if err != nil {
		return bookmark.Bookmark{}, err
	}
	if len(list) == 0 {
		return bookmark.Bookmark{}, notFound(id)
	}
	return list[0], nil
}

func notFound(id int64) error {
	return fmt.Errorf("ID %d: %w", id, bookmark.ErrNotFound)
}

// #endregion

// #region change
// mustChange は、対象の行が無ければ ErrNotFound を返す
func mustChange(res sql.Result, id int64) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return notFound(id)
	}
	return nil
}

func (s *SQLite) Delete(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx,
		"DELETE FROM bookmarks WHERE id = ?", id)
	if err != nil {
		return err
	}
	return mustChange(res, id)
}

// #endregion

// #region update
func (s *SQLite) Update(
	ctx context.Context, b bookmark.Bookmark,
) error {
	if err := b.Validate(); err != nil {
		return err
	}
	return s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE bookmarks
			SET title = ?, url = ?, created_at = ? WHERE id = ?`,
			b.Title, b.URL, b.CreatedAt, b.ID)
		if err != nil {
			return err
		}
		if err := mustChange(res, b.ID); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx,
			"DELETE FROM tags WHERE bookmark_id = ?", b.ID)
		if err != nil {
			return err
		}
		return insertTags(ctx, tx, b.ID, b.Tags)
	})
}

// #endregion
