// Command highlight shows dmp's Highlighter marking the characters that differ
// between an old and a new version of a changed line. It prints each result
// with %q so the ANSI escape codes the Highlighter adds are visible.
package main

import (
	"fmt"

	"github.com/mikeschinkel/go-diffutils/dmp"
)

func main() {
	pairs := [][2]string{
		{"hello world", "hello there"},
		{`	fmt.Println("hello")`, `	fmt.Println("hello, world")`},
	}

	fmt.Println("Default colors (red deleted, green inserted):")
	h := dmp.NewHighlighter(nil)
	for _, pair := range pairs {
		oldOut, newOut := h.HighlightInline(pair[0], pair[1])
		fmt.Printf("  old: %q\n", oldOut)
		fmt.Printf("  new: %q\n", newOut)
	}

	fmt.Println("Custom colors (bright red deleted, bright green inserted):")
	h = dmp.NewHighlighter(&dmp.HighlighterArgs{
		DeletedColor:  "91",
		InsertedColor: "92",
	})
	oldOut, newOut := h.HighlightInline(pairs[0][0], pairs[0][1])
	fmt.Printf("  old: %q\n", oldOut)
	fmt.Printf("  new: %q\n", newOut)
}
