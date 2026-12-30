package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	_ "modernc.org/sqlite"
)

// #region add
const schema = `CREATE TABLE bookmarks (
  id    INTEGER PRIMARY KEY AUTOINCREMENT,
  title TEXT NOT NULL
)`

func add(
	ctx context.Context, db *sql.DB, title string,
) (int64, error) {
	res, err := db.ExecContext(ctx,
		"INSERT INTO bookmarks (title) VALUES (?)", title)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// #endregion

// #region read
func get(ctx context.Context, db *sql.DB, id int64) (string, error) {
	var title string
	err := db.QueryRowContext(ctx,
		"SELECT title FROM bookmarks WHERE id = ?", id).Scan(&title)
	return title, err
}

func list(ctx context.Context, db *sql.DB) ([]string, error) {
	rows, err := db.QueryContext(ctx,
		"SELECT title FROM bookmarks ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var titles []string
	for rows.Next() {
		var title string
		if err := rows.Scan(&title); err != nil {
			return nil, err
		}
		titles = append(titles, title)
	}
	return titles, rows.Err()
}

// #endregion

// #region main
func run(ctx context.Context) error {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1) // :memory: は接続ごとに別になるため

	if _, err := db.ExecContext(ctx, schema); err != nil {
		return err
	}
	for _, title := range []string{"Go公式", "標準ライブラリ"} {
		id, err := add(ctx, db, title)
		fmt.Println("追加:", id, err)
	}
	fmt.Println(get(ctx, db, 1))
	_, err = get(ctx, db, 9)
	fmt.Println(err, errors.Is(err, sql.ErrNoRows))
	fmt.Println(list(ctx, db))
	return nil
}

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Println("エラー:", err)
	}
}

// #endregion
