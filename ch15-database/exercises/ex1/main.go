package main

import (
	"context"
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// #region count
type Count struct {
	Name string
	N    int
}

func countTags(ctx context.Context, db *sql.DB) ([]Count, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT name, COUNT(*) FROM tags
		GROUP BY name ORDER BY COUNT(*) DESC, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var counts []Count
	for rows.Next() {
		var c Count
		if err := rows.Scan(&c.Name, &c.N); err != nil {
			return nil, err
		}
		counts = append(counts, c)
	}
	return counts, rows.Err()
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
	_, err = db.Exec(`CREATE TABLE tags (name TEXT NOT NULL);
		INSERT INTO tags VALUES ('go'), ('web'), ('go')`)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(countTags(context.Background(), db))
}

// #endregion
