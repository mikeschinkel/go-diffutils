# dmp

`github.com/mikeschinkel/go-diffutils/dmp` highlights the characters that changed within a pair of changed lines. go-diffutils' own diffs work a line at a time; dmp is for showing, inside a replaced line, which words or characters differ.

It implements go-diffutils' [`InlineHighlighter`](../README.md) interface with Google's diff-match-patch algorithm, through [sergi/go-diff](https://github.com/sergi/go-diff).

```sh
go get github.com/mikeschinkel/go-diffutils/dmp
```

## Usage

`HighlightInline` returns both lines with ANSI color codes around the deleted characters of the old line and the inserted characters of the new one:

```go
h := dmp.NewHighlighter(nil) // red for deleted, green for inserted
oldOut, newOut := h.HighlightInline("hello world", "hello there")
fmt.Println(oldOut) // "hello " then "world" in red
fmt.Println(newOut) // "hello " then "there" in green
```

`HighlighterArgs` sets other ANSI color codes; a field left empty keeps its default:

```go
h := dmp.NewHighlighter(&dmp.HighlighterArgs{
	DeletedColor:  "91", // bright red
	InsertedColor: "92", // bright green
})
```

## Example

[examples/highlight](examples/highlight/main.go) highlights two pairs of changed lines with the default colors and one with custom colors, printing each result with `%q` so the ANSI codes show. Run it with `go run .` in that directory.

## License

MIT; see [LICENSE](../LICENSE).
