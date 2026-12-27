// Step 06: with and dot scoping.
package main

import (
	"os"
	"text/template"
)

type TLS struct {
	Cert string
	Key  string
}

type Config struct {
	Host string
	Port int
	TLS  *TLS
}

func render(name, text string, data any) {
	t := template.Must(template.New(name).Parse(text))
	if err := t.Execute(os.Stdout, data); err != nil {
		panic(err)
	}
}

func main() {
	withTLS := Config{Host: "api.example.com", Port: 443, TLS: &TLS{Cert: "api.crt", Key: "api.key"}}
	withoutTLS := Config{Host: "localhost", Port: 8080}

	// Inside with, dot is the truthy pipeline value; $ stays the root.
	const text = `{{with .TLS}}TLS enabled: cert={{.Cert}}, key={{.Key}}
Root host is still {{$.Host}}
{{else}}TLS disabled for {{.Host}} on port {{.Port}}
{{end}}`

	render("tls-on", text, withTLS)
	render("tls-off", text, withoutTLS)

	// Variable scoping: reassigning an outer variable with "=" updates it outside.
	const scoped = `{{$label := "outer"}}{{with .TLS}}{{$label = "inner"}}inside: {{$label}}
{{end}}outside: {{$label}}
`
	render("scoped", scoped, withTLS)
}
