# 02 — Data and field access

Run: `go run ./02-data` (or `make run-02-data`)

## Navigating dot

- **Structs**: `{{.Field}}`, nested as `{{.Address.City}}`. Only **exported** fields are accessible; unexported fields are invisible (just like reflection from another package).
- **Maps**: `{{.Meta.role}}` or `{{index .Meta "role"}}`. String keys that are valid identifiers can use dot notation; other keys need `index`.
- **Slices and arrays**: `{{index .Tags 0}}` for a single element; `{{len .Tags}}` for the length. `index` accepts multiple arguments to walk nested containers: `{{index .Matrix 1 2}}`.
- **Pointers**: passed directly as `&u`; templates dereference them automatically when looking up fields.
- **`{{.}}`** prints the current value using `fmt.Fprint` formatting. For a struct that prints all its fields — including unexported ones (`hidden` in the output) — even though `{{.secret}}` is not accessible as a template field.
- **`$`** is bound to the root data argument. At top level `{{$.Name}}` equals `{{.Name}}`; inside `with` and `range` it lets you reach back out.

## Missing keys today

`{{.Meta.missing}}` prints `<no value>` with default options. Step 12 shows how to change that to a zero value or a hard error with `Option("missingkey=…")`.

See [`output.txt`](output.txt) for the exact stdout.
