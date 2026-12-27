// Step 14: capstone — a small multi-document generator using text/template.
package main

import (
	"bytes"
	"fmt"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"text/template"
)

type Env struct {
	Name  string
	Value string
}

type Route struct {
	Method  string
	Path    string
	Handler string
}

type Service struct {
	Name   string
	Port   int
	TLS    bool
	Notice string
	Env    []Env
	Routes []Route
}

var camelBoundary = regexp.MustCompile(`([a-z0-9])([A-Z])`)

func snake(s string) string {
	return strings.ToLower(camelBoundary.ReplaceAllString(s, "${1}_${2}"))
}

// stepDir resolves paths relative to this source file so the example works
// regardless of the current working directory.
func stepDir() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		panic("cannot locate source file")
	}
	return filepath.Dir(file)
}

func newGenerator() (*template.Template, error) {
	funcs := template.FuncMap{
		"snake": snake,
		"quote": strconv.Quote,
		"upper": strings.ToUpper,
		"default": func(fallback, value string) string {
			if value == "" {
				return fallback
			}
			return value
		},
	}
	return template.New("").
		Funcs(funcs).
		Option("missingkey=error").
		ParseGlob(filepath.Join(stepDir(), "templates", "*.tmpl"))
}

func generate(t *template.Template, svc Service) (config, readme string, err error) {
	var cfg, doc bytes.Buffer
	if err := t.ExecuteTemplate(&cfg, "config", svc); err != nil {
		return "", "", fmt.Errorf("render config: %w", err)
	}
	if err := t.ExecuteTemplate(&doc, "readme", svc); err != nil {
		return "", "", fmt.Errorf("render readme: %w", err)
	}
	return cfg.String(), doc.String(), nil
}

func sampleService() Service {
	return Service{
		Name:   "billingService",
		Port:   8443,
		TLS:    true,
		Notice: "Internal only",
		Env: []Env{
			{Name: "dbHost", Value: "db.internal"},
			{Name: "logLevel", Value: "info"},
		},
		Routes: []Route{
			{Method: "GET", Path: "/invoices", Handler: "ListInvoices"},
			{Method: "POST", Path: "/invoices", Handler: "CreateInvoice"},
		},
	}
}

func main() {
	gen, err := newGenerator()
	if err != nil {
		panic(err)
	}
	config, readme, err := generate(gen, sampleService())
	if err != nil {
		panic(err)
	}
	fmt.Print("=== config ===\n")
	fmt.Print(config)
	fmt.Print("=== readme ===\n")
	fmt.Print(readme)
}
