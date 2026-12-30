package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// #region save
type execer interface {
	Exec(query string, args ...any) (sql.Result, error)
}

// save の2つ目の INSERT は、NULL を入れるので失敗する
func save(e execer) error {
	_, err := e.Exec("INSERT INTO bookmarks (title) VALUES ('Go')")
	if err != nil {
		return err
	}
	_, err = e.Exec("INSERT INTO tags (name) VALUES (NULL)")
	return err
}

func saveInTx(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() // Commit した後なら何もしない
	if err := save(tx); err != nil {
		return err
	}
	return tx.Commit()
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
	_, err = db.Exec(`CREATE TABLE bookmarks (title TEXT NOT NULL);
		CREATE TABLE tags (name TEXT NOT NULL)`)
	if err != nil {
		fmt.Println(err)
		return
	}

	show := func(label string, err error) {
		var n int
		row := db.QueryRow("SELECT COUNT(*) FROM bookmarks")
		if scanErr := row.Scan(&n); scanErr != nil {
			fmt.Println(scanErr)
			return
		}
		fmt.Println(label, n, "件", err)
	}
	show("始める前:", nil)
	show("トランザクションあり:", saveInTx(db))
	show("トランザクションなし:", save(db))
}

// #endregion
