# 04 — Conditionals

Run: `go run ./04-conditionals` (or `make run-04-conditionals`)

## `if`

```
{{if pipeline}} T1 {{else if pipeline}} T2 {{else}} T3 {{end}}
```

The pipeline's value is evaluated for **truthiness**. The false values are:

- `false`
- `0` (and any zero numeric value)
- `nil`
- `""` (empty string)
- an empty array, slice, map, or channel

Everything else is true — including a non-nil pointer to a zero value, or a struct.

## Comparisons and logic

`text/template` uses functions rather than operators (`==`, `<` do not exist in template syntax):

| Function | Meaning |
|----------|---------|
| `eq`, `ne` | equal, not equal (2+ args; `eq` with >2 args means all equal) |
| `lt`, `le`, `gt`, `ge` | less, less-or-equal, greater, greater-or-equal (exactly 2 args) |
| `and`, `or` | short-circuit; return the first false / first true **operand**, not necessarily `bool` |
| `not` | negate truthiness |

Comparison functions only accept ordered/comparable types in compatible combinations: integers (signed and unsigned can be compared with each other), floats, strings. Comparing incompatible types (say a string and an int) is an **execution error**.

Parentheses group function calls: `(gt .Score 50)`. `and` and `or` short-circuit, so `(and .Ptr (gt .Ptr.Value 0))` is safe when `.Ptr` is nil.

See [`output.txt`](output.txt) for the exact stdout.
