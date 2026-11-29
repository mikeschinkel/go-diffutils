# Plan: sgdiff ranges index its rebuilt lines

Mike's answers: Q1 C — ranges index the rebuilt OldLines/NewLines, and DiffContent's OldLineNumbers/NewLineNumbers (added by E-2705) carry each line's file line number. Q2 A — E-2705 lands and is released first; this task is blocked by it.

- sgdiff/go.mod (and sgdiff/test/go.mod) require the root version that E-2705's release tags.
- `fileDiffToContent`: while rebuilding lines from each hunk, record each old and new line's file line number (from `OrigStartLine` / `NewStartLine`, advanced per context/deleted/added line) into `OldLineNumbers` / `NewLineNumbers`.
- `hunkToChanges` gains the rebuilt-line offsets of its hunk, so `OldRange.Start` / `NewRange.Start` are rebuilt-line indexes (1-based). Only `ParseUnifiedDiff` uses the offsets; `ParseUnifiedDiffWithContent` keeps file line numbers, since its lines are whole files, and sets no line-number fields.
- Tests in sgdiff/test: a hunk at line 10, a two-hunk diff, and a two-file diff, each checking ranges, line numbers, and that `SummarizeChangeBlocks` returns the changed lines and stops context at the gap between hunks.
- `ParseUnifiedDiff`'s doc comment and sgdiff/README.md say how ranges and line numbers are numbered.
- sgdiff/examples/parse prints the line numbers too, and examples/full_flow's patch uses a hunk past line 1; update both Output blocks.
