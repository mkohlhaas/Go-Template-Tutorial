// Step 08: registering custom functions with FuncMap.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"text/template"
)

func main() {
	prefix := ">> "

	// FuncMap maps template function names to Go functions.
	funcs := template.FuncMap{
		"upper":  strings.ToUpper,
		"repeat": strings.Repeat,
		"join":   strings.Join,
		"add":    func(a, b int) int { return a + b },
		// Returning (T, error) makes execution stop on error.
		"safeDiv": func(a, b int) (int, error) {
			if b == 0 {
				return 0, errors.New("division by zero")
			}
			return a / b, nil
		},
		// Closures can capture state when the FuncMap is built.
		"tag": func(s string) string { return prefix + s },
	}

	data := struct {
		Words []string
		Total int
	}{
		Words: []string{"go", "text", "template"},
		Total: 42,
	}

	const text = `Upper:    {{join .Words " " | upper}}
Repeated: {{repeat "ha" 3}}
Math:     {{add .Total 8}} and {{safeDiv .Total 6}}
Tagged:   {{join .Words ", " | tag}}
`
	// Funcs must be called BEFORE Parse: parsing checks function names and arity.
	t := template.Must(template.New("funcs").Funcs(funcs).Parse(text))
	if err := t.Execute(os.Stdout, data); err != nil {
		panic(err)
	}

	// An error returned by a function surfaces during Execute, not Parse.
	bad := template.Must(template.New("bad").Funcs(funcs).Parse(`{{safeDiv 10 0}}`))
	fmt.Println("execute error:", bad.Execute(io.Discard, nil))
}
