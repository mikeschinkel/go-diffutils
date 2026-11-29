#!/usr/bin/env bash
# Release script for E-2704's post-land item: tags go-diffutils' sgdiff
# module sgdiff/v0.2.0 by dispatching the repo's Release workflow
# (release.yml) with module=sgdiff on main.
#
# E-2704 changes what ParseUnifiedDiff's change ranges mean: they now index
# the rebuilt OldLines and NewLines, not file lines, so a caller that read
# them as file line numbers breaks. The release therefore bumps the minor
# version over sgdiff/v0.1.0. The script refuses to run unless:
#
#   - sgdiff/v0.1.0 is still sgdiff's latest remote tag, so it cannot tag
#     v0.2.0 over a release made since;
#   - origin's main contains E-2704's landed commit, since the workflow tags
#     origin's main and main is pushed separately;
#   - origin's sgdiff/go.mod requires a tagged root release (vX.Y.Z) that
#     exists on origin, since sgdiff needs E-2705's OldLineNumbers and
#     NewLineNumbers and a consumer cannot build it against an unpublished
#     pseudo-version.
#
# It runs gh with an emptied environment (only HOME, PATH, USER and TERM), so
# no GH_TOKEN or GITHUB_TOKEN overrides the credentials gh keeps in the macOS
# keychain.
set -euo pipefail

REPO="mikeschinkel/go-diffutils"
REPO_URL="https://github.com/${REPO}.git"
ROOT_MODULE="github.com/mikeschinkel/go-diffutils"
REF="main"
WORKFLOW="release.yml"
MODULE="sgdiff"
EXPECT_LATEST="v0.1.0"
VERSION="v0.2.0"
# The land rebases E-2704's commit onto main, so find it by its subject
LANDED_SUBJECT="E-2704: Index sgdiff change ranges into its rebuilt lines"

# shellcheck disable=SC2016 # the backticks are Markdown, not shell
DESCRIPTION='`ParseUnifiedDiff` now numbers each change'"'"'s `OldRange` and `NewRange` as 1-based indexes into the `OldLines` and `NewLines` it rebuilds from the hunks, a breaking change for callers that read them as file line numbers. Before, any hunk past line 1, or a second hunk, gave ranges past the rebuilt lines, so `SummarizeChangeBlocks` returned empty lines with no error. It also sets `OldLineNumbers` and `NewLineNumbers` to each rebuilt line'"'"'s file line number, so summary context stops at the gap between hunks. `ParseUnifiedDiffWithContent` is unchanged: its ranges are file line numbers and its line-number fields stay nil. Requires go-diffutils ROOT_VERSION.'

# clean_gh runs gh without the caller's environment.
clean_gh() {
	env -i HOME="$HOME" PATH="$PATH" USER="${USER:-}" TERM="${TERM:-dumb}" gh "$@"
}

# release.yml pastes the description into `echo "..."` in a run step, so the
# shell would treat a backtick as command substitution and drop the code
# spans. Escaping \ " ` and $ makes the shell print them literally.
shell_escape() {
	printf '%s' "$1" | sed 's/[\\"`$]/\\&/g'
}

latest=$(git ls-remote --tags --refs "$REPO_URL" "${MODULE}/v*" |
	sed "s|.*refs/tags/${MODULE}/||" |
	grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' |
	sort -V | tail -n 1)
if [[ "$latest" != "$EXPECT_LATEST" ]]; then
	echo "Latest ${MODULE} tag on ${REPO} is ${latest:-none}, not ${EXPECT_LATEST}; not releasing ${MODULE}/${VERSION}." >&2
	exit 1
fi

git fetch -q "$REPO_URL" "refs/heads/${REF}"
remote_main=$(git rev-parse FETCH_HEAD)
if [[ -z "$(git log --format=%H --fixed-strings --grep="$LANDED_SUBJECT" "$remote_main" -- "$MODULE")" ]]; then
	echo "origin's ${REF} (${remote_main:0:7}) has no commit \"${LANDED_SUBJECT}\"; land E-2704 and push ${REF} first." >&2
	exit 1
fi

gomod=$(mktemp)
trap 'rm -f "$gomod"' EXIT
git show "${remote_main}:${MODULE}/go.mod" >"$gomod"
root_version=$(go mod edit -json "$gomod" |
	jq -r --arg m "$ROOT_MODULE" '.Require // [] | .[] | select(.Path == $m) | .Version')
if [[ ! "$root_version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
	echo "origin's ${MODULE}/go.mod requires ${ROOT_MODULE} ${root_version:-(nothing)}, not a tagged release; pin it to E-2705's release first." >&2
	exit 1
fi
if ! git ls-remote --exit-code --tags "$REPO_URL" "refs/tags/${root_version}" >/dev/null; then
	echo "origin's ${MODULE}/go.mod requires ${ROOT_MODULE} ${root_version}, but ${REPO} has no tag ${root_version}." >&2
	exit 1
fi
DESCRIPTION=${DESCRIPTION/ROOT_VERSION/$root_version}

echo "Latest tag: ${MODULE}/${latest}"
echo "New tag:    ${MODULE}/${VERSION}"
echo "Requires:   ${ROOT_MODULE} ${root_version}"
echo "Ref:        ${REF} @ ${remote_main:0:7}"
echo
read -r -p "Dispatch ${WORKFLOW} for ${MODULE}/${VERSION}? [y/N] " answer
if [[ "$answer" != [yY] ]]; then
	echo "Not dispatched."
	exit 0
fi

clean_gh workflow run "$WORKFLOW" \
	--repo "$REPO" \
	--ref "$REF" \
	-f module="$MODULE" \
	-f version="$VERSION" \
	-f description="$(shell_escape "$DESCRIPTION")"

# gh workflow run does not print the run it started, so wait for it to appear.
sleep 5
run_id=$(clean_gh run list --repo "$REPO" --workflow "$WORKFLOW" \
	--event workflow_dispatch --limit 1 --json databaseId --jq '.[0].databaseId')
clean_gh run watch "$run_id" --repo "$REPO" --exit-status

git ls-remote --tags "$REPO_URL" "${MODULE}/${VERSION}"
