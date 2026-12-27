# 06 — `with` and dot scoping

Run: `go run ./06-with-scope` (or `make run-06-with-scope`)

## `with`

```
{{with pipeline}} T1 {{else}} T0 {{end}}
```

If `pipeline` is truthy (using the same truthiness rules as `if`), dot is set to its value for `T1`. Otherwise dot is unchanged and `T0` runs if present.

This is handy for optional nested structures: `{{with .TLS}}...{{end}}` avoids repeating `.TLS.Cert`, `.TLS.Key`, etc., and gives you an `else` branch for the absent case.

## Escaping the scope with `$`

Inside `with`, `.` is `*TLS`, so `.Host` would fail. `$` always points to the **root** data passed to `Execute`, so `{{$.Host}}` works from any depth. The same is true inside `range` (step 05).

## Variable scope

`{{$label := "outer"}}` declares a variable visible in the rest of the current action list, including nested `with`/`range`/`if` bodies. A variable declared *inside* a nested block is not visible after `{{end}}`. Reassigning with `=` (step 03) modifies the existing variable, so changes made inside `with` are visible afterwards.

See [`output.txt`](output.txt) for the exact stdout.
