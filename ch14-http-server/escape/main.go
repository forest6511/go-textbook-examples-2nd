package main

import (
	"fmt"
	"html/template"
	"os"
)

const list = `<ul>
{{range .}}<li>{{.}}</li>
{{else}}<li>まだありません</li>
{{end}}</ul>
`

func main() {
	t := template.Must(template.New("list").Parse(list))
	titles := []string{"Go公式", "<script>alert(1)</script>"}
	if err := t.Execute(os.Stdout, titles); err != nil {
		fmt.Println(err)
	}
}
