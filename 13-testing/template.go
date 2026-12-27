// Step 13: a small template renderer to test.
package main

import (
	"bytes"
	"text/template"
)

type Task struct {
	Name string
	Done bool
}

type Report struct {
	Owner string
	Tasks []Task
}

const reportText = `Report for {{.Owner}}
{{range .Tasks}}- [{{if .Done}}x{{else}} {{end}}] {{.Name}}
{{end}}Total: {{len .Tasks}}
`

func newReportTemplate() (*template.Template, error) {
	return template.New("report").Option("missingkey=error").Parse(reportText)
}

func render(t *template.Template, data Report) (string, error) {
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func sampleReport() Report {
	return Report{
		Owner: "Ada",
		Tasks: []Task{
			{Name: "write templates", Done: true},
			{Name: "ship docs", Done: false},
		},
	}
}
