package main

import (
	"flag"
	"io"
	"os"
	"strings"
	"testing"
	"text/template"
)

var update = flag.Bool("update", false, "update golden files")

func TestGenerateGolden(t *testing.T) {
	gen, err := newGenerator()
	if err != nil {
		t.Fatalf("new generator: %v", err)
	}
	config, readme, err := generate(gen, sampleService())
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	for _, tc := range []struct {
		path string
		got  string
	}{
		{"testdata/config.golden", config},
		{"testdata/readme.golden", readme},
	} {
		if *update {
			if err := os.MkdirAll("testdata", 0o755); err != nil {
				t.Fatalf("create testdata: %v", err)
			}
			if err := os.WriteFile(tc.path, []byte(tc.got), 0o644); err != nil {
				t.Fatalf("write %s: %v", tc.path, err)
			}
			continue
		}
		want, err := os.ReadFile(tc.path)
		if err != nil {
			t.Fatalf("read %s: %v", tc.path, err)
		}
		if tc.got != string(want) {
			t.Errorf("%s differs (run with -update to regenerate):\ngot:\n%s\nwant:\n%s", tc.path, tc.got, want)
		}
	}
}

func TestGenerateEmptyService(t *testing.T) {
	gen, err := newGenerator()
	if err != nil {
		t.Fatalf("new generator: %v", err)
	}
	config, readme, err := generate(gen, Service{Name: "empty", Port: 80})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if config == "" || readme == "" {
		t.Fatal("expected non-empty output")
	}
	if want := "_No routes configured._"; !strings.Contains(readme, want) {
		t.Errorf("expected %q in readme:\n%s", want, readme)
	}
}

func TestGenerateError(t *testing.T) {
	gen, err := newGenerator()
	if err != nil {
		t.Fatalf("new generator: %v", err)
	}
	bad := template.Must(template.New("broken").Parse("{{.DoesNotExist}}"))
	if _, err := gen.AddParseTree("broken", bad.Tree); err != nil {
		t.Fatalf("add parse tree: %v", err)
	}
	if err := gen.ExecuteTemplate(io.Discard, "broken", sampleService()); err == nil {
		t.Error("expected an execution error for an unknown field")
	}
}
