# 12 — Options, errors, concurrency, and safety

Run: `go run ./12-options-errors-safety` (or `make run-12-options-errors-safety`)

## `Option("missingkey=…")`

Applies to **map** lookups only (missing struct fields are always an execution error):

| Mode | Result for `{{.b}}` on `map[string]int{"a": 1}` |
|------|------------------------------------------------|
| `default` / `invalid` | prints `<no value>` |
| `zero` | prints the zero value of the map's value type (`0` here) |
| `error` | `Execute` fails with `map has no entry for key "b"` |

Set options before `Parse`, e.g. `template.New("x").Option("missingkey=error").Parse(src)`. For untrusted templates, `missingkey=error` catches typos early.

## Parse vs execute errors

- **Parse errors** (syntax, unknown function, wrong argument count) are returned by `Parse`. `template.Must` panics on them; use `template.New(...).Parse(...)` and return the error for templates loaded at runtime.
- **Execute errors** (missing field, wrong method signature, type mismatch, failing custom function, `missingkey=error`) are returned by `Execute`/`ExecuteTemplate` and include the template name and line/column.
- A `panic` inside a custom function propagates out of `Execute` unless the function recovers it.

## Writers and concurrency

`Execute` takes an `io.Writer`: stream directly to `os.Stdout` or a file, or render into a `bytes.Buffer` when you need the resulting string. After parsing is complete, one `*template.Template` may be executed **concurrently** as long as each execution uses its own writer and data. Calling `Parse`, `Funcs`, `Option`, or `New` on it concurrently is not safe; use `Clone()` to build a variant.

## Escaping and delimiters

`text/template` does **no** automatic escaping — `{{.}}` with `<b>A & B</b>` emits those characters verbatim. The `html`, `js`, and `urlquery` built-ins (step 07) escape individual values; for HTML documents, use `html/template` which escapes automatically based on context.

Custom delimiters (`[[`/`]]`) are not supported by `text/template`. The workaround shown is to rewrite the delimiters in the template source before calling `Parse` — taking care that the substitution cannot collide with literal content or user-provided text.

See [`output.txt`](output.txt) for the exact stdout, including error messages.
