# sgdiff

`github.com/mikeschinkel/go-diffutils/sgdiff` parses unified diff text into go-diffutils' canonical [`DiffContent`](../README.md), so a diff you only have as text (a `.patch` file, `git diff` output, a diff from a code review API) can feed anything that reads `DiffContent`.

It wraps [sourcegraph/go-diff](https://github.com/sourcegraph/go-diff), which parses standard and Git extended unified diffs, including diffs of several files.

```sh
go get github.com/mikeschinkel/go-diffutils/sgdiff
```

## Usage

`ParseUnifiedDiff` returns one `DiffContent` per file in the diff. A unified diff holds only its hunks, not whole files, so `OldLines` and `NewLines` are rebuilt from the hunks' lines. Each change's `OldRange` and `NewRange` index those rebuilt lines (1-based), whatever line a hunk starts at, and `OldLineNumbers` and `NewLineNumbers` give each rebuilt line's line number in its file. The result can go straight to `diffutils.SummarizeChangeBlocks`, whose context stops at the gap between two hunks:

```go
contents, err := sgdiff.ParseUnifiedDiff(patchText)
if err != nil {
	return err
}
for _, content := range contents {
	fmt.Println(content.Label, len(content.Changes), "change blocks")
}
```

When you have both files in full, `ParseUnifiedDiffWithContent` lays the first file's hunks over them, so the result carries complete `OldLines` and `NewLines`, its ranges are file line numbers, and its line-number fields stay nil:

```go
content, err := sgdiff.ParseUnifiedDiffWithContent(patchText, oldLines, newLines)
```

## Example

[examples/parse](examples/parse/main.go) parses a two-file unified diff and prints each file's label, how many lines it rebuilt, their file line numbers, and its change blocks. Run it with `go run .` in that directory.

## License

MIT; see [LICENSE](../LICENSE).
