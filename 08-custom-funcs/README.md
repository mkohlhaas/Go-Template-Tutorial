# 08 — Custom functions (`FuncMap`)

Run: `go run ./08-custom-funcs` (or `make run-08-custom-funcs`)

## Registering functions

`template.FuncMap` is a `map[string]any`. Register it with `.Funcs(funcs)` **before** calling `Parse`, because the parser validates function names and argument counts while parsing:

```go
t, err := template.New("x").Funcs(funcs).Parse(src)
```

Functions may be ordinary functions, methods, or closures. Their signature rules:

- Must have **one** return value, or **two** where the second is of type `error`.
- If the second return value is non-nil, `Execute` stops and returns an error wrapped with the template name, line/column, and the failing action.
- Arguments are checked at execution time against the Go function's parameter types; type mismatches produce an execution error.
- Calling a function with a pipeline prepends the piped value as the **last** argument: `{{"hi" | repeat 3}}` calls `repeat(3, "hi")`.

## Order matters

Rebuilding a `FuncMap` or calling `.Funcs` after `Parse` does not change an already-parsed template's function table. Build the template with `New(...).Funcs(...).Parse(...)` in one chain (or call `Funcs` before `Parse`).

See [`output.txt`](output.txt) for the exact stdout, including the wrapped execution error.
