// Step 03: variables and pipelines.
package main

import (
	"os"
	"text/template"
)

func main() {
	data := struct {
		Name string
		Age  int
	}{Name: "Ada", Age: 36}

	const text = `{{$name := .Name}}{{$greeting := printf "Hi, %s" $name}}{{$greeting}}
{{$greeting = printf "Hello, %s" $name}}{{$greeting}}
Quote the name: {{.Name | printf "%q"}}
Quote then measure: {{.Name | printf "%q" | len}}
Call directly: {{printf "%s: %d" .Name .Age}}
`
	t := template.Must(template.New("vars").Parse(text))
	if err := t.Execute(os.Stdout, data); err != nil {
		panic(err)
	}
}
