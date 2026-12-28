// Step 11: controlling whitespace with trim markers.
package main

import (
	"fmt"
	"os"
	"text/template"
)

func render(title, text string, data any) {
	fmt.Println("--- " + title + " ---")
	t := template.Must(template.New(title).Parse(text))
	if err := t.Execute(os.Stdout, data); err != nil {
		panic(err)
	}
}

func main() {
	colors := []string{"red", "green", "blue"}

	// Actions on their own lines leave their surrounding newlines in the output.
	const messy = `Colors:
{{range .}}
- {{.}}
{{end}}
Done
`

	// "{{-" trims whitespace before the action; "-}}" trims whitespace after it.
	const clean = `Colors:
{{- range .}}
- {{.}}
{{- end}}
Done
`

	// Inline formatting often needs no trim markers at all.
	// In Go templates, 0 evaluates to false, and any non-zero number (1, 2, 3...) evaluates to true.
	const csv = `CSV: {{range $i, $c := .}}{{if $i}}, {{end}}{{$c}}{{end}}
`

	// Trimming comments lets you annotate template source without adding blanks.
	const trimmedComment = "A{{- /* comment with trim on both sides */ -}}B\n"

	render("messy", messy, colors)
	render("clean", clean, colors)
	render("csv", csv, colors)
	render("trimmed comment", trimmedComment, nil)
}
