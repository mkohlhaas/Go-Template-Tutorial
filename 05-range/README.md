# 05 — `range`

Run: `go run ./05-range` (or `make run-05-range`)

## Forms

```
{{range pipeline}} T1 {{end}}
{{range $value := pipeline}} T1 {{end}}
{{range $key, $value := pipeline}} T1 {{else}} T0 {{end}}
```

`pipeline` must evaluate to an array, slice, map, or channel. If it is empty, nothing is emitted — unless there is an `{{else}}` branch, which then runs with dot unchanged.

- **`{{range .Items}}`** sets dot (`.`) to each element.
- **`{{range $v := .Items}}`** binds each element (slice/array element, map value, or channel value) to `$v`.
- **`{{range $i, $item := .Items}}`** binds the index and the element.
- For a **map**, the first variable is the key and the second is the value. Keys of basic ordered types are visited in **sorted key order**, so output is deterministic.
- For a **channel**, values are consumed until the channel is closed.
- **`$`** still refers to the root data value, so `{{$.Items}}` reaches outside the loop.
- **`break`** and **`continue`** (Go 1.18+) affect the innermost `range`; they are valid inside nested actions such as `if` within that range.

## Nested loops

Each `range` rebinds dot for its own body. To reach an outer loop's element, capture it in a variable before entering the inner loop: `{{range $row := .Rows}}{{range $cell := $row.Cells}}…{{end}}{{end}}`.

See [`output.txt`](output.txt) for the exact stdout.
