# 13 — Testing templates

Run: `go run ./13-testing`, `go test ./13-testing -v`, or `make test`.

The example renderer lives in [`template.go`](template.go); [`template_test.go`](template_test.go) shows three complementary testing techniques.

## 1. Table-driven unit tests

Parse the template once, then render a slice of `{name, data, want}` cases and compare exact strings. Because `text/template` output is plain text and deterministic, string equality is usually the best assertion. Also test error paths (e.g. `missingkey=error` with a bad map) the same way.

## 2. Golden files

Store expected output in [`testdata/golden.txt`](testdata/golden.txt) and compare the rendered string against `os.ReadFile`. A `-update` flag regenerates the golden file intentionally (`go test ./13-testing -update`), so expected output changes are explicit.

## 3. Parse-tree inspection

`tmpl.Tree.Root.String()` prints the parsed action tree. `t.Logf` shows it with `go test -v`, which helps when a template fails to parse or behaves unexpectedly. Note that `Tree` is nil for templates produced by `Clone` in some cases — inspect the original parsed template.

See [`output.txt`](output.txt) for the exact stdout.
