// Step 01: the smallest possible text/template program.
package main

import (
	"os"
	"text/template"
)

func render(name, text string, data any) {
	// New names the template (useful in error messages);
	// Parse compiles the template body into an executable tree.
	// Must panics on a parse error, which is fine for fixed templates in source code.
	t := template.Must(template.New(name).Parse(text))

	// Execute renders the template into any io.Writer.
	if err := t.Execute(os.Stdout, data); err != nil {
		panic(err)
	}
}

func main() {
	// Everything outside {{ ... }} is copied verbatim.
	// {{.}} inserts the data passed to Execute ("dot").
	render("hello", "Hello, {{.}}!\n", "Gopher")

	// Comments use {{/* ... */}} and produce no output.
	render("comment", "Before{{/* this never appears in the output */}}After\n", nil)

	// To print literal delimiters, emit them from a quoted string inside an action.
	render("braces", "Literal braces: {{\"{{\"}} and {{\"}}\"}}\n", nil)
}
