package test

import (
	"slices"
	"testing"

	"github.com/mikeschinkel/go-diffutils"
	"github.com/mikeschinkel/go-diffutils/sgdiff"
)

func TestParseUnifiedDiff_Simple(t *testing.T) {
	diffText := `--- a/hello.go
+++ b/hello.go
@@ -1,3 +1,4 @@
 package main

+import "fmt"
 func main() {
`

	contents, err := sgdiff.ParseUnifiedDiff(diffText)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(contents) != 1 {
		t.Fatalf("expected 1 file diff, got %d", len(contents))
	}

	dc := contents[0]
	if dc.Label != "hello.go" {
		t.Errorf("expected label 'hello.go', got %q", dc.Label)
	}
	if len(dc.Changes) == 0 {
		t.Error("expected at least 1 change")
	}
}

func TestParseUnifiedDiff_MultiFile(t *testing.T) {
	diffText := `--- a/file1.go
+++ b/file1.go
@@ -1,2 +1,3 @@
 package main
+// added comment

--- a/file2.go
+++ b/file2.go
@@ -1,3 +1,2 @@
 package util
-// removed comment

`

	contents, err := sgdiff.ParseUnifiedDiff(diffText)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(contents) != 2 {
		t.Fatalf("expected 2 file diffs, got %d", len(contents))
	}
	if contents[0].Label != "file1.go" {
		t.Errorf("expected label 'file1.go', got %q", contents[0].Label)
	}
	if contents[1].Label != "file2.go" {
		t.Errorf("expected label 'file2.go', got %q", contents[1].Label)
	}
}

func TestParseUnifiedDiff_Empty(t *testing.T) {
	contents, err := sgdiff.ParseUnifiedDiff("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(contents) != 0 {
		t.Errorf("expected 0 contents for empty input, got %d", len(contents))
	}
}

func TestParseUnifiedDiffWithContent(t *testing.T) {
	diffText := `--- a/test.go
+++ b/test.go
@@ -2,2 +2,3 @@
 line2
+inserted
 line3
`
	oldFull := []string{"line1", "line2", "line3"}
	newFull := []string{"line1", "line2", "inserted", "line3"}

	content, err := sgdiff.ParseUnifiedDiffWithContent(diffText, oldFull, newFull)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if content == nil {
		t.Fatal("expected non-nil content")
	}
	if len(content.OldLines) != 3 {
		t.Errorf("expected 3 old lines, got %d", len(content.OldLines))
	}
	if len(content.NewLines) != 4 {
		t.Errorf("expected 4 new lines, got %d", len(content.NewLines))
	}
	want := []wantChange{{diffutils.LinesAdded, 3, 0, 3, 1}}
	var got []wantChange
	for _, c := range content.Changes {
		got = append(got, wantChange{c.Type, c.OldRange.Start, c.OldRange.Count, c.NewRange.Start, c.NewRange.Count})
	}
	if !slices.Equal(got, want) {
		t.Errorf("Changes: got %v, want %v (file line numbers)", got, want)
	}
	if content.OldLineNumbers != nil || content.NewLineNumbers != nil {
		t.Errorf("expected nil line numbers, got %v and %v", content.OldLineNumbers, content.NewLineNumbers)
	}
}

// wantChange is a DiffChange written as type, then old and new range starts
// and counts, to keep the range tables below short.
type wantChange struct {
	typ                diffutils.ChangeType
	oldStart, oldCount int
	newStart, newCount int
}

// wantSummary is the part of a ChangeBlockSummary the range tests check.
type wantSummary struct {
	before, changed, after []string
}

func TestParseUnifiedDiff_RangesIndexRebuiltLines(t *testing.T) {
	tests := []struct {
		name       string
		diffText   string
		file       int
		oldLines   []string
		newLines   []string
		oldNumbers []int
		newNumbers []int
		changes    []wantChange
		summaries  []wantSummary
	}{
		{
			name: "hunk past line 1",
			diffText: `--- a/f.txt
+++ b/f.txt
@@ -10,3 +10,3 @@
 a
-b
+B
 c
`,
			oldLines:   []string{"a", "b", "c"},
			newLines:   []string{"a", "B", "c"},
			oldNumbers: []int{10, 11, 12},
			newNumbers: []int{10, 11, 12},
			changes: []wantChange{
				{diffutils.LinesDeleted, 2, 1, 2, 0},
				{diffutils.LinesAdded, 3, 0, 2, 1},
			},
			summaries: []wantSummary{
				{before: []string{"a"}, changed: []string{"b"}, after: []string{"c"}},
				{before: []string{"a"}, changed: []string{"B"}, after: []string{"c"}},
			},
		},
		{
			name: "two hunks",
			diffText: `--- a/f.txt
+++ b/f.txt
@@ -2,3 +2,3 @@
 a
-b
+B
 c
@@ -20,3 +20,4 @@
 x
 y
+Y
 z
`,
			oldLines:   []string{"a", "b", "c", "x", "y", "z"},
			newLines:   []string{"a", "B", "c", "x", "y", "Y", "z"},
			oldNumbers: []int{2, 3, 4, 20, 21, 22},
			newNumbers: []int{2, 3, 4, 20, 21, 22, 23},
			changes: []wantChange{
				{diffutils.LinesDeleted, 2, 1, 2, 0},
				{diffutils.LinesAdded, 3, 0, 2, 1},
				{diffutils.LinesAdded, 6, 0, 6, 1},
			},
			summaries: []wantSummary{
				{before: []string{"a"}, changed: []string{"b"}, after: []string{"c"}},
				{before: []string{"a"}, changed: []string{"B"}, after: []string{"c"}},
				{before: []string{"x", "y"}, changed: []string{"Y"}, after: []string{"z"}},
			},
		},
		{
			name: "second file of two",
			diffText: `--- a/one.txt
+++ b/one.txt
@@ -1,2 +1,2 @@
-p
+P
 q
--- a/two.txt
+++ b/two.txt
@@ -7,3 +7,2 @@
 m
-n
 o
`,
			file:       1,
			oldLines:   []string{"m", "n", "o"},
			newLines:   []string{"m", "o"},
			oldNumbers: []int{7, 8, 9},
			newNumbers: []int{7, 8},
			changes: []wantChange{
				{diffutils.LinesDeleted, 2, 1, 2, 0},
			},
			summaries: []wantSummary{
				{before: []string{"m"}, changed: []string{"n"}, after: []string{"o"}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			contents, err := sgdiff.ParseUnifiedDiff(tt.diffText)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.file >= len(contents) {
				t.Fatalf("expected at least %d file diffs, got %d", tt.file+1, len(contents))
			}
			dc := contents[tt.file]

			if !slices.Equal(dc.OldLines, tt.oldLines) {
				t.Errorf("OldLines: got %q, want %q", dc.OldLines, tt.oldLines)
			}
			if !slices.Equal(dc.NewLines, tt.newLines) {
				t.Errorf("NewLines: got %q, want %q", dc.NewLines, tt.newLines)
			}
			if !slices.Equal(dc.OldLineNumbers, tt.oldNumbers) {
				t.Errorf("OldLineNumbers: got %v, want %v", dc.OldLineNumbers, tt.oldNumbers)
			}
			if !slices.Equal(dc.NewLineNumbers, tt.newNumbers) {
				t.Errorf("NewLineNumbers: got %v, want %v", dc.NewLineNumbers, tt.newNumbers)
			}

			var got []wantChange
			for _, c := range dc.Changes {
				got = append(got, wantChange{c.Type, c.OldRange.Start, c.OldRange.Count, c.NewRange.Start, c.NewRange.Count})
			}
			if !slices.Equal(got, tt.changes) {
				t.Errorf("Changes: got %v, want %v", got, tt.changes)
			}

			summaries := diffutils.SummarizeChangeBlocks(dc, nil)
			if len(summaries) != len(tt.summaries) {
				t.Fatalf("expected %d summaries, got %d", len(tt.summaries), len(summaries))
			}
			for i, s := range summaries {
				want := tt.summaries[i]
				if !slices.Equal(s.ContextBefore, want.before) {
					t.Errorf("summary %d ContextBefore: got %q, want %q", i, s.ContextBefore, want.before)
				}
				if !slices.Equal(s.ChangedLines, want.changed) {
					t.Errorf("summary %d ChangedLines: got %q, want %q", i, s.ChangedLines, want.changed)
				}
				if !slices.Equal(s.ContextAfter, want.after) {
					t.Errorf("summary %d ContextAfter: got %q, want %q", i, s.ContextAfter, want.after)
				}
			}
		})
	}
}
