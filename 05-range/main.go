// Step 05: range loops.
package main

import (
	"os"
	"text/template"
)

func main() {
	data := struct {
		Items  []string
		Empty  []string
		Prices map[string]int
	}{
		Items:  []string{"pen", "book", "laptop"},
		Empty:  []string{},
		Prices: map[string]int{"pen": 2, "book": 15, "laptop": 900},
	}

	const text = `Plain range (dot becomes the element):
{{range .Items}}- {{.}}
{{end}}
Indexed range:
{{range $i, $item := .Items}}{{$i}}: {{$item}}
{{end}}
Map range (keys are visited in sorted order):
{{range $key, $price := .Prices}}{{$key}} = {{$price}}
{{end}}
continue skips "book", break stops at "laptop":
{{range $i, $item := .Items}}{{if eq $item "book"}}{{continue}}{{end}}{{if eq $item "laptop"}}{{break}}{{end}}{{$i}}: {{$item}}
{{end}}
Empty range with else:
{{range .Empty}}never printed{{else}}nothing to show{{end}}
Root data from inside a range: {{range .Items}}{{$.Items}}{{break}}{{end}}
`
	t := template.Must(template.New("loops").Parse(text))
	if err := t.Execute(os.Stdout, data); err != nil {
		panic(err)
	}
}
