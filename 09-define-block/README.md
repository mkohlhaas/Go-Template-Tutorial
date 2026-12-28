# 09 — `define`, `template`, `block`, recursion

Run: `go run ./09-define-block` (or `make run-09-define-block`)

## Named templates

```
{{define "name"}} ... {{end}}
{{template "name" pipeline}}
```

`Parse` results in a template with a set of *associated* named templates. `ExecuteTemplate(w, "name", data)` picks one by name; `Execute` runs the template's own (unnamed/primary) body.

`{{template "name" pipeline}}` invokes another template and passes `pipeline` as its dot. The context does **not** automatically carry over: pass `.` explicitly when the callee needs the same data, or pass `.Items` to narrow it, as `layout` does here.

Templates can call each other and themselves recursively, as `countdown` demonstrates (the `sub` helper comes from `FuncMap`, step 08).

## `block`

```
{{block "name" pipeline}} ... {{end}}
```

Go treats a block action as the exact equivalent of writing these two actions back-to-back:
1. `{{define "name"}} ... {{end}}` (Registers the template with fallback content)
2. `{{template "name" pipeline}}` (Renders that template using the data passed in pipeline)

It lets you provide a default section that another template in the same set can replace by defining `"name"` later. This is the basis of layout/page patterns.

## Variables across template calls

Variables declared with `$x := ...` are scoped to the action list where they are declared; they are **not** visible inside a template invoked with `{{template ...}}`. Pass values through the dot argument instead.

See [`output.txt`](output.txt) for the exact stdout.
