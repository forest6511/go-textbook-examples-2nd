package main

import (
	"encoding/json/v2"
	"fmt"
)

type Page struct {
	Title string   `json:"title"`
	URL   string   `json:"url"`
	Tags  []string `json:"tags"`
	memo  string
}

func main() {
	p := Page{Title: "Go公式", URL: "https://go.dev/", memo: "毎日読む"}
	data, err := json.Marshal(p)
	fmt.Println(string(data), err)
	fmt.Println(p.memo)
}
