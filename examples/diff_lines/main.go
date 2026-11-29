// Command diff_lines compares two versions of a short text with
// diffutils.DiffLines, prints each change block it finds, then prints the
// SummarizeChangeBlocks summary of each block.
package main

import (
	"fmt"
	"log"

	"github.com/mikeschinkel/go-diffutils"
)

func main() {
	oldLines := []string{
		"package main",
		"",
		"func main() {",
		`	fmt.Println("hello")`,
		"}",
	}
	newLines := []string{
		"package main",
		"",
		`import "fmt"`,
		"",
		"func main() {",
		`	fmt.Println("hello, world")`,
		"}",
	}

	content, err := diffutils.DiffLines(oldLines, newLines, "main.go")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%s: %d change blocks\n", content.Label, len(content.Changes))
	for _, change := range content.Changes {
		fmt.Printf("  %s: old %d+%d, new %d+%d\n",
			change.Type,
			change.OldRange.Start, change.OldRange.Count,
			change.NewRange.Start, change.NewRange.Count,
		)
	}

	fmt.Println()
	fmt.Println("Summaries:")
	for _, s := range diffutils.SummarizeChangeBlocks(content, nil) {
		fmt.Printf("%s, %d lines\n", s.Type, s.LineCount)
		for _, line := range s.ContextBefore {
			fmt.Printf("    %q\n", line)
		}
		for _, line := range s.ChangedLines {
			fmt.Printf("  > %q\n", line)
		}
		for _, line := range s.ContextAfter {
			fmt.Printf("    %q\n", line)
		}
		if s.Truncated() {
			fmt.Println("  ...")
		}
	}
}
