#!/usr/bin/env bash
# Release script for E-2705's post-land item: tags go-diffutils' root module
# v0.2.0 by dispatching the repo's Release workflow (release.yml) on main,
# with module=root.
#
# E-2705 adds OldLineNumbers and NewLineNumbers to DiffContent. That is new
# API, and it breaks any unkeyed DiffContent literal, so the release bumps the
# minor version over v0.1.0. sgdiff (E-2704) requires this release before it
# can use the fields.
#
# The script refuses to run unless v0.1.0 is still the root module's latest
# remote tag, so it cannot tag v0.2.0 over a release made since, and unless
# origin's main contains E-2705's landed commit, since the workflow tags
# origin's main and main is pushed separately.
#
# release.yml passes the description to its run step through an environment
# variable, not by pasting it into the script, so backticks and $ reach the
# release notes as written and need no escaping.
#
# It runs gh with an emptied environment (only HOME, PATH, USER and TERM), so
# no GH_TOKEN or GITHUB_TOKEN overrides the credentials gh keeps in the macOS
# keychain.
set -euo pipefail

REPO="mikeschinkel/go-diffutils"
REF="main"
WORKFLOW="release.yml"
MODULE="root"
EXPECT_LATEST="v0.1.0"
VERSION="v0.2.0"
LANDED_COMMIT="1eb43705d"

# shellcheck disable=SC2016 # the backticks are Markdown, not shell
DESCRIPTION='Adds `OldLineNumbers` and `NewLineNumbers` to `DiffContent`, giving each `OldLines` and `NewLines` entry'"'"'s line number in its file, so a `DiffContent` built from only part of a file, such as a unified diff'"'"'s hunks, keeps file line numbers. A nil slice means entry i is file line i+1, which is what `DiffLines` produces. `OldRange` and `NewRange` always index `OldLines` and `NewLines`, never file lines. When the line numbers for the lines a block reads are set, `SummarizeChangeBlocks` stops `ContextBefore` and `ContextAfter` where neighbouring line numbers differ by more than 1, so context never runs across the gap between two hunks; with nil numbers, or a slice whose length differs from its lines, it returns what it did before. Adding the fields breaks any unkeyed `DiffContent` literal.'

# clean_gh runs gh without the caller's environment.
clean_gh() {
	env -i HOME="$HOME" PATH="$PATH" USER="${USER:-}" TERM="${TERM:-dumb}" gh "$@"
}

# The root module's tags are plain vX.Y.Z; nested modules' carry a dir/ prefix
# and are excluded by the pattern.
latest=$(git ls-remote --tags --refs "https://github.com/${REPO}.git" 'v*' |
	sed 's|.*refs/tags/||' |
	grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' |
	sort -V | tail -n 1)
if [[ "$latest" != "$EXPECT_LATEST" ]]; then
	echo "Latest root tag on ${REPO} is ${latest:-none}, not ${EXPECT_LATEST}; not releasing ${VERSION}." >&2
	exit 1
fi

remote_main=$(git ls-remote "https://github.com/${REPO}.git" "refs/heads/${REF}" | cut -f1)
if ! git cat-file -e "${remote_main}^{commit}" 2>/dev/null ||
	! git merge-base --is-ancestor "$LANDED_COMMIT" "$remote_main"; then
	echo "origin's ${REF} (${remote_main:0:7}) does not contain E-2705's ${LANDED_COMMIT}; push ${REF} first." >&2
	exit 1
fi

echo "Module:     ${MODULE}"
echo "Latest tag: ${latest}"
echo "New tag:    ${VERSION}"
echo "Ref:        ${REF} @ ${remote_main:0:7}"
echo
read -r -p "Dispatch ${WORKFLOW} for ${MODULE} ${VERSION}? [y/N] " answer
if [[ "$answer" != [yY] ]]; then
	echo "Not dispatched."
	exit 0
fi

clean_gh workflow run "$WORKFLOW" \
	--repo "$REPO" \
	--ref "$REF" \
	-f module="$MODULE" \
	-f version="$VERSION" \
	-f description="$DESCRIPTION"

# gh workflow run does not print the run it started, so wait for it to appear.
sleep 5
run_id=$(clean_gh run list --repo "$REPO" --workflow "$WORKFLOW" \
	--event workflow_dispatch --limit 1 --json databaseId --jq '.[0].databaseId')
clean_gh run watch "$run_id" --repo "$REPO" --exit-status

git ls-remote --tags "https://github.com/${REPO}.git" "$VERSION"
