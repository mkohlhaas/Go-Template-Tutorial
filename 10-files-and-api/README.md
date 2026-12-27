# 10 — Templates from files and the template API

Run: `go run ./10-files-and-api` (or `make run-10-files-and-api`)

The template files live in [`templates/`](templates/). Each file registers a named template with `define`.

## Parsing files

- **`template.ParseFiles(files...)`** / **`template.New(name).ParseFiles(files...)`** reads the files and associates each with its base filename (without directory), plus any names introduced by `define`.
- **`template.ParseGlob(pattern)`** / **`template.New(name).ParseGlob(pattern)`** does the same for all files matching a glob.
- With `New("")`, the returned template's own body is empty; render a named template via `ExecuteTemplate`. With `New("layout.tmpl")`, the primary template is the one whose base name matches.
- Each file registers a template under its base filename (e.g. `layout.tmpl`) **and** under every `define` name inside it (e.g. `layout`), which is why `Templates()` lists six names for three files.
- In production, `//go:embed templates/*.tmpl` plus `template.ParseFS` avoids any filesystem path dependency at runtime. This step resolves paths via `runtime.Caller(0)` so the example works from the repo root.

## API used here

| Method | Purpose |
|--------|---------|
| `ExecuteTemplate(w, name, data)` | Render a specific associated template |
| `Lookup(name)` | Return the named `*template.Template`, or `nil` |
| `Templates()` | Return all associated `*template.Template` values (map order — sort names yourself for stable output) |
| `Clone()` | Deep-copy a parsed template set so modifications don't affect the original |
| `AddParseTree(name, tree)` | Attach a parse tree (for example from a separately parsed template) under `name` |

Re-parsing or calling `New(name).Parse(...)` on a template replaces that named template in its associated set — that is how the override in step 09 worked. `Clone` is the safe way to make per-request variations of a shared, pre-parsed template set.

See [`output.txt`](output.txt) for the exact stdout.
