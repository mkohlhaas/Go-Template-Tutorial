// Step 10: loading templates from files and using the template API.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"text/template"
)

type Feature struct {
	Name    string
	Enabled bool
}

type App struct {
	Name     string
	Port     int
	Features []Feature
}

// Resolve templates relative to this source file so `go run ./10-files-and-api`
// works from any working directory.
func templateDir() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		panic("cannot locate source file")
	}
	return filepath.Join(filepath.Dir(file), "templates")
}

func render(name string, t *template.Template, data any) {
	if err := t.ExecuteTemplate(os.Stdout, name, data); err != nil {
		panic(err)
	}
}

func names(t *template.Template) []string {
	var result []string
	for _, associated := range t.Templates() {
		result = append(result, associated.Name())
	}
	// Templates() iterates a map internally, so sort for deterministic output.
	sort.Strings(result)
	return result
}

func main() {
	dir := templateDir()
	data := App{
		Name: "billing",
		Port: 8080,
		Features: []Feature{
			{Name: "metrics", Enabled: true},
			{Name: "debug", Enabled: false},
		},
	}

	fmt.Println("------------------------------------------------------------------------------")

	// ParseGlob loads every matching file into one associated template set.
	pattern := filepath.Join(dir, "*.tmpl")
	globbed := template.Must(template.New("layout.tmpl").ParseGlob(pattern))
	fmt.Println("glob templates:", names(globbed))
	render("layout", globbed, data)

	fmt.Println("------------------------------------------------------------------------------")

	// ParseFiles does the same with an explicit file list.
	files := []string{
		filepath.Join(dir, "layout.tmpl"),
		filepath.Join(dir, "content.tmpl"),
		filepath.Join(dir, "feature.tmpl"),
	}
	parsed := template.Must(template.New("").ParseFiles(files...))
	fmt.Println("files templates:", names(parsed))
	render("layout", parsed, data)

	fmt.Println("------------------------------------------------------------------------------")

	// Lookup finds a named template (or returns nil).
	fmt.Println("'feature' exists:", parsed.Lookup("feature") != nil)
	fmt.Println("'missing' exists:", parsed.Lookup("missing") != nil)
	fmt.Println("------------------------------------------------------------------------------")
	fmt.Println("'feature' exists:", globbed.Lookup("feature") != nil)
	fmt.Println("'missing' exists:", globbed.Lookup("missing") != nil)

	fmt.Println("------------------------------------------------------------------------------")

	// Clone copies a parsed set so you can customize it without touching the original.
	clone, err := parsed.Clone()
	if err != nil {
		panic(err)
	}
	override := template.Must(template.New("feature").Parse("* {{.Name}} (overridden)\n"))
	if _, err := clone.AddParseTree("feature", override.Tree); err != nil {
		panic(err)
	}
	render("layout", clone, data)

	fmt.Println("------------------------------------------------------------------------------")

	fmt.Println("original still intact:")
	render("layout", parsed, data)
}
