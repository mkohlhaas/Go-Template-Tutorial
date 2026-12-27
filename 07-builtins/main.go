// Step 07: the complete built-in function set.
package main

import (
	"os"
	"text/template"
)

func main() {
	add := func(a, b int) int { return a + b }
	data := struct {
		Add   func(int, int) int
		Items []int
		Text  string
		Tags  []string
	}{
		Add:   add,
		Items: []int{10, 20, 30, 40},
		Text:  `A & B <tag> "q"`,
		Tags:  []string{"go", "templates"},
	}

	const text = `index:      {{index .Items 2}}
slice 1:3:  {{slice .Items 1 3}}
slice 2:    {{slice .Items 2}}
len:        {{len .Tags}}
call:       {{call .Add 2 3}}
print:      {{print "a" 1 true}}
printf:     {{printf "%s=%02d" "port" 80}}
println:    {{println "line with newline"}}next line
html:       {{html .Text}}
js:         {{js .Text}}
urlquery:   {{urlquery .Text}}
eq/ne:      {{eq 2 2}} {{ne 2 3}}
lt/le:      {{lt 1 2}} {{le 2 2}}
gt/ge:      {{gt 3 2}} {{ge 2 2}}
and/or/not: {{and true "yes"}} {{or false 42}} {{not false}}
`
	t := template.Must(template.New("builtins").Parse(text))
	if err := t.Execute(os.Stdout, data); err != nil {
		panic(err)
	}
}
