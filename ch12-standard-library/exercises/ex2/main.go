package main

import (
	"encoding/json/v2"
	"fmt"
)

type Config struct {
	Port int    `json:"port"`
	Name string `json:"name"`
}

func load(s string) (Config, error) {
	c := Config{Port: 8080, Name: "app"} // 書かれていないときの値
	strict := json.RejectUnknownMembers(true)
	err := json.Unmarshal([]byte(s), &c, strict)
	if err != nil {
		return Config{}, fmt.Errorf("設定を読む: %w", err)
	}
	return c, nil
}

func main() {
	fmt.Println(load(`{"port": 3000}`))
	fmt.Println(load(`{"prot": 3000}`))
}
