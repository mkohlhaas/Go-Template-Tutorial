# 10 — Templates from files and the template API

Run: `go run ./10-files-and-api` (or `make run-10-files-and-api`)

The template files live in [`templates/`](templates/). Each file registers a named template with `define`.

## Parsing files

- **`template.ParseFiles(files...)`** / **`template.New(name).ParseFiles(files...)`** reads the files and associates each with its base filename (without directory), plus any names introduced by `define`.
- **`template.ParseGlob(pattern)`** / **`template.New(name).ParseGlob(pattern)`** does the same for all files matching a glob.
- Each file registers a template under its base filename (e.g. `layout.tmpl`) **and** under every `define` name inside it (e.g. `layout`), which is why `Templates()` lists six names for three files.
- In production, `//go:embed templates/*.tmpl` plus `template.ParseFS` avoids any filesystem path dependency at runtime. This step resolves paths via `runtime.Caller(0)` so the example works from the repo root.

## template.New(name)

The difference between `New("")` and `New("layout.tmpl")` comes down to which template in that collection is set as the primary one when you call `.Execute()`.

1\. Using `template.New("").ParseGlob(...)`

- **What happens:** You create a root template named `""` (empty string) with no text inside it, and then attach all the parsed files to it.
- **The catch:** Because the primary template is `""` (which is empty), calling `tmpl.Execute(w, data)` will output nothing—or throw an error (`"" is an incomplete or empty template`).
- **How to render:** You must explicitly tell Go which file from the collection to render by name using `ExecuteTemplate`:

    ```go

    tmpl := template.Must(template.New("").ParseGlob("templates/*.tmpl"))

    // tmpl.Execute(w, data) -> FAILS (empty)
    tmpl.ExecuteTemplate(w, "index.tmpl", data) // WORKS
    ```

2\. Using `template.New("layout.tmpl").ParseGlob(...)`

- **What happens:** You create a root template named `"layout.tmpl"`. When `ParseGlob` parses a file whose base name matches `"layout.tmpl"`, it overwrites that empty root template with the file's contents.
- **The benefit:** `"layout.tmpl"` is now the **primary** template in the collection.
- **How to render:** You can call `.Execute()` directly without specifying a template name, and it will automatically render `layout.tmpl` (which typically pulls in the other parsed files via `{{template "header.tmpl" .}}`):


    ```go
    tmpl := template.Must(template.New("layout.tmpl").ParseGlob("templates/*.tmpl"))

    // Automatically renders layout.tmpl
    tmpl.Execute(w, data)
    ```

Summary Comparison

| Method | Primary Template | How to Render |
| --- | --- | --- |
| `template.ParseGlob("*.tmpl")` | The **first file** matched alphabetically by the glob. | `tmpl.Execute(...)` or `tmpl.ExecuteTemplate(...)` |
| `template.New("").ParseGlob("*.tmpl")` | `""` (Empty/unusable). | **Must** use `tmpl.ExecuteTemplate(w, "name.tmpl", data)` |
| `template.New("layout.tmpl").ParseGlob("*.tmpl")` | `"layout.tmpl"` (Specifically matched). | `tmpl.Execute(w, data)` renders `layout.tmpl` directly. |

Summary Comparison

*Note: Using `template.New("layout.tmpl")` is much safer than standalone `template.ParseGlob(...)` when calling `.Execute()`, because standalone `ParseGlob` relies on alphabetical file ordering to pick the primary template.*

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
