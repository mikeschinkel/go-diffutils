// Command full_flow shows go-diffutils's modules working together: sgdiff
// parses a unified diff into a DiffContent, diffutils summarizes each of its
// change blocks, and dmp highlights the characters that differ within each
// replaced line.
package main

import (
	"fmt"
	"log"

	"github.com/mikeschinkel/go-diffutils"
	"github.com/mikeschinkel/go-diffutils/dmp"
	"github.com/mikeschinkel/go-diffutils/sgdiff"
)

// patch replaces two lines of config.yaml and adds a third, in a hunk that
// starts at line 12, so the change ranges index the rebuilt lines rather
// than the file's.
const patch = `--- a/config.yaml
+++ b/config.yaml
@@ -12,4 +12,5 @@
 server:
-  host: localhost
-  port: 8080
+  host: example.com
+  port: 8443
+  tls: true
 debug: false
`

func main() {
	contents, err := sgdiff.ParseUnifiedDiff(patch)
	if err != nil {
		log.Fatal(err)
	}

	highlighter := dmp.NewHighlighter(nil)
	for _, content := range contents {
		fmt.Println(content.Label)

		summaries := diffutils.SummarizeChangeBlocks(content, nil)
		for _, s := range summaries {
			fmt.Printf("  %s, %d lines\n", s.Type, s.LineCount)
			for _, line := range s.ChangedLines {
				fmt.Printf("    %q\n", line)
			}
		}

		// A deleted block directly followed by an added block is a
		// replacement, so pair their lines and highlight what changed.
		fmt.Println("  Highlighted replacements:")
		for i := 0; i+1 < len(summaries); i++ {
			deleted, added := summaries[i], summaries[i+1]
			if deleted.Type != diffutils.LinesDeleted || added.Type != diffutils.LinesAdded {
				continue
			}
			pairs := min(len(deleted.ChangedLines), len(added.ChangedLines))
			for j := range pairs {
				oldOut, newOut := highlighter.HighlightInline(deleted.ChangedLines[j], added.ChangedLines[j])
				fmt.Printf("    - %q\n", oldOut)
				fmt.Printf("    + %q\n", newOut)
			}
			i++
		}
	}
}
