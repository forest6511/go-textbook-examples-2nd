package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

// #region first
// first は、1行だけ読んで rows を閉じ忘れている
func first(ctx context.Context, db *sql.DB) (int, error) {
	rows, err := db.QueryContext(ctx, "SELECT 1 UNION SELECT 2")
	if err != nil {
		return 0, err
	}
	var n int
	if rows.Next() {
		err = rows.Scan(&n)
	}
	return n, err
}

// #endregion

// #region main
func main() {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	bg := context.Background()
	ctx, cancel := context.WithTimeout(bg, time.Second)
	defer cancel()
	for range 2 {
		n, err := first(ctx, db)
		fmt.Println(n, err, "使用中の接続:", db.Stats().InUse)
	}
}

// #endregion
