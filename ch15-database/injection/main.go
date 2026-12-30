package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// #region setup
func count(db *sql.DB, query string, args ...any) {
	var n int
	err := db.QueryRow(query, args...).Scan(&n)
	fmt.Println(n, "件", err)
}

func main() {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE memo (owner TEXT);
		INSERT INTO memo VALUES ('佐藤'), ('佐藤'), ('鈴木')`)
	if err != nil {
		fmt.Println(err)
		return
	}

	// #endregion
	// #region compare
	const base = "SELECT COUNT(*) FROM memo WHERE owner = "
	input := "x' OR '1'='1"
	fmt.Println(base + "'" + input + "'")
	count(db, base+"'"+input+"'") // 間違い: 文字列をつなぐ
	count(db, base+"?", input)    // 正しい: ? で渡す
}

// #endregion
