# 03 — Variables and pipelines

Run: `go run ./03-variables-pipelines` (or `make run-03-variables-pipelines`)

## Variables

- `{{$x := expression}}` **declares** a new variable in the current scope.
- `{{$x = expression}}` **reassigns** an existing variable (Go 1.11+); `=` cannot declare a new one.
- Variables are scoped to the template action list where they are declared, including nested `if`, `range`, and `with` blocks. `$` (root data) is predeclared and always available.
- A variable declaration produces no output, so the templates here put each declaration on its own line to keep the source readable.

## Pipelines

A pipeline is a value (or function call) optionally followed by one or more `| function` stages:

```
{{.Name | printf "%q" | len}}
```

Each stage receives the previous stage's result as its **last** argument. So `printf "%q" "Ada"` yields `"Ada"` (with quotes), and `len "\"Ada\""` yields `5`.

Pipelines work with any function, built-in or custom (step 08), and can start with a variable, a field, or a function call: `{{printf "%s: %d" .Name .Age}}`.

See [`output.txt`](output.txt) for the exact stdout.
