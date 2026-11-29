# Plan: example modules for go-diffutils

Examples per module (Mike's answer: one per module plus one combined at root), each under the directory of the module it shows so that module's release builds and tests it:

- `examples/diff_lines` (root): `diffutils.DiffLines` on two short texts; print each change, then `SummarizeChangeBlocks` with default args.
- `dmp/examples/highlight`: `dmp.NewHighlighter(nil)` and `HighlightInline` on a pair of changed lines; print both results.
- `sgdiff/examples/parse`: `sgdiff.ParseUnifiedDiff` on an embedded unified diff string; print each file's label and changes.
- `examples/full_flow` (root): parse an embedded unified diff with sgdiff, summarize each block, and highlight each changed line pair with dmp.

Each go.mod: `require` the modules shown and `replace` each with its directory in the same commit (`=> ../..` and so on), so CI and releases test the commit's code. Tidy each with GOWORK=off.

Each module gets `main_test.go` in package main with `func Example() { main() }` and an `// Output:` block holding its exact output. Inputs are fixed strings in the source, so output is deterministic.

Then run `just work`, `just ensure-valid`, `gomion repo setup` and `gomion repo setup --check`; update README.md, dmp/README.md and sgdiff/README.md with links. Commit the examples, the regenerated workflows and the README edits together.
