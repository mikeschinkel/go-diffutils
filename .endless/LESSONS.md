# Lessons Learned

A capture log of corrections, newest last. Entries are appended by
`endless lesson write`, which commits this file on the main checkout as it
writes — so recording a lesson never waits on a task landing, and never
dirties a worktree.

## Format

```
### [YYYY-MM-DD] One-line summary
<the lesson — what went wrong, why, and the rule that replaces it>
- **Project**: <project>
```

---

## Entries

### [2026-10-27] Release/CI workflow improvements for go-pkgs repos belong to the gomion project
Context: after E-2449 (publish go-diffutils) I filed E-2458 'Keep the root release marked latest after nested releases' against go-diffutils, covering go-diffutils and go-dt, and recommended folding the GitHub Actions warning fixes into it. Mike: 'Isn't that more of a Gomion project task? ... Again, wrong project, no?' Reason: the change is to the release workflow model shared across go-pkgs repos, which gomion owns (gomion already has E-2454 'Bring go-pkgs Release workflows to go-dt's model'); filing it in the repo where it was noticed scatters it. Applies to this kind of cross-repo release/CI workflow work; before filing, check whether gomion already has a task it fits.
- **Project**: go-diffutils

### [2026-10-27] Mike wants CI warnings and notices eliminated, not dismissed as informational
Context: reviewing GitHub Actions annotations on go-diffutils' first Test and Release runs (Node 20 deprecation warnings, setup-go cache warnings for a missing root go.sum, ubuntu-latest moving to Ubuntu 26 notices). I called the Ubuntu notice 'informational' and offered 'accept it' as an option. Mike: 'I am a STRONG believer in making the effort to eliminate warnings and notices whenever possible because then when I see a warning or notice I pay attention rather than assuming it is nothing to worry about. So just ignoring them as just informational is not a preferred option.' Reason: a clean output keeps every new warning meaningful. When presenting options for a warning or notice, lead with how to make it go away; offer leaving it only when nothing can remove it, and say so.
- **Project**: go-diffutils

### [2026-11-15] Weigh package coupling before sharing a type across packages
While planning E-2630 (teadiff adopting go-diffutils' ChangeBlockSummary in place of its own CondensedBlock), I proposed a teadiff builder taking *diffutils.DiffContent and a go-diffutils release dependency. Mike pushed back: a package having its own data and Args types, with apps copying their data over, is not a problem, and he senses that over the past few days we implemented more coupling than we should have while trying to minimize duplication. Mike framed this as a sense, about this recent run of extraction work (go-diffutils, teadiff, gomion); I have not been told it is a general rule. How to apply: when a plan moves a type into a shared package or makes one package take another's type in its API, put the coupling cost (version lockstep, release ordering, breaking changes) beside the duplication saved, and offer the package-owns-its-types option.
- **Project**: go-diffutils

### [2026-11-15] A go-dt dependency is a benefit in Mike's Go modules
While planning E-2630, I listed 'a dt.Filepath would make go-diffutils require go-dt' as a reason DiffContent has no Path. Mike corrected this: for all of his Go modules, depending on go-dt is a positive, because it means everyone uses the same data types (dt.Filepath and the rest) without import-cycle concerns. How to apply: in Mike's modules, do not count a go-dt requirement as a cost; when a field holds a path, filename, directory, URL, version or similar, prefer the go-dt type.
- **Project**: go-diffutils

### [2026-11-29] Hand-edit generated workflows when the generator can't run
E-2701 (go-diffutils example modules): the plan said regenerate the CI workflows with 'gomion repo setup' and never hand-edit them, but gomion would not build in this environment. I stopped and asked; Mike said to hand-edit them and called those plan items too pedantic. Why: a plan's 'use the generator, do not hand-edit' items are a means, not the goal. When the generator is unavailable, a hand edit that matches what it would produce gets the work done, so don't block on it.
- **Project**: go-diffutils

### [2026-11-29] Don't add exclusions that rule out the task's obvious follow-through
On go-diffutils E-2705 (add line-number fields to DiffContent, which sgdiff needs as a published release), a planning session added exclusion P8 'Does not tag or release any module'. Mike later asked for a release script in the same task and had to withdraw P8, calling it 'overly pedantic' — he had overlooked it at approval. Reason: an exclusion that forbids the natural next step of the task (here, releasing the module the change exists to publish) adds no protection and costs a reconcile question. Exclusions should guard against real scope creep, not restate the obvious or fence off the work's own completion.
- **Project**: go-diffutils
