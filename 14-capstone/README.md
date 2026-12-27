# 14 — Capstone: a small multi-document generator

Run: `go run ./14-capstone`, `go test ./14-capstone -v`, or `make test`.

This generator takes a `Service` spec (`main.go`) and renders two documents from the files in [`templates/`](templates/):

- `config` — a service config with env vars and routes
- `readme` — a short Markdown description

Everything comes from earlier steps:

| Concept | Step | Where it appears here |
|---------|------|-----------------------|
| `FuncMap` | 08 | `snake`, `quote`, `upper`, `default` in `newGenerator` |
| `Option("missingkey=error")` | 12 | `newGenerator` |
| `ParseGlob` | 10 | loading `templates/*.tmpl` |
| `define`, `template`, `block` | 09 | shared `env`/`route` partials and the `footer` block |
| `with`, `range`, `else`, `if` | 04–06 | optional `Notice`, `Env`, `Routes`, TLS toggle |
| Pipelines | 03 | `{{.Name \| snake \| quote}}`, `{{.Value \| quote}}` |
| Whitespace control | 11 | trim-free inline partial calls produce clean lines |
| `bytes.Buffer`, error wrapping | 12 | `generate` renders both documents into buffers |
| Golden-file tests | 13 | [`main_test.go`](main_test.go) against [`testdata/`](testdata/), with `-update` |

`stepDir()` uses `runtime.Caller(0)` so `ParseGlob` finds the templates no matter which directory you run `go run` from. `TestGenerateError` also demonstrates that an unknown field is caught as an execution error.

See [`output.txt`](output.txt) for the exact stdout.
