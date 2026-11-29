# go-diffutils

Canonical types and algorithms for computing and representing text diffs in Go.

The root package compares string slices (`DiffLines`) and produces the canonical interchange types `DiffContent`, `DiffChange` and `LineRange`, using a port of Python's difflib `SequenceMatcher`. Two adapter modules bridge major Go diff libraries.

## Modules

| Module | Import path | What it is |
|--------|-------------|------------|
| root   | `github.com/mikeschinkel/go-diffutils` | Canonical diff types, `DiffLines`, and the difflib engine (`SequenceMatcher`, unified and context diffs) |
| dmp    | `github.com/mikeschinkel/go-diffutils/dmp` | An `InlineHighlighter` using diff-match-patch (via [sergi/go-diff](https://github.com/sergi/go-diff)) for character-level highlighting; see [dmp/README.md](dmp/README.md) |
| sgdiff | `github.com/mikeschinkel/go-diffutils/sgdiff` | Parses unified diff text into `DiffContent` (via [sourcegraph/go-diff](https://github.com/sourcegraph/go-diff)); see [sgdiff/README.md](sgdiff/README.md) |

Each is a separate Go module with its own version. Install the ones you use:

```sh
go get github.com/mikeschinkel/go-diffutils
go get github.com/mikeschinkel/go-diffutils/dmp
go get github.com/mikeschinkel/go-diffutils/sgdiff
```

Root is tagged `vX.Y.Z`; dmp and sgdiff are tagged `dmp/vX.Y.Z` and `sgdiff/vX.Y.Z`. All three are provisional as of v0.1.0: the API may change in minor releases.

## Examples

Each example is a runnable module whose test checks everything it prints:

- [examples/diff_lines](examples/diff_lines/main.go) compares two texts with `DiffLines` and prints each change block and its summary.
- [examples/full_flow](examples/full_flow/main.go) parses a unified diff with sgdiff, summarizes its change blocks, and highlights the characters that changed with dmp.

[dmp](dmp/README.md#example) and [sgdiff](sgdiff/README.md#example) each have an example of their own. Run one with `go run .` in its directory.

## Why the adapters exist

`DiffContent` is the one type that code consuming diffs reads, such as a diff viewer or a summary. The adapters let a `DiffContent` come from any source rather than from one tool: `DiffLines` compares two texts you already hold, [sgdiff](sgdiff/README.md) parses diff text such as a `.patch` file or `git diff` output, and a git library can convert its own changes (go-gitutil's `FileChanges.ToDiffContent` does). [dmp](dmp/README.md) works in the other direction, adding character-level highlighting within changed lines for whatever displays them.

Each adapter is its own module, so a program that needs only the canonical types does not pull in sourcegraph/go-diff or sergi/go-diff.

## Summarizing change blocks

`SummarizeChangeBlocks` returns a `ChangeBlockSummary` for each entry of a `DiffContent`'s `Changes`, in the same order: a shortened view of the block for a compact display.

```go
content, err := diffutils.DiffLines(oldLines, newLines, "main.go")
if err != nil {
	return err
}
for _, s := range diffutils.SummarizeChangeBlocks(content, nil) {
	fmt.Printf("%s, %d lines\n", s.Type, s.LineCount)
	for _, line := range s.ChangedLines {
		fmt.Println("  " + line)
	}
	if s.Truncated() {
		fmt.Println("  ...")
	}
}
```

Each summary holds:

- `Type`: the block's `ChangeType`.
- `LineCount`: how many lines the block changes.
- `ContextBefore` and `ContextAfter`: the unchanged lines just before and after the block.
- `ChangedLines`: the block's lines, all of them for a short block and only the first few for a long one. `Truncated()` reports when it holds fewer than `LineCount`.

An added block reads `NewLines` and a deleted block reads `OldLines`. A range that runs past the end of its lines stops at the last line, with no error. A change of any other type yields a summary with that `Type` and no lines, so the result always lines up with `Changes`. A nil `DiffContent` returns nil.

A change's `OldRange` and `NewRange` index `OldLines` and `NewLines`, not file lines. When those lines hold only part of a file, such as the lines of a unified diff's hunks, `OldLineNumbers` and `NewLineNumbers` give each entry's line number in its file. A nil slice means entry i is file line i+1, which is what `DiffLines` produces; a non-nil slice has one entry per line.

When the line-number slice for the lines a block reads is set, `ContextBefore` and `ContextAfter` stop where two neighbouring lines' numbers differ by more than 1, so context never runs across the gap between two hunks. A block whose first line follows a gap gets no context before, and one whose last line precedes a gap gets no context after. A nil slice, or one whose length differs from its lines, leaves context as described above.

`ChangeBlockSummaryArgs` sets the limits. Each field is an `*int`: nil takes the default, and any other value is used as given, so 0 means 0.

| Field            | Default | Meaning |
|------------------|---------|---------|
| `ContextBefore`  | 2       | Context lines before a block |
| `ContextAfter`   | 2       | Context lines after a block |
| `MaxFullLines`   | 5       | Longest block shown in full |
| `TruncatedLines` | 3       | Lines shown of a longer block |

```go
before := 0
summaries := diffutils.SummarizeChangeBlocks(content, &diffutils.ChangeBlockSummaryArgs{
	ContextBefore: &before, // no context before; the other fields keep their defaults
})
```

## Local Development

dmp and sgdiff require a **published** version of the root module and carry no `replace` directive, because a consumer never sees a replace — only the require — and a replace would let a wrong require go unnoticed.

The example modules are the exception. They are never released, so each `replace`s the modules it shows with their directories, and CI tests them against the same commit's code.

To build every module from the code on disk, create a Go workspace:

```sh
just work
```

`just work` writes a `go.work` listing every directory that holds a `go.mod`, so it needs no edit when a module is added. Re-run it after adding one.

`go.work` is not committed (it is in `.gitignore`). CI builds and tests with `GOWORK=off`, against the versions each `go.mod` requires, so a change in dmp or sgdiff that depends on an unpublished root change fails in CI until that root version is tagged and required. To see what CI sees locally, prefix a command with `GOWORK=off`:

```sh
cd dmp && GOWORK=off go test ./...
```

`just tidy` runs `go mod tidy` in every module with `GOWORK=off`, and CI fails when any `go.mod` is not tidy. Run `just` to list the other recipes (`test`, `lint`, `vet`, `build`, `ci`, …).

## Releasing

Releases are made by the **Release** GitHub Actions workflow: choose the module (root, dmp or sgdiff) and the version. It refuses a module whose `go.mod` declares the wrong path or carries a `replace`, or whose tag already exists, runs that module's tests, then tags and publishes it.

## License

MIT; see [LICENSE](LICENSE).

`difflib.go` is derived from [pmezard/go-difflib](https://github.com/pmezard/go-difflib), Copyright (c) 2013 Patrick Mezard, and is used under its BSD 3-Clause license, whose full text is included in [LICENSE](LICENSE). Thanks to Patrick Mezard for the port of Python's difflib it is built on.
