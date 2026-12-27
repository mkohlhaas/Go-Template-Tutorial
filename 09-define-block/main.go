// Step 09: named templates, composition, block, and recursion.
package main

import (
	"os"
	"text/template"
)

func render(name string, t *template.Template, data any) {
	if err := t.ExecuteTemplate(os.Stdout, name, data); err != nil {
		panic(err)
	}
}

func main() {
	funcs := template.FuncMap{
		"sub": func(a, b int) int { return a - b },
	}

	// define registers named templates in one shared associated template set.
	const src = `{{define "layout"}}=== {{template "title" .}} ===
{{template "items" .Items}}
{{end}}

{{define "title"}}Report for {{.Name}}{{end}}

{{define "items"}}{{range .}}- {{.}}
{{end}}{{end}}

{{define "page"}}Header
{{block "content" .}}default body for {{.Name}}{{end}}
Footer
{{end}}

{{define "countdown"}}{{if gt . 0}}{{.}} {{template "countdown" (sub . 1)}}{{else}}done{{end}}{{end}}
`
	t := template.Must(template.New("all").Funcs(funcs).Parse(src))
	data := struct {
		Name  string
		Items []string
	}{Name: "Ada", Items: []string{"alpha", "beta"}}

	render("layout", t, data)

	// A block is a named template with an inline default body.
	// It renders the default until "content" is defined.
	render("page", t, data)

	// Defining (or redefining) a named template replaces it in the set.
	t = template.Must(t.Parse(`{{define "content"}}custom body for {{.Name}}{{end}}`))
	render("page", t, data)

	// Templates can call themselves recursively.
	render("countdown", t, 3)
}
