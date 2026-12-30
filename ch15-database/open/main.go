package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func check(name string) {
	db, err := sql.Open("sqlite", name)
	fmt.Println("Open:", err)
	if err != nil {
		return
	}
	defer db.Close()
	fmt.Println("Ping:", db.Ping())
}

func main() {
	check(":memory:")
	check("no-such-directory/app.db")
}
