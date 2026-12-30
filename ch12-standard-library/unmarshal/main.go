// #region ok
package main

import (
	"encoding/json/v2"
	"fmt"
)

type Page struct {
	Title string   `json:"title"`
	Tags  []string `json:"tags"`
}

func parse(s string, opts ...json.Options) {
	var p Page
	if err := json.Unmarshal([]byte(s), &p, opts...); err != nil {
		fmt.Println("エラー:", err)
		return
	}
	fmt.Printf("%+v\n", p)
}

// #endregion

// #region cases
func main() {
	parse(`{"title": "Go公式", "tags": ["go"]}`)
	parse(`{"title": "Go公式", "titel": "書き間違い"}`)
	parse(`{"title": "Go公式", "titel": "書き間違い"}`,
		json.RejectUnknownMembers(true))
	parse(`{"title": "A", "title": "B"}`)
	parse(`{"title": 123}`)
}

// #endregion
