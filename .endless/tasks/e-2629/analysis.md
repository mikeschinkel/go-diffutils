# Decided with Mike (2026-11-16, in go-gitutil E-2624's session)
- Q1, limits: callers can set them through ChangeBlockSummaryArgs. Mike's refinement: pointer ints, so a field can be set alone and 0 means 0. Applied to all four counts, not only the before and after context.
- Q2, out-of-range ranges: stop at the last line with no error, as gomtui's BuildCondensedDiff does. A malformed DiffContent yields a short summary rather than forcing every caller to handle an error.
- Unknown change types: keep them (option B). The result lines up one-to-one with Changes, which a general-purpose caller can rely on. ChangeType defines only LinesAdded and LinesDeleted (a replacement is a deleted block plus an added block), so this covers invalid values and any type added later.
- E-2470 is superseded by this task, which does its workflow regeneration under the baseline rule.
- sgdiff and dmp get READMEs, and the root README explains why the adapters exist. Origin: a go-tealeaves session on 2026-03-05 designed go-diffutils as canonical types plus adapters for outside diff libraries, so a viewer could take diffs from any source, not only git.

# Decided without asking
- Type is a ChangeType, not a string; teadiff calls String() where it needs text.
- Truncation is the Truncated() method, not a stored flag, so a hand-built value can't contradict itself.
- No start-line field; nothing uses one today.
- Existing tests move to test/ modules under ED-1650. Each uses only exported names, so a move changes the package and adds an import. Cost: dmp's and sgdiff's next release notes list a test-only commit.
- The proposed version is root v0.2.0: a new feature in v0.x.
