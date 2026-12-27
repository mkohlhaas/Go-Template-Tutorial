# 01 — Hello, template

Run: `go run ./01-hello` (or `make run-01-hello`)

## The four moving parts

1. `template.New(name)` creates an empty template associated with `name`. The name shows up in parse and execution errors.
2. `.Parse(text)` compiles the template source. A *parse error* happens here (unclosed action, unknown function, invalid syntax).
3. `template.Must(...)` is a convenience wrapper: it returns the template or panics if `Parse` returned an error. Use it for hardcoded templates; return errors instead for user-supplied ones.
4. `.Execute(w, data)` walks the compiled tree and writes the rendered text to an `io.Writer`. An *execution error* happens here (for example, a field that does not exist).

## Syntax basics

- `{{` starts an **action**, `}}` ends it. All other text is emitted verbatim.
- `{{.}}` is **dot**: the data value passed to `Execute`.
- `{{/* ... */}}` is a comment. It can span lines and emits nothing.
- There is no built-in escape sequence for `{{` or `}}` in literal text. To output them, use a quoted string action: `{{"{{"}}` and `{{"}}"}}`.
- A template made with `Parse` is reusable: call `Execute` as often as you like with different data.

See [`output.txt`](output.txt) for the exact stdout.
