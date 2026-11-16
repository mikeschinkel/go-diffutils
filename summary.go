package diffutils

import "slices"

// Defaults for the fields of ChangeBlockSummaryArgs left nil.
const (
	defaultSummaryContextBefore  = 2
	defaultSummaryContextAfter   = 2
	defaultSummaryMaxFullLines   = 5
	defaultSummaryTruncatedLines = 3
)

// ChangeBlockSummary is a shortened view of one change block: its type, how
// many lines it changes, a few lines of context on each side, and its changed
// lines, cut short when the block is long.
type ChangeBlockSummary struct {
	Type          ChangeType // The block's change type
	LineCount     int        // Lines the block changes, from its range's Count
	ContextBefore []string   // Unchanged lines just before the block
	ChangedLines  []string   // The block's lines, all or only the first few
	ContextAfter  []string   // Unchanged lines just after the block
}

// Truncated reports whether ChangedLines holds fewer lines than the block
// changes.
func (s ChangeBlockSummary) Truncated() bool {
	return len(s.ChangedLines) < s.LineCount
}

// ChangeBlockSummaryArgs sets the limits SummarizeChangeBlocks applies. A nil
// field takes its default; a non-nil field is used as given, so 0 means 0.
type ChangeBlockSummaryArgs struct {
	ContextBefore  *int // Context lines before a block (default 2)
	ContextAfter   *int // Context lines after a block (default 2)
	MaxFullLines   *int // Longest block shown in full (default 5)
	TruncatedLines *int // Lines shown of a longer block (default 3)
}

// summaryLimits holds ChangeBlockSummaryArgs with every default applied.
type summaryLimits struct {
	contextBefore  int
	contextAfter   int
	maxFullLines   int
	truncatedLines int
}

// SummarizeChangeBlocks returns one ChangeBlockSummary per entry of
// content.Changes, in the same order. An added block reads NewLines over its
// NewRange, and a deleted block reads OldLines over its OldRange. A range that
// runs past the end of its lines stops at the last line. A change of any other
// type yields a summary with that Type, a LineCount of 0 and no lines, so the
// result stays aligned with Changes. A nil content returns nil, and a nil args
// takes every default.
func SummarizeChangeBlocks(content *DiffContent, args *ChangeBlockSummaryArgs) (summaries []ChangeBlockSummary) {
	var limits summaryLimits

	if content == nil {
		goto end
	}

	limits = newSummaryLimits(args)
	summaries = make([]ChangeBlockSummary, len(content.Changes))
	for i, change := range content.Changes {
		summaries[i] = summarizeChangeBlock(content, change, limits)
	}

end:
	return summaries
}

// newSummaryLimits applies the defaults to the nil fields of args.
func newSummaryLimits(args *ChangeBlockSummaryArgs) summaryLimits {
	if args == nil {
		args = &ChangeBlockSummaryArgs{}
	}
	return summaryLimits{
		contextBefore:  intOrDefault(args.ContextBefore, defaultSummaryContextBefore),
		contextAfter:   intOrDefault(args.ContextAfter, defaultSummaryContextAfter),
		maxFullLines:   intOrDefault(args.MaxFullLines, defaultSummaryMaxFullLines),
		truncatedLines: intOrDefault(args.TruncatedLines, defaultSummaryTruncatedLines),
	}
}

// intOrDefault returns *value, or def when value is nil. A negative value
// counts as 0.
func intOrDefault(value *int, def int) int {
	if value == nil {
		return def
	}
	return max(*value, 0)
}

// summarizeChangeBlock builds the summary of one change.
func summarizeChangeBlock(content *DiffContent, change DiffChange, limits summaryLimits) (summary ChangeBlockSummary) {
	var lines []string
	var lineRange LineRange
	var start, end, shown int

	summary.Type = change.Type

	switch change.Type {
	case LinesAdded:
		lines = content.NewLines
		lineRange = change.NewRange
	case LinesDeleted:
		lines = content.OldLines
		lineRange = change.OldRange
	default:
		goto end
	}

	summary.LineCount = max(lineRange.Count, 0)

	// LineRange is 1-based; start and end index lines, end exclusive
	start = max(lineRange.Start-1, 0)
	end = start + summary.LineCount

	shown = summary.LineCount
	if shown > limits.maxFullLines {
		shown = limits.truncatedLines
	}

	summary.ContextBefore = linesBetween(lines, start-limits.contextBefore, start)
	summary.ChangedLines = linesBetween(lines, start, min(start+shown, end))
	summary.ContextAfter = linesBetween(lines, end, end+limits.contextAfter)

end:
	return summary
}

// linesBetween returns a copy of lines[from:to] with both bounds clamped to
// lines, or nil when nothing lies between them. It copies so a caller that
// edits a summary leaves the DiffContent unchanged.
func linesBetween(lines []string, from, to int) []string {
	from = max(from, 0)
	to = min(to, len(lines))
	if from >= to {
		return nil
	}
	return slices.Clone(lines[from:to])
}
