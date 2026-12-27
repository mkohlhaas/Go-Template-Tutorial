# `text/template` API Reference

A complete inventory of the Go `text/template` symbols, methods, built-in functions, custom functions, and template syntax used in this tutorial. Each entry links to the step where it is exercised.

## Package-level functions and types

| Symbol | Kind | What it does | Steps |
|--------|------|--------------|-------|
| [`template.New`](https://pkg.go.dev/text/template#New) | func | Creates a named `*Template` to which parsing methods are chained | [01](01-hello/README.md)–[14](14-capstone/README.md) |
| [`template.Must`](https://pkg.go.dev/text/template#Must) | func | Panics if its `(*Template, error)` argument is an error; otherwise returns the template | [01](01-hello/README.md)–[12](12-options-errors-safety/README.md), [14](14-capstone/README.md) |
| [`template.Template`](https://pkg.go.dev/text/template#Template) | type | The compiled template and its set of associated named templates | [09](09-define-block/README.md), [10](10-files-and-api/README.md), [13](13-testing/README.md), [14](14-capstone/README.md) |
| [`template.FuncMap`](https://pkg.go.dev/text/template#FuncMap) | type | `map[string]any` mapping template function names to Go functions | [08](08-custom-funcs/README.md), [09](09-define-block/README.md), [14](14-capstone/README.md) |

The package-level convenience functions `template.ParseFiles` and `template.ParseGlob` are **not** called directly; the tutorial uses their method forms on `template.New(...)` so `Funcs` and `Option` can be chained before parsing.

## `*template.Template` methods

| Method | What it does | Steps |
|--------|--------------|-------|
| [`Parse`](https://pkg.go.dev/text/template#Template.Parse) | Compiles template text; calling it again can add or redefine named templates | [01](01-hello/README.md)–[14](14-capstone/README.md) |
| [`Execute`](https://pkg.go.dev/text/template#Template.Execute) | Renders the primary template into an `io.Writer` | [01](01-hello/README.md)–[08](08-custom-funcs/README.md), [11](11-whitespace/README.md)–[13](13-testing/README.md) |
| [`ExecuteTemplate`](https://pkg.go.dev/text/template#Template.ExecuteTemplate) | Renders a specific associated named template | [09](09-define-block/README.md), [10](10-files-and-api/README.md), [14](14-capstone/README.md) |
| [`Funcs`](https://pkg.go.dev/text/template#Template.Funcs) | Registers custom functions; must be called before `Parse` | [08](08-custom-funcs/README.md), [09](09-define-block/README.md), [14](14-capstone/README.md) |
| [`Option`](https://pkg.go.dev/text/template#Template.Option) | Sets options such as `missingkey=error`, `zero`, `default`, `invalid` | [12](12-options-errors-safety/README.md), [13](13-testing/README.md), [14](14-capstone/README.md) |
| [`ParseFiles`](https://pkg.go.dev/text/template#Template.ParseFiles) | Parses an explicit list of files into the associated template set | [10](10-files-and-api/README.md) |
| [`ParseGlob`](https://pkg.go.dev/text/template#Template.ParseGlob) | Parses all files matching a glob into the associated template set | [10](10-files-and-api/README.md), [14](14-capstone/README.md) |
| [`Name`](https://pkg.go.dev/text/template#Template.Name) | Returns a template's associated name | [10](10-files-and-api/README.md) |
| [`Lookup`](https://pkg.go.dev/text/template#Template.Lookup) | Finds a named template in the associated set, or returns `nil` | [10](10-files-and-api/README.md) |
| [`Templates`](https://pkg.go.dev/text/template#Template.Templates) | Returns all associated templates (map order — sort names for stable output) | [10](10-files-and-api/README.md) |
| [`Clone`](https://pkg.go.dev/text/template#Template.Clone) | Deep-copies a parsed template set so modifications leave the original intact | [10](10-files-and-api/README.md) |
| [`AddParseTree`](https://pkg.go.dev/text/template#Template.AddParseTree) | Attaches a parse tree under a given name | [10](10-files-and-api/README.md), [14](14-capstone/README.md) |

### Fields

| Field | What it holds | Steps |
|-------|---------------|-------|
| `Tree` | The root `*parse.Tree` of a parsed template (`Tree.Root.String()` prints the parse tree) | [10](10-files-and-api/README.md), [13](13-testing/README.md), [14](14-capstone/README.md) |

## Built-in template functions

All 19 built-ins are exercised together in [07-builtins](07-builtins/README.md). Earlier steps introduce the subset listed in the last column.

| Function | Behavior | First used |
|----------|----------|------------|
| `and` | Short-circuit; first falsy argument or last argument | [04](04-conditionals/README.md) |
| `or` | Short-circuit; first truthy argument or last argument | [04](04-conditionals/README.md) |
| `not` | Boolean negation of truthiness | [04](04-conditionals/README.md) |
| `eq` | Equality (2+ arguments) | [04](04-conditionals/README.md) |
| `ne` | Inequality | [07](07-builtins/README.md) |
| `lt` | Less than | [07](07-builtins/README.md) |
| `le` | Less than or equal | [07](07-builtins/README.md) |
| `gt` | Greater than | [04](04-conditionals/README.md) |
| `ge` | Greater than or equal | [04](04-conditionals/README.md) |
| `index` | Index into a map, slice, or array; multiple keys walk nested values | [02](02-data/README.md) |
| `slice` | Slice a string, slice, or array (`start`, `start:end`, or all) | [07](07-builtins/README.md) |
| `len` | Length of a string, slice, array, map, or channel | [02](02-data/README.md) |
| `call` | Invoke a function value stored in the data | [07](07-builtins/README.md) |
| `print` | `fmt.Sprint` of all arguments | [07](07-builtins/README.md) |
| `printf` | `fmt.Sprintf` (format string first) | [03](03-variables-pipelines/README.md) |
| `println` | `fmt.Sprintln` (adds a trailing newline) | [07](07-builtins/README.md) |
| `html` | Escape text as HTML | [07](07-builtins/README.md) |
| `js` | Escape text for a JavaScript string literal | [07](07-builtins/README.md) |
| `urlquery` | Escape text for a URL query parameter | [07](07-builtins/README.md) |

## Custom functions registered via `FuncMap`

| Step | Name | Go implementation |
|------|------|-------------------|
| [08](08-custom-funcs/README.md) | `upper` | `strings.ToUpper` |
| [08](08-custom-funcs/README.md) | `repeat` | `strings.Repeat` |
| [08](08-custom-funcs/README.md) | `join` | `strings.Join` |
| [08](08-custom-funcs/README.md) | `add` | `func(a, b int) int` |
| [08](08-custom-funcs/README.md) | `safeDiv` | `func(a, b int) (int, error)` — returns an error on division by zero |
| [08](08-custom-funcs/README.md) | `tag` | `func(s string) string` — closure capturing `prefix` |
| [09](09-define-block/README.md) | `sub` | `func(a, b int) int` — used for template recursion |
| [14](14-capstone/README.md) | `snake` | `func(s string) string` — camelCase to `snake_case` via `regexp` |
| [14](14-capstone/README.md) | `quote` | `strconv.Quote` |
| [14](14-capstone/README.md) | `upper` | `strings.ToUpper` |
| [14](14-capstone/README.md) | `default` | `func(fallback, value string) string` — used as `{{.Notice \| default "none"}}` |

## Actions and syntax

| Syntax | Meaning | First used |
|--------|---------|------------|
| `{{ ... }}` | Action delimiter; everything else is literal text | [01](01-hello/README.md) |
| `{{.}}`, `{{.Field}}`, `{{$.Field}}` | Current data, field navigation, root data | [01](01-hello/README.md), [02](02-data/README.md), [06](06-with-scope/README.md) |
| `{{/* ... */}}` | Comment, emits nothing | [01](01-hello/README.md) |
| `{{"{{"}}`, `{{"}}"}}` | Emit literal delimiters | [01](01-hello/README.md) |
| `{{$x := …}}`, `{{$x = …}}` | Declare and reassign a variable | [03](03-variables-pipelines/README.md) |
| `pipeline \| func` | Pipe a value as the last argument of a function | [03](03-variables-pipelines/README.md) |
| `{{if}} … {{else if}} … {{else}} … {{end}}` | Conditional | [04](04-conditionals/README.md) |
| `{{range}} … {{else}} … {{end}}` | Loop over array, slice, map, or channel | [05](05-range/README.md) |
| `{{break}}`, `{{continue}}` | Exit or skip an iteration of the innermost `range` | [05](05-range/README.md) |
| `{{with}} … {{else}} … {{end}}` | Rebind dot to a truthy value | [06](06-with-scope/README.md) |
| `{{define "name"}} … {{end}}` | Register a named template | [09](09-define-block/README.md) |
| `{{template "name" pipeline}}` | Invoke a named template with an explicit dot | [09](09-define-block/README.md) |
| `{{block "name" pipeline}} … {{end}}` | Named template with an inline default body | [09](09-define-block/README.md) |
| `{{-`, `-}}` | Trim whitespace before / after an action | [11](11-whitespace/README.md) |

## Mentioned but not used

- `html/template` — discussed in [12](12-options-errors-safety/README.md) and [07](07-builtins/README.md) only to clarify that `text/template` does no auto-escaping.
- `template.ParseFS` with `//go:embed` — suggested in [10](10-files-and-api/README.md) as a production alternative to filesystem paths.
