package main

import (
	"flag"
	"os"
	"strings"
	"testing"
	"text/template"
)

var update = flag.Bool("update", false, "update golden files")

func TestRenderTable(t *testing.T) {
	tmpl, err := newReportTemplate()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	cases := []struct {
		name string
		data Report
		want string
	}{
		{
			name: "no tasks",
			data: Report{Owner: "Grace"},
			want: "Report for Grace\nTotal: 0\n",
		},
		{
			name: "mixed tasks",
			data: sampleReport(),
			want: "Report for Ada\n- [x] write templates\n- [ ] ship docs\nTotal: 2\n",
		},
		{
			name: "all done",
			data: Report{Owner: "Linus", Tasks: []Task{{Name: "merge", Done: true}}},
			want: "Report for Linus\n- [x] merge\nTotal: 1\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := render(tmpl, tc.data)
			if err != nil {
				t.Fatalf("render: %v", err)
			}
			if got != tc.want {
				t.Errorf("got:\n%q\nwant:\n%q", got, tc.want)
			}
		})
	}
}

func TestGolden(t *testing.T) {
	tmpl, err := newReportTemplate()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	got, err := render(tmpl, sampleReport())
	if err != nil {
		t.Fatalf("render: %v", err)
	}

	path := "testdata/golden.txt"
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatalf("write golden: %v", err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if got != string(want) {
		t.Errorf("output differs from %s (run with -update to regenerate):\ngot:\n%s\nwant:\n%s", path, got, want)
	}
}

func TestParseTree(t *testing.T) {
	// Inspecting the parse tree is useful when debugging complex templates.
	var tmpl *template.Template
	tmpl, err := newReportTemplate()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	tree := tmpl.Tree.Root.String()
	t.Logf("parse tree:\n%s", tree)
	if !strings.Contains(tree, "range") || !strings.Contains(tree, "if") {
		t.Errorf("expected range and if nodes in parse tree, got:\n%s", tree)
	}
}
