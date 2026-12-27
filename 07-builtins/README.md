# 07 — Built-in functions

Run: `go run ./07-builtins` (or `make run-07-builtins`)

`text/template` ships with a fixed set of functions; they can be called directly or as pipeline stages.

| Function | Behavior |
|----------|----------|
| `and` | Short-circuit; returns the first falsy argument or the last argument |
| `or` | Short-circuit; returns the first truthy argument or the last argument |
| `not` | Returns the boolean negation of its argument's truthiness |
| `call` | `{{call .Fn arg1 arg2}}` calls a function value stored in the data; first arg must be a func |
| `html` | Escapes text as HTML (`&`, `<`, `>`, `'`, `"`) |
| `js` | Escapes text for inclusion in a JavaScript string literal |
| `urlquery` | Escapes text for a URL query parameter |
| `index` | `{{index .Map "key"}}`, `{{index .Slice 0}}`; multiple keys walk nested values |
| `slice` | `{{slice .Slice start end}}` or `{{slice .Slice start}}` or `{{slice .Slice}}` (same indexing rules as Go slices) |
| `len` | Length of a string, slice, array, map, or channel |
| `print` | `fmt.Sprint` of all arguments |
| `printf` | `fmt.Sprintf` (format string first) |
| `println` | `fmt.Sprintln` (adds a trailing newline) |
| `eq`, `ne` | Equality / inequality; `eq` accepts 2+ arguments |
| `lt`, `le`, `gt`, `ge` | Ordered comparisons (exactly 2 arguments) |

## Notes

- `html`, `js`, and `urlquery` exist in `text/template` too, but calling them manually is the only escaping you get. There is no context-sensitive auto-escaping — for HTML output use `html/template` (step 12).
- `and` and `or` return an **operand**, not necessarily a `bool`: `{{and true "yes"}}` prints `yes`, `{{or false 42}}` prints `42`.
- `call` is the only way to invoke a function that lives inside the *data* rather than in the template's `FuncMap` (step 08).

See [`output.txt`](output.txt) for the exact stdout.
