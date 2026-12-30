package main

import (
	"encoding/json"
	"fmt"
)

type Page struct {
	Title string   `json:"title"`
	Tags  []string `json:"tags"`
}

func main() {
	data, err := json.Marshal(Page{Title: "A"})
	fmt.Println(string(data), err)

	var p Page
	err = json.Unmarshal([]byte(`{"TITLE": "B"}`), &p)
	fmt.Println(p.Title, err)
}
