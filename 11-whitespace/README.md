# 11 — Whitespace control

Run: `go run ./11-whitespace` (or `make run-11-whitespace`)

## Trim markers

| Marker | Effect |
|--------|--------|
| `{{-` | Trims **all** whitespace (spaces, tabs, newlines) immediately *before* the action |
| `-}}` | Trims **all** whitespace immediately *after* the action |
| `{{- /* ... */ -}}` | Works on comments too |

Whitespace means literal whitespace in the template text, not whitespace produced by a previous action. Trimming never removes text emitted by `{{ ... }}` itself.

## Why it matters

Templates are usually indented for readability, but generated text (configs, lists, code) needs exact formatting. Compare `messy` and `clean`: each action on its own line normally contributes a newline, so a `range` over three items inserts blank lines. Putting `{{-` on `range`/`end` and `-}}` on `end` removes those extra newlines while keeping one newline per item.

## Two common patterns

- **Inline separator**: `{{range $i, $c := .}}{{if $i}}, {{end}}{{$c}}{{end}}` — uses the loop index to emit a separator only between items. In Go templates, 0 evaluates to false, and any non-zero number (1, 2, 3...) evaluates to true.
- **Trimmed comment**: `A{{- /* note */ -}}B` renders as `AB`, keeping the source annotation out of the output.

See [`output.txt`](output.txt) for the exact stdout and the difference between `messy` and `clean`.
