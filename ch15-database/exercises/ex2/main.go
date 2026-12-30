package main

import (
	"context"
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// #region rename
func rename(
	ctx context.Context, db *sql.DB, from, to string,
) (int64, error) {
	res, err := db.ExecContext(ctx,
		"UPDATE tags SET name = ? WHERE name = ?", to, from)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// #endregion

func main() {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE tags (name TEXT NOT NULL);
		INSERT INTO tags VALUES ('go'), ('web'), ('go')`)
	if err != nil {
		fmt.Println(err)
		return
	}
	ctx := context.Background()
	fmt.Println(rename(ctx, db, "go", "golang"))
	fmt.Println(rename(ctx, db, "rust", "go"))
}
