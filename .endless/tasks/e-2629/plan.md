# Plan: ChangeBlockSummary in go-diffutils, the baseline, and module READMEs

## ChangeBlockSummary (root module, new file summary.go)
- `ChangeBlockSummary{Type ChangeType; LineCount int; ContextBefore, ChangedLines, ContextAfter []string}` with `Truncated() bool`, true when len(ChangedLines) < LineCount.
- `ChangeBlockSummaryArgs{ContextBefore, ContextAfter, MaxFullLines, TruncatedLines *int}`. A nil args, or a nil field, means that field's default: 2, 2, 5 and 3. A non-nil field is used as given, so 0 means 0.
- `SummarizeChangeBlocks(content *DiffContent, args *ChangeBlockSummaryArgs) []ChangeBlockSummary` returns one summary per entry of content.Changes, in the same order:
  - LinesAdded reads NewLines over NewRange; LinesDeleted reads OldLines over OldRange.
  - ContextBefore lines come from just before the range, and ContextAfter lines from just after it.
  - A block with LineCount <= MaxFullLines shows every changed line; a longer one shows its first TruncatedLines lines.
  - A range that runs past the end of its lines stops at the last line, with no error.
  - Any other ChangeType yields a summary with that Type, LineCount 0 and no lines.
  - A nil content returns nil.
- The root README documents it.

## Tests (ED-1650)
- New root test/ module (go.mod with `replace ../`) holds the summary tests plus compute_test.go and difflib_test.go moved out of the root package. dmp/test/ and sgdiff/test/ take those modules' tests. Every existing test already uses only exported names, so a move changes the package to test and adds an import.

## READMEs
- New sgdiff/README.md and dmp/README.md: what each adapter is for, what library it wraps, and a short example (sgdiff: parse unified diff text such as a .patch file or git diff output into DiffContent; dmp: character-level highlighting within changed lines).
- Root README: a section explaining that the adapters exist so DiffContent can come from any source (diff text, two texts, git), not only one tool, and linking each adapter's README.

## Baseline
- Every go.mod says go 1.27.0.
- test.yml and release.yml are regenerated with `gomion repo setup`. The installed gomion lacks the command, so build gomion from a scratch go.work outside both repos (as E-2529 did). Don't hand-edit the generated files.
- The justfile's linter is v2.15.0, and every module lints clean.

## Release
- Propose root v0.2.0 in the task's notes. dmp and sgdiff change only in tests and READMEs. The owner runs the Release workflow.
