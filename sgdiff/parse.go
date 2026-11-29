package sgdiff

import (
	"strings"

	"github.com/mikeschinkel/go-diffutils"
	"github.com/sourcegraph/go-diff/diff"
)

// ParseUnifiedDiff parses unified diff text (standard or Git extended)
// into DiffContent slices, one per file. Since unified diffs contain only
// hunks (not full file content), OldLines and NewLines are rebuilt from the
// hunks' lines, in hunk order. Each change's OldRange and NewRange are 1-based
// indexes into those rebuilt lines, and OldLineNumbers and NewLineNumbers give
// each rebuilt line's line number in its file.
func ParseUnifiedDiff(text string) (contents []*diffutils.DiffContent, err error) {
	var fileDiffs []*diff.FileDiff

	fileDiffs, err = diff.ParseMultiFileDiff([]byte(text))
	if err != nil {
		err = NewErr(ErrParseDiff, "text_len", len(text), err)
		goto end
	}

	for _, fd := range fileDiffs {
		var dc *diffutils.DiffContent
		dc, err = fileDiffToContent(fd)
		if err != nil {
			goto end
		}
		contents = append(contents, dc)
	}

end:
	return contents, err
}

// ParseUnifiedDiffWithContent overlays parsed hunks onto full file content,
// producing a DiffContent with complete OldLines and NewLines. Since those are
// whole files, each change's ranges are file line numbers and the
// line-number fields stay nil.
func ParseUnifiedDiffWithContent(diffText string, oldFull, newFull []string) (content *diffutils.DiffContent, err error) {
	var fileDiffs []*diff.FileDiff

	fileDiffs, err = diff.ParseMultiFileDiff([]byte(diffText))
	if err != nil {
		err = NewErr(ErrParseDiff, "text_len", len(diffText), err)
		goto end
	}

	if len(fileDiffs) == 0 {
		content = &diffutils.DiffContent{
			OldLines: oldFull,
			NewLines: newFull,
		}
		goto end
	}

	content = &diffutils.DiffContent{
		OldLines: oldFull,
		NewLines: newFull,
		Label:    extractLabel(fileDiffs[0]),
	}

	for _, hunk := range fileDiffs[0].Hunks {
		content.Changes = append(content.Changes, hunkToChanges(hunk, int(hunk.OrigStartLine), int(hunk.NewStartLine))...)
	}

end:
	return content, err
}

// fileDiffToContent converts a single parsed FileDiff into DiffContent.
// Since unified diffs only contain hunks, we reconstruct partial line content,
// recording each line's file line number, and number each hunk's changes from
// where its lines start in the rebuilt content.
func fileDiffToContent(fd *diff.FileDiff) (content *diffutils.DiffContent, err error) {
	var oldLines, newLines []string
	var oldNumbers, newNumbers []int

	content = &diffutils.DiffContent{
		Label: extractLabel(fd),
	}

	for _, hunk := range fd.Hunks {
		// 1-based indexes of the hunk's first lines in the rebuilt content
		oldStart := len(oldLines) + 1
		newStart := len(newLines) + 1

		oldNumber := int(hunk.OrigStartLine)
		newNumber := int(hunk.NewStartLine)
		bodyLines := strings.Split(string(hunk.Body), "\n")
		for _, line := range bodyLines {
			if len(line) == 0 {
				continue
			}
			switch line[0] {
			case ' ':
				oldLines = append(oldLines, line[1:])
				oldNumbers = append(oldNumbers, oldNumber)
				oldNumber++
				newLines = append(newLines, line[1:])
				newNumbers = append(newNumbers, newNumber)
				newNumber++
			case '-':
				oldLines = append(oldLines, line[1:])
				oldNumbers = append(oldNumbers, oldNumber)
				oldNumber++
			case '+':
				newLines = append(newLines, line[1:])
				newNumbers = append(newNumbers, newNumber)
				newNumber++
			}
		}
		content.Changes = append(content.Changes, hunkToChanges(hunk, oldStart, newStart)...)
	}

	content.OldLines = oldLines
	content.NewLines = newLines
	content.OldLineNumbers = oldNumbers
	content.NewLineNumbers = newNumbers

	return content, nil
}

// hunkToChanges converts a single hunk into DiffChange entries. oldLine and
// newLine number the hunk's first old and new lines, so the ranges count from
// them: file line numbers, or indexes into rebuilt lines.
func hunkToChanges(hunk *diff.Hunk, oldLine, newLine int) []diffutils.DiffChange {
	var changes []diffutils.DiffChange
	bodyLines := strings.Split(string(hunk.Body), "\n")

	i := 0
	for i < len(bodyLines) {
		line := bodyLines[i]
		if len(line) == 0 {
			i++
			continue
		}

		switch line[0] {
		case ' ':
			// Context line — advance both
			oldLine++
			newLine++
			i++
		case '-':
			// Count contiguous deletions
			start := oldLine
			count := 0
			for i < len(bodyLines) && len(bodyLines[i]) > 0 && bodyLines[i][0] == '-' {
				count++
				oldLine++
				i++
			}
			changes = append(changes, diffutils.DiffChange{
				Type: diffutils.LinesDeleted,
				OldRange: diffutils.LineRange{
					Start: start,
					Count: count,
				},
				NewRange: diffutils.LineRange{
					Start: newLine,
					Count: 0,
				},
			})
		case '+':
			// Count contiguous additions
			start := newLine
			count := 0
			for i < len(bodyLines) && len(bodyLines[i]) > 0 && bodyLines[i][0] == '+' {
				count++
				newLine++
				i++
			}
			changes = append(changes, diffutils.DiffChange{
				Type: diffutils.LinesAdded,
				OldRange: diffutils.LineRange{
					Start: oldLine,
					Count: 0,
				},
				NewRange: diffutils.LineRange{
					Start: start,
					Count: count,
				},
			})
		default:
			i++
		}
	}

	return changes
}

// extractLabel returns a display label from a FileDiff.
func extractLabel(fd *diff.FileDiff) string {
	if fd.NewName != "" && fd.NewName != "/dev/null" {
		return strings.TrimPrefix(fd.NewName, "b/")
	}
	if fd.OrigName != "" && fd.OrigName != "/dev/null" {
		return strings.TrimPrefix(fd.OrigName, "a/")
	}
	return ""
}
