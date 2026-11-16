# Proposed release

Run the **Release** workflow on go-diffutils' main once the first Test run on the landed main passes:

- module: `root`
- version: `v0.2.0`
- description:

> Adds ChangeBlockSummary and SummarizeChangeBlocks: a shortened view of each change block in a DiffContent (its type, line count, a few lines of context on each side, and its changed lines, cut short when the block is long). ChangeBlockSummaryArgs sets the limits, each an *int where nil takes the default (2, 2, 5, 3) and 0 means 0. Raises the minimum Go version to 1.27. The API is provisional and may change in minor releases.

dmp and sgdiff changed only in tests, READMEs and their go directive (now go 1.27.0), so they need no release for this task.
