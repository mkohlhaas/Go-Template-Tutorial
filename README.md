# Go `text/template` Step-by-Step Tutorial

A progressive, runnable introduction to Go's [`text/template`](https://pkg.go.dev/text/template) package. Every concept gets its own directory with a short explanation, an annotated example, and the expected output. No exercises, no external dependencies — just standard-library Go.

Target toolchain: **Go 1.27.5** (`go.mod` declares `go 1.27.5`).

## Getting started

```sh
go version              # go1.27.5 or newer
make                    # compile everything and check every step's output
make test               # run the test suites in steps 13 and 14
```

Run a single step either directly or through the Makefile:

```sh
go run ./01-hello
make run-01-hello
make check-01-hello     # go run ./01-hello | diff -u 01-hello/output.txt -
make list               # list all steps
```

Every step's stdout is recorded in `<step>/output.txt`, so `make verify` (part of plain `make`) catches any accidental drift.

## Curriculum

| Step | Directory | Topic |
|------|-----------|-------|
| 01 | [`01-hello`](01-hello/README.md) | `New`, `Parse`, `Must`, `Execute`, literals, comments, escaping delimiters |
| 02 | [`02-data`](02-data/README.md) | Structs, maps, slices, pointers, `.`, `$`, `index`, `len` |
| 03 | [`03-variables-pipelines`](03-variables-pipelines/README.md) | `$x :=`, reassignment, pipelines |
| 04 | [`04-conditionals`](04-conditionals/README.md) | `if`/`else`, truthiness, comparisons, `and`/`or`/`not` |
| 05 | [`05-range`](05-range/README.md) | `range` over slices/maps/channels, `$i, $v`, `else`, `break`, `continue` |
| 06 | [`06-with-scope`](06-with-scope/README.md) | `with`/`else`, rebinding `.`, `$` root, nested scopes |
| 07 | [`07-builtins`](07-builtins/README.md) | Complete built-in function catalog |
| 08 | [`08-custom-funcs`](08-custom-funcs/README.md) | `FuncMap`, signatures, error returns, closures |
| 09 | [`09-define-block`](09-define-block/README.md) | `define`, `template`, `block`, layouts, recursion |
| 10 | [`10-files-and-api`](10-files-and-api/README.md) | `ParseFiles`, `ParseGlob`, `ExecuteTemplate`, `Lookup`, `Templates`, `Clone`, `AddParseTree` |
| 11 | [`11-whitespace`](11-whitespace/README.md) | `{{-` / `-}}` trim markers, formatting clean text |
| 12 | [`12-options-errors-safety`](12-options-errors-safety/README.md) | `missingkey` modes, error handling, concurrency, escaping, delimiters |
| 13 | [`13-testing`](13-testing/README.md) | Table-driven tests, golden files, parse-tree inspection |
| 14 | [`14-capstone`](14-capstone/README.md) | A small multi-file generator bringing it all together |

## Reference

[`API-REFERENCE.md`](API-REFERENCE.md) lists every `text/template` package function, method, built-in template function, custom function, and action used in the tutorial, with links to the step where each appears.

## Conventions

- Each step is a package with `main.go` (and `.tmpl` / test files where relevant), `README.md`, and `output.txt`.
- Steps build on each other; a step only uses concepts introduced earlier.
- `text/template` is the focus throughout. `html/template` is mentioned only where it clarifies what `text/template` does *not* do (step 12).
