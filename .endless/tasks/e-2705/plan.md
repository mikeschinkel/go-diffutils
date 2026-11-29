# Plan: file line numbers on DiffContent

Mike's answers on E-2704: Q1 C (rebuilt-line ranges plus per-line file line numbers on DiffContent); Q2 A (the root change is its own task, landed and released before sgdiff uses it).

- Add to `DiffContent` in types.go:
  - `OldLineNumbers []int` — the file line number of each `OldLines` entry; nil means entry i is file line i+1.
  - `NewLineNumbers []int` — the same for `NewLines`.
  Doc comments say a non-nil slice has one entry per line, and that `OldRange`/`NewRange` always index `OldLines`/`NewLines`, never file lines.
- Clarify the `LineRange` doc comment: 1-based index into the DiffContent's lines.
- `SummarizeChangeBlocks`: when the line-number slice for the lines it reads is set, stop `ContextBefore` and `ContextAfter` at the first place where two neighbouring entries differ by more than 1. A nil slice keeps today's behaviour. A slice whose length differs from its lines is treated as nil (no error; the function returns no error today).
- `DiffLines` leaves both fields nil.
- Tests in test/summary_test.go: context stops at a gap before and after a block; nil slices give unchanged output; mismatched length behaves as nil.
- README: document both fields and the context rule in "Summarizing change blocks".
- Release is by the Release workflow, by Mike, after the land.
