// Command parse parses a unified diff of two files with
// sgdiff.ParseUnifiedDiff and prints the DiffContent it returns for each file:
// its label, the lines rebuilt from the hunks with their file line numbers,
// and its change blocks, whose ranges index the rebuilt lines.
package main

import (
	"fmt"
	"log"

	"github.com/mikeschinkel/go-diffutils/sgdiff"
)

// patch is the kind of text `git diff` prints, covering two files.
const patch = `diff --git a/greet.go b/greet.go
--- a/greet.go
+++ b/greet.go
@@ -1,3 +1,3 @@
 package greet
 
-const Greeting = "hello"
+const Greeting = "hello, world"
diff --git a/notes.txt b/notes.txt
--- a/notes.txt
+++ b/notes.txt
@@ -8,2 +8,4 @@
 first note
+second note
+third note
 last note
`

func main() {
	contents, err := sgdiff.ParseUnifiedDiff(patch)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%d files\n", len(contents))
	for _, content := range contents {
		fmt.Println()
		fmt.Printf("%s: %d old lines, %d new lines\n",
			content.Label, len(content.OldLines), len(content.NewLines))
		fmt.Printf("  old file lines %v, new file lines %v\n",
			content.OldLineNumbers, content.NewLineNumbers)
		for _, change := range content.Changes {
			fmt.Printf("  %s: old %d+%d, new %d+%d\n",
				change.Type,
				change.OldRange.Start, change.OldRange.Count,
				change.NewRange.Start, change.NewRange.Count,
			)
		}
	}
}
