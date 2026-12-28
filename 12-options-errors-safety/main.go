// Step 12: options, error handling, concurrency, and safety.
package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"text/template"
)

func main() {
	data := map[string]int{"a": 1}

	// missingkey controls what happens when a map key is absent.
	for _, mode := range []string{"default", "invalid", "zero", "error"} {
		t := template.Must(template.New("m").Option("missingkey=" + mode).Parse(`{{.b}}`))
		var b bytes.Buffer
		err := t.Execute(&b, data)
		fmt.Printf("missingkey=%-7s out=%-12q err=%v\n", mode, b.String(), err)
	}

	// Parse errors come from Parse; Execute errors come from Execute.
	_, parseErr := template.New("bad").Parse("{{if .}}unclosed") // template: :1: unexpected EOF [default]
	fmt.Println("parse error:", parseErr)

	strict := template.Must(template.New("strict").Option("missingkey=error").Parse("{{.b}}"))
	fmt.Println("execute error:", strict.Execute(io.Discard, data))

	// Execute writes to any io.Writer; bytes.Buffer is handy when you need a string.
	var buf bytes.Buffer
	ok := template.Must(template.New("buf").Option("missingkey=error").Parse("{{.a}}"))
	if err := ok.Execute(&buf, data); err != nil {
		panic(err)
	}
	fmt.Println("buffer:", buf.String())

	// text/template performs NO automatic escaping.
	plain := template.Must(template.New("plain").Parse("{{.}}"))
	if err := plain.Execute(os.Stdout, `<b>A & B</b>`); err != nil {
		panic(err)
	}
	fmt.Println()

	// A parsed template is safe for concurrent Execute calls with separate writers.
	conc := template.Must(template.New("conc").Parse("{{.}}"))
	results := make([]string, 5)
	var wg sync.WaitGroup
	for i := range results {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()

			// Each execution uses its own writer and data.
			var b bytes.Buffer
			if err := conc.Execute(&b, i); err != nil {
				panic(err)
			}
			results[i] = b.String()
		}(i)
	}
	wg.Wait()
	fmt.Println("concurrent:", strings.Join(results, " "))

	// Custom delimiters are not built in; rewrite source before Parse if needed.
	src := "Hello [[.Name]]"
	fmt.Println(src)
	rewritten := strings.NewReplacer("[[", "{{", "]]", "}}").Replace(src)
	fmt.Println(rewritten)
	custom := template.Must(template.New("custom").Parse(rewritten))
	var out bytes.Buffer
	if err := custom.Execute(&out, struct{ Name string }{"Ada"}); err != nil {
		panic(err)
	}
	fmt.Println("custom delimiters:", out.String())
}
