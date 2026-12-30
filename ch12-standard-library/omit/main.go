package main

import (
	"encoding/json/v2"
	"fmt"
	"time"
)

type Empty struct {
	Memo string    `json:"memo,omitempty"`
	At   time.Time `json:"at,omitempty"`
}

type Zero struct {
	Memo string    `json:"memo,omitzero"`
	At   time.Time `json:"at,omitzero"`
}

func main() {
	a, err := json.Marshal(Empty{})
	fmt.Println(string(a), err)
	b, err := json.Marshal(Zero{})
	fmt.Println(string(b), err)
}
