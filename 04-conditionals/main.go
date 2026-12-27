// Step 04: conditionals and boolean logic.
package main

import (
	"os"
	"text/template"
)

func main() {
	data := struct {
		Name    string
		Score   int
		Tags    []string
		Note    string
		Enabled bool
	}{
		Name:    "Ada",
		Score:   85,
		Tags:    []string{},
		Note:    "",
		Enabled: true,
	}

	const text = `{{if .Enabled}}Enabled{{else}}Disabled{{end}}
{{if .Note}}Note: {{.Note}}{{else}}No note{{end}}
{{if .Tags}}Has tags{{else}}No tags (empty slice is false){{end}}
{{if eq .Score 100}}Perfect{{else if ge .Score 80}}Great{{else if ge .Score 50}}Pass{{else}}Try again{{end}}
{{if and .Enabled (gt .Score 50)}}Active and passing{{end}}
{{if or (eq .Name "") (eq .Score 0)}}Empty or zero{{else}}Non-empty and non-zero{{end}}
{{if not .Tags}}Tags slice is empty{{end}}
{{if eq .Name "Ada"}}eq works on strings too{{end}}
`
	t := template.Must(template.New("cond").Parse(text))
	if err := t.Execute(os.Stdout, data); err != nil {
		panic(err)
	}
}
