package diffutils

// DiffContent holds diff data for two versions of text.
// It is the canonical interchange type for all diff operations in this package.
//
// Each DiffChange's OldRange and NewRange index OldLines and NewLines, never
// file lines. When OldLines or NewLines holds only part of a file, such as the
// lines of a unified diff's hunks, OldLineNumbers and NewLineNumbers give each
// entry's line number in its file. A nil slice means entry i is file line i+1;
// a non-nil slice has one entry per line.
type DiffContent struct {
	OldLines       []string     // "Before" lines, one entry per line
	NewLines       []string     // "After" lines, one entry per line
	OldLineNumbers []int        // File line number of each OldLines entry; nil means i+1
	NewLineNumbers []int        // File line number of each NewLines entry; nil means i+1
	Changes        []DiffChange // Change blocks (additions and deletions)
	Label          string       // Display label (filename, path, etc.)
}

// DiffChange represents a contiguous block of added or deleted lines.
type DiffChange struct {
	Type     ChangeType
	OldRange LineRange
	NewRange LineRange
}

// ChangeType indicates whether lines were added or deleted in a diff.
type ChangeType int

const (
	// LinesAdded means lines exist in new but not old.
	LinesAdded ChangeType = iota
	// LinesDeleted means lines exist in old but not new.
	LinesDeleted
)

// String returns a human-readable representation of the change type.
func (ct ChangeType) String() string {
	switch ct {
	case LinesAdded:
		return "added"
	case LinesDeleted:
		return "deleted"
	default:
		return "unknown"
	}
}

// LineRange is a 1-based range of a DiffContent's lines: Start 1 is the first
// entry of OldLines or NewLines. OldLineNumbers and NewLineNumbers map an entry
// to its file line.
type LineRange struct {
	Start int // 1-based index of the range's first line in OldLines or NewLines
	Count int // Number of lines in the range
}
