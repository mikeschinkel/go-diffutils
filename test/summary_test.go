package test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/mikeschinkel/go-diffutils"
)

// numbered returns n lines named prefix1..prefixN.
func numbered(prefix string, n int) []string {
	lines := make([]string, n)
	for i := range lines {
		lines[i] = fmt.Sprintf("%s%d", prefix, i+1)
	}
	return lines
}

func added(start, count int) diffutils.DiffChange {
	return diffutils.DiffChange{
		Type:     diffutils.LinesAdded,
		NewRange: diffutils.LineRange{Start: start, Count: count},
	}
}

func deleted(start, count int) diffutils.DiffChange {
	return diffutils.DiffChange{
		Type:     diffutils.LinesDeleted,
		OldRange: diffutils.LineRange{Start: start, Count: count},
	}
}

func intPtr(n int) *int {
	return &n
}

// want is the expected summary; nil and empty slices compare equal.
type want struct {
	typ       diffutils.ChangeType
	lineCount int
	before    []string
	changed   []string
	after     []string
	truncated bool
}

func checkSummary(t *testing.T, got diffutils.ChangeBlockSummary, w want) {
	t.Helper()
	if got.Type != w.typ {
		t.Errorf("Type: got %v, want %v", got.Type, w.typ)
	}
	if got.LineCount != w.lineCount {
		t.Errorf("LineCount: got %d, want %d", got.LineCount, w.lineCount)
	}
	if !slices.Equal(got.ContextBefore, w.before) {
		t.Errorf("ContextBefore: got %q, want %q", got.ContextBefore, w.before)
	}
	if !slices.Equal(got.ChangedLines, w.changed) {
		t.Errorf("ChangedLines: got %q, want %q", got.ChangedLines, w.changed)
	}
	if !slices.Equal(got.ContextAfter, w.after) {
		t.Errorf("ContextAfter: got %q, want %q", got.ContextAfter, w.after)
	}
	if got.Truncated() != w.truncated {
		t.Errorf("Truncated(): got %v, want %v", got.Truncated(), w.truncated)
	}
}

func TestSummarizeChangeBlocks(t *testing.T) {
	old := numbered("o", 20)
	new := numbered("n", 20)

	tests := []struct {
		name   string
		change diffutils.DiffChange
		args   *diffutils.ChangeBlockSummaryArgs
		want   want
	}{
		{
			name:   "added block reads NewLines with context on both sides",
			change: added(5, 2),
			want: want{
				typ: diffutils.LinesAdded, lineCount: 2,
				before:  []string{"n3", "n4"},
				changed: []string{"n5", "n6"},
				after:   []string{"n7", "n8"},
			},
		},
		{
			name:   "deleted block reads OldLines with context on both sides",
			change: deleted(10, 3),
			want: want{
				typ: diffutils.LinesDeleted, lineCount: 3,
				before:  []string{"o8", "o9"},
				changed: []string{"o10", "o11", "o12"},
				after:   []string{"o13", "o14"},
			},
		},
		{
			name:   "5-line block is shown in full",
			change: added(5, 5),
			want: want{
				typ: diffutils.LinesAdded, lineCount: 5,
				before:  []string{"n3", "n4"},
				changed: []string{"n5", "n6", "n7", "n8", "n9"},
				after:   []string{"n10", "n11"},
			},
		},
		{
			name:   "6-line block shows its first 3 lines and is truncated",
			change: added(5, 6),
			want: want{
				typ: diffutils.LinesAdded, lineCount: 6,
				before:    []string{"n3", "n4"},
				changed:   []string{"n5", "n6", "n7"},
				after:     []string{"n11", "n12"},
				truncated: true,
			},
		},
		{
			name:   "block at the first line has no context before",
			change: deleted(1, 2),
			want: want{
				typ: diffutils.LinesDeleted, lineCount: 2,
				changed: []string{"o1", "o2"},
				after:   []string{"o3", "o4"},
			},
		},
		{
			name:   "block at the second line has one context line before",
			change: deleted(2, 1),
			want: want{
				typ: diffutils.LinesDeleted, lineCount: 1,
				before:  []string{"o1"},
				changed: []string{"o2"},
				after:   []string{"o3", "o4"},
			},
		},
		{
			name:   "block at the last lines has no context after",
			change: added(19, 2),
			want: want{
				typ: diffutils.LinesAdded, lineCount: 2,
				before:  []string{"n17", "n18"},
				changed: []string{"n19", "n20"},
			},
		},
		{
			name:   "range running past the end stops at the last line",
			change: deleted(19, 4),
			want: want{
				typ: diffutils.LinesDeleted, lineCount: 4,
				before:    []string{"o17", "o18"},
				changed:   []string{"o19", "o20"},
				truncated: true,
			},
		},
		{
			name:   "range starting past the end yields no lines",
			change: added(30, 2),
			want: want{
				typ: diffutils.LinesAdded, lineCount: 2,
				truncated: true,
			},
		},
		{
			name:   "zero-count block keeps context around its position",
			change: deleted(5, 0),
			want: want{
				typ: diffutils.LinesDeleted, lineCount: 0,
				before: []string{"o3", "o4"},
				after:  []string{"o5", "o6"},
			},
		},
		{
			name:   "nil args takes every default",
			change: added(5, 7),
			args:   nil,
			want: want{
				typ: diffutils.LinesAdded, lineCount: 7,
				before:    []string{"n3", "n4"},
				changed:   []string{"n5", "n6", "n7"},
				after:     []string{"n12", "n13"},
				truncated: true,
			},
		},
		{
			name:   "empty args takes every default",
			change: added(5, 7),
			args:   &diffutils.ChangeBlockSummaryArgs{},
			want: want{
				typ: diffutils.LinesAdded, lineCount: 7,
				before:    []string{"n3", "n4"},
				changed:   []string{"n5", "n6", "n7"},
				after:     []string{"n12", "n13"},
				truncated: true,
			},
		},
		{
			name:   "ContextBefore set alone leaves the rest at defaults",
			change: added(5, 7),
			args:   &diffutils.ChangeBlockSummaryArgs{ContextBefore: intPtr(4)},
			want: want{
				typ: diffutils.LinesAdded, lineCount: 7,
				before:    []string{"n1", "n2", "n3", "n4"},
				changed:   []string{"n5", "n6", "n7"},
				after:     []string{"n12", "n13"},
				truncated: true,
			},
		},
		{
			name:   "ContextAfter set alone leaves the rest at defaults",
			change: added(5, 2),
			args:   &diffutils.ChangeBlockSummaryArgs{ContextAfter: intPtr(1)},
			want: want{
				typ: diffutils.LinesAdded, lineCount: 2,
				before:  []string{"n3", "n4"},
				changed: []string{"n5", "n6"},
				after:   []string{"n7"},
			},
		},
		{
			name:   "MaxFullLines set alone leaves the rest at defaults",
			change: added(5, 7),
			args:   &diffutils.ChangeBlockSummaryArgs{MaxFullLines: intPtr(7)},
			want: want{
				typ: diffutils.LinesAdded, lineCount: 7,
				before:  []string{"n3", "n4"},
				changed: []string{"n5", "n6", "n7", "n8", "n9", "n10", "n11"},
				after:   []string{"n12", "n13"},
			},
		},
		{
			name:   "TruncatedLines set alone leaves the rest at defaults",
			change: added(5, 7),
			args:   &diffutils.ChangeBlockSummaryArgs{TruncatedLines: intPtr(1)},
			want: want{
				typ: diffutils.LinesAdded, lineCount: 7,
				before:    []string{"n3", "n4"},
				changed:   []string{"n5"},
				after:     []string{"n12", "n13"},
				truncated: true,
			},
		},
		{
			name:   "context set to 0 means no context",
			change: added(5, 2),
			args: &diffutils.ChangeBlockSummaryArgs{
				ContextBefore: intPtr(0),
				ContextAfter:  intPtr(0),
			},
			want: want{
				typ: diffutils.LinesAdded, lineCount: 2,
				changed: []string{"n5", "n6"},
			},
		},
		{
			name:   "MaxFullLines set to 0 truncates a 4-line block",
			change: added(5, 4),
			args:   &diffutils.ChangeBlockSummaryArgs{MaxFullLines: intPtr(0)},
			want: want{
				typ: diffutils.LinesAdded, lineCount: 4,
				before:    []string{"n3", "n4"},
				changed:   []string{"n5", "n6", "n7"},
				after:     []string{"n9", "n10"},
				truncated: true,
			},
		},
		{
			name:   "TruncatedLines set to 0 shows no lines of a long block",
			change: added(5, 6),
			args:   &diffutils.ChangeBlockSummaryArgs{TruncatedLines: intPtr(0)},
			want: want{
				typ: diffutils.LinesAdded, lineCount: 6,
				before:    []string{"n3", "n4"},
				after:     []string{"n11", "n12"},
				truncated: true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := &diffutils.DiffContent{
				OldLines: old,
				NewLines: new,
				Changes:  []diffutils.DiffChange{tt.change},
			}
			got := diffutils.SummarizeChangeBlocks(content, tt.args)
			if len(got) != 1 {
				t.Fatalf("got %d summaries, want 1", len(got))
			}
			checkSummary(t, got[0], tt.want)
		})
	}
}

func TestSummarizeChangeBlocks_NilContent(t *testing.T) {
	if got := diffutils.SummarizeChangeBlocks(nil, nil); got != nil {
		t.Errorf("got %v, want nil", got)
	}
}

func TestSummarizeChangeBlocks_UnknownTypeKeepsAlignment(t *testing.T) {
	content := &diffutils.DiffContent{
		OldLines: numbered("o", 10),
		NewLines: numbered("n", 10),
		Changes: []diffutils.DiffChange{
			deleted(2, 1),
			{
				Type:     diffutils.ChangeType(7),
				OldRange: diffutils.LineRange{Start: 4, Count: 2},
				NewRange: diffutils.LineRange{Start: 4, Count: 2},
			},
			added(8, 1),
		},
	}

	got := diffutils.SummarizeChangeBlocks(content, nil)
	if len(got) != 3 {
		t.Fatalf("got %d summaries, want 3", len(got))
	}
	checkSummary(t, got[0], want{
		typ: diffutils.LinesDeleted, lineCount: 1,
		before:  []string{"o1"},
		changed: []string{"o2"},
		after:   []string{"o3", "o4"},
	})
	checkSummary(t, got[1], want{typ: diffutils.ChangeType(7)})
	checkSummary(t, got[2], want{
		typ: diffutils.LinesAdded, lineCount: 1,
		before:  []string{"n6", "n7"},
		changed: []string{"n8"},
		after:   []string{"n9", "n10"},
	})
}

func TestSummarizeChangeBlocks_FromDiffLines(t *testing.T) {
	old := []string{"a", "b", "c", "d", "e"}
	new := []string{"a", "b", "X", "d", "e"}
	content, err := diffutils.DiffLines(old, new, "replace")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := diffutils.SummarizeChangeBlocks(content, nil)
	if len(got) != 2 {
		t.Fatalf("got %d summaries, want 2", len(got))
	}
	checkSummary(t, got[0], want{
		typ: diffutils.LinesDeleted, lineCount: 1,
		before:  []string{"a", "b"},
		changed: []string{"c"},
		after:   []string{"d", "e"},
	})
	checkSummary(t, got[1], want{
		typ: diffutils.LinesAdded, lineCount: 1,
		before:  []string{"a", "b"},
		changed: []string{"X"},
		after:   []string{"d", "e"},
	})
}

func TestSummarizeChangeBlocks_CopiesLines(t *testing.T) {
	content := &diffutils.DiffContent{
		NewLines: []string{"a", "b", "c"},
		Changes:  []diffutils.DiffChange{added(2, 1)},
	}
	got := diffutils.SummarizeChangeBlocks(content, nil)
	got[0].ContextBefore[0] = "changed"
	got[0].ChangedLines[0] = "changed"
	got[0].ContextAfter[0] = "changed"
	if !slices.Equal(content.NewLines, []string{"a", "b", "c"}) {
		t.Errorf("summary edits reached NewLines: %q", content.NewLines)
	}
}

func TestChangeBlockSummary_Truncated(t *testing.T) {
	tests := []struct {
		name    string
		summary diffutils.ChangeBlockSummary
		want    bool
	}{
		{"zero value", diffutils.ChangeBlockSummary{}, false},
		{"all lines", diffutils.ChangeBlockSummary{LineCount: 2, ChangedLines: []string{"a", "b"}}, false},
		{"fewer lines", diffutils.ChangeBlockSummary{LineCount: 3, ChangedLines: []string{"a", "b"}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.summary.Truncated(); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

// hunkNumbers returns the file line numbers of lines rebuilt from hunks
// covering file lines first..first+n-1 of each [first, n] pair, in order.
func hunkNumbers(hunks ...[2]int) []int {
	var numbers []int
	for _, h := range hunks {
		for i := range h[1] {
			numbers = append(numbers, h[0]+i)
		}
	}
	return numbers
}

func TestSummarizeChangeBlocks_LineNumbers(t *testing.T) {
	// Ten lines from two hunks: file lines 10-14 then 40-44, so a gap lies
	// between entries 5 and 6 (1-based).
	gap := hunkNumbers([2]int{10, 5}, [2]int{40, 5})

	tests := []struct {
		name    string
		change  diffutils.DiffChange
		numbers []int
		args    *diffutils.ChangeBlockSummaryArgs
		want    want
	}{
		{
			name:    "context before stops at a gap",
			change:  added(7, 1),
			numbers: gap,
			want: want{
				typ: diffutils.LinesAdded, lineCount: 1,
				before:  []string{"n6"},
				changed: []string{"n7"},
				after:   []string{"n8", "n9"},
			},
		},
		{
			name:    "context after stops at a gap",
			change:  added(4, 1),
			numbers: gap,
			want: want{
				typ: diffutils.LinesAdded, lineCount: 1,
				before:  []string{"n2", "n3"},
				changed: []string{"n4"},
				after:   []string{"n5"},
			},
		},
		{
			name:    "block just after a gap has no context before",
			change:  added(6, 2),
			numbers: gap,
			want: want{
				typ: diffutils.LinesAdded, lineCount: 2,
				changed: []string{"n6", "n7"},
				after:   []string{"n8", "n9"},
			},
		},
		{
			name:    "block just before a gap has no context after",
			change:  added(4, 2),
			numbers: gap,
			want: want{
				typ: diffutils.LinesAdded, lineCount: 2,
				before:  []string{"n2", "n3"},
				changed: []string{"n4", "n5"},
			},
		},
		{
			name:    "a gap beyond the context limit changes nothing",
			change:  added(2, 1),
			numbers: gap,
			want: want{
				typ: diffutils.LinesAdded, lineCount: 1,
				before:  []string{"n1"},
				changed: []string{"n2"},
				after:   []string{"n3", "n4"},
			},
		},
		{
			name:    "a gap inside a wider context cuts it",
			change:  added(8, 1),
			numbers: gap,
			args: &diffutils.ChangeBlockSummaryArgs{
				ContextBefore: intPtr(5),
				ContextAfter:  intPtr(5),
			},
			want: want{
				typ: diffutils.LinesAdded, lineCount: 1,
				before:  []string{"n6", "n7"},
				changed: []string{"n8"},
				after:   []string{"n9", "n10"},
			},
		},
		{
			name:    "zero-count block keeps context on each side of a gap at its position",
			change:  added(6, 0),
			numbers: gap,
			want: want{
				typ: diffutils.LinesAdded, lineCount: 0,
				before: []string{"n4", "n5"},
				after:  []string{"n6", "n7"},
			},
		},
		{
			name:    "contiguous numbers not starting at 1 change nothing",
			change:  added(5, 1),
			numbers: hunkNumbers([2]int{100, 10}),
			want: want{
				typ: diffutils.LinesAdded, lineCount: 1,
				before:  []string{"n3", "n4"},
				changed: []string{"n5"},
				after:   []string{"n6", "n7"},
			},
		},
		{
			name:    "nil numbers leave context across the gap",
			change:  added(6, 1),
			numbers: nil,
			want: want{
				typ: diffutils.LinesAdded, lineCount: 1,
				before:  []string{"n4", "n5"},
				changed: []string{"n6"},
				after:   []string{"n7", "n8"},
			},
		},
		{
			name:    "numbers shorter than the lines are ignored",
			change:  added(6, 1),
			numbers: gap[:9],
			want: want{
				typ: diffutils.LinesAdded, lineCount: 1,
				before:  []string{"n4", "n5"},
				changed: []string{"n6"},
				after:   []string{"n7", "n8"},
			},
		},
		{
			name:    "numbers longer than the lines are ignored",
			change:  added(6, 1),
			numbers: append(slices.Clone(gap), 45),
			want: want{
				typ: diffutils.LinesAdded, lineCount: 1,
				before:  []string{"n4", "n5"},
				changed: []string{"n6"},
				after:   []string{"n7", "n8"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := &diffutils.DiffContent{
				NewLines:       numbered("n", 10),
				NewLineNumbers: tt.numbers,
				Changes:        []diffutils.DiffChange{tt.change},
			}
			got := diffutils.SummarizeChangeBlocks(content, tt.args)
			if len(got) != 1 {
				t.Fatalf("got %d summaries, want 1", len(got))
			}
			checkSummary(t, got[0], tt.want)
		})
	}
}

func TestSummarizeChangeBlocks_LineNumbersFollowChangeType(t *testing.T) {
	// OldLines has a gap between entries 3 and 4; NewLines has none. Each
	// block's context follows only the numbers of the lines it reads.
	content := &diffutils.DiffContent{
		OldLines:       numbered("o", 6),
		NewLines:       numbered("n", 6),
		OldLineNumbers: hunkNumbers([2]int{1, 3}, [2]int{20, 3}),
		NewLineNumbers: hunkNumbers([2]int{1, 6}),
		Changes:        []diffutils.DiffChange{deleted(4, 1), added(4, 1)},
	}

	got := diffutils.SummarizeChangeBlocks(content, nil)
	if len(got) != 2 {
		t.Fatalf("got %d summaries, want 2", len(got))
	}
	checkSummary(t, got[0], want{
		typ: diffutils.LinesDeleted, lineCount: 1,
		changed: []string{"o4"},
		after:   []string{"o5", "o6"},
	})
	checkSummary(t, got[1], want{
		typ: diffutils.LinesAdded, lineCount: 1,
		before:  []string{"n2", "n3"},
		changed: []string{"n4"},
		after:   []string{"n5", "n6"},
	})
}

func TestDiffLines_LeavesLineNumbersNil(t *testing.T) {
	content, err := diffutils.DiffLines([]string{"a", "b"}, []string{"a", "c"}, "x")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if content.OldLineNumbers != nil || content.NewLineNumbers != nil {
		t.Errorf("got OldLineNumbers %v, NewLineNumbers %v, want both nil",
			content.OldLineNumbers, content.NewLineNumbers)
	}
}
