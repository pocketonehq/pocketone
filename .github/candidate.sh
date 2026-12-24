#!/usr/bin/env bash
# Keeps the next PocketOne release ready, so that examples/pocketone/release.sh only has to publish it. The workflows run
# this; nobody needs to by hand. A candidate is a commit on main plus one that stamps the changelogs, on a branch
# candidate/<version>-<main's commit>:
#
#   prepare                     next-release.yml, on every push to main: pick the version, stamp, push the branch
#   stage VERSION BASE OUT      candidate.yml, on that branch, beside the release check: build every target, verify,
#                               upload to a draft release; what release.sh needs goes in the folder OUT
#   wait RUN                    next-release.yml: wait for a candidate's run, and fail if it failed
#   prune                       next-release.yml: delete drafts and branches of candidates that were replaced or failed
#   merge-back VERSION          after-release.yml, once a release's tag is pushed: its changelogs, into main
#
# How the binaries are tied to the tag: they are built from a clean checkout of the candidate's commit, Go records that
# commit in each one, stage checks it and that every zip and Linux package holds exactly those binaries, and release.sh
# tags that commit only if GitHub's SHA-256 of every file still matches.
set -euo pipefail
cd "$(dirname "$0")/.."
. .github/release-lib.sh

export GIT_AUTHOR_NAME="PocketOne HQ" GIT_AUTHOR_EMAIL=noreply@pocketone.dev
export GIT_COMMITTER_NAME=$GIT_AUTHOR_NAME GIT_COMMITTER_EMAIL=$GIT_AUTHOR_EMAIL
output() { echo "$1" | tee -a "${GITHUB_OUTPUT:-/dev/null}"; }

prepare() {
  local base version branch
  [ -z "$(git status --porcelain)" ] || die "the checkout has changes"
  base=$(git rev-parse HEAD)
  version=$(go run ./.github/extensions prepare-release | tail -1)
  if [ "$version" = none ]; then
    step "nothing is unreleased on ${base:0:9}: no candidate"
    output "version="
    return
  fi
  valid_version "$version"
  if [ -n "$(git status --porcelain)" ]; then
    .github/regenerate.sh
    git add -A
    # only the changelogs, the versions and what's generated from them: a candidate's code is main's
    if git diff --cached --name-only "$base" | grep -E '\.go$|(^|/)go\.(mod|sum)$|^\.github/'; then
      die "stamping $version changed code"
    fi
    git commit -q -m "$version" -m "Changelogs and versions stamped from $base by .github/candidate.sh."
  fi
  branch=candidate/$version-${base:0:9}
  git push -q --no-follow-tags --force origin "HEAD:refs/heads/$branch"
  step "$version from main at ${base:0:9}: $branch"
  output "version=$version"
  output "base=$base"
  output "sha=$(git rev-parse HEAD)"
  output "branch=$branch"
}

# Every binary goreleaser built carries the commit, with nothing uncommitted.
binaries_from() {
  local sha=$1 go=$2 path n=0
  while IFS= read -r path; do
    binary_from "$path" "$path" "$sha" "$go"
    n=$((n + 1))
  done < <(jq -r '.[] | select(.type == "Binary") | .path' .builds/artifacts.json)
  [ "$n" -gt 0 ] || die "no binaries in .builds"
  step "all $n binaries carry commit ${sha:0:9}, built with $go"
}

# Every zip and Linux package holds exactly the binary goreleaser built for that system and processor.
packages_hold_binaries() {
  local list=.builds/artifacts.json path target built packed n=0
  while IFS=$'\t' read -r path target; do
    built=$(jq -r --arg t "$target" '.[] | select(.type == "Binary" and "\(.goos)/\(.goarch)/\(.goarm)" == $t) | .path' "$list")
    [ -n "$built" ] && [ -f "$built" ] || die "no binary for $path ($target)"
    case "$path" in
    *.zip) packed=$(unzip -p "$path" "$(basename "$built")" | sum) ;;
    *.deb) packed=$(bsdtar -xOf "$path" 'data.tar*' | bsdtar -xOf - '*usr/bin/pocketone' | sum) ;;
    *.rpm | *.apk) packed=$(bsdtar -xOf "$path" '*usr/bin/pocketone' 2>/dev/null | sum) ;;
    *) die "don't know how to look inside $path" ;;
    esac
    [ "$packed" = "$(sum <"$built")" ] || die "$path doesn't hold the binary in $built"
    n=$((n + 1))
  done < <(jq -r '.[] | select(.type == "Archive" or .type == "Linux Package") | [.path, "\(.goos)/\(.goarch)/\(.goarm)"] | @tsv' "$list")
  [ "$n" -gt 0 ] || die "no packages in .builds"
  step "all $n zips and packages hold those binaries"
}

stage() {
  local version=$1 base=$2 out=$3 sha go tagged notes title tool id="" url="" i files=() flags=()
  valid_version "$version"
  for tool in gh goreleaser jq bsdtar unzip; do command -v "$tool" >/dev/null || die "$tool isn't installed"; done
  [ -z "$(git status --porcelain)" ] || die "the checkout has changes"
  sha=$(git rev-parse HEAD)
  go=$(go env GOVERSION)
  tagged=$(remote_tag "$version")
  [ -z "$tagged" ] || die "$version is already tagged"
  proxy_unaware "$version"
  mkdir -p "$out"
  notes=$out/notes.md
  examples/pocketone/release-notes.sh "$version" >"$notes"
  warn_highlights "$version" HEAD

  # goreleaser reads the version from a tag; this one exists only in this checkout.
  git tag -f -a "$version" -m "PocketOne $version" "$sha" >/dev/null
  step "goreleaser: build and package"
  goreleaser release --config examples/pocketone/.goreleaser.yaml --clean --timeout 40m --skip=publish --release-notes "$notes"
  bg binaries_from "$sha" "$go"
  bg packages_hold_binaries
  join || die "$version is not staged"

  step "uploading to a draft release"
  while read -r _ i; do files+=(".builds/$i"); done <.builds/checksums.txt
  title="PocketOne $version (candidate ${sha:0:9})"
  # a version with a prerelease part (v0.1.0-alpha.1) is a GitHub prerelease, so it's never "Latest"
  [[ "$version" != *-* ]] || flags=(--prerelease)
  timeout 900 gh release create "$version" -R "$repo" --draft --target "$sha" --title "$title" --notes-file "$notes" \
    ${flags[@]+"${flags[@]}"} "${files[@]}" .builds/checksums.txt >&2
  for i in 1 2 3 4 5; do
    read -r id url < <(candidate_drafts | awk -v sha="$sha" '$2 == sha { print $1, $4 }' | head -1) || true
    [ -z "$id" ] || break
    sleep 3
  done
  [ -n "$id" ] || die "can't find the draft release that was just made"
  uploads_match .builds/checksums.txt "$id"

  cp .builds/checksums.txt .builds/homebrew/Formula/pocketone.rb .builds/scoop/bucket/pocketone.json "$out/"
  jq -n --arg version "$version" --arg commit "$sha" --arg base "$base" --arg go "$go" --arg id "$id" --arg url "$url" \
    '{version: $version, commit: $commit, base: $base, go: $go, release: $id, url: $url}' >"$out/record.json"
  output "go=$go"
  step "$version is staged from ${sha:0:9}: $url"
}

# Keeps the two newest candidates that passed and have their draft (a release of the older one may be under way) and any that still runs, and
# deletes the draft and branch of every other one that ended. A version that is tagged but not published yet is being released: then nothing goes.
prune() {
  local runs keep drafts id sha version url branch tagged state
  runs=$(candidate_runs)
  drafts=$(candidate_drafts)
  keep=$(awk 'NR == FNR { draft[$2] = 1; next } $3 == "completed" && $4 == "success" && $2 in draft && n++ < 2 { print $2 }' \
    <(echo "${drafts:-none}") <(echo "$runs"))
  # a commit's runs: "keep" if it's one of those two, or a run of it isn't over, or it has none; else "delete"
  fate() {
    if grep -q "^$1\$" <<<"$keep"; then echo keep; return; fi
    awk -v sha="$1" '$2 == sha { n++; if ($3 != "completed") open = 1 } END { print (n && !open ? "delete" : "keep") }' <<<"$runs"
  }
  while read -r id sha version url; do
    [ -n "$id" ] || continue
    tagged=$(remote_tag "$version")
    if [ -n "$tagged" ] && ! timeout 20 gh api "repos/$repo/releases/tags/$version" --silent 2>/dev/null; then
      step "$version is being released; nothing is deleted"
      return
    fi
  done <<<"$drafts"
  while read -r id sha version url; do
    [ -n "$id" ] || continue
    state=$(fate "$sha")
    if [ "$state" = keep ]; then
      step "keeping $version from ${sha:0:9}: $url"
      continue
    fi
    timeout 20 gh api -X DELETE "repos/$repo/releases/$id" || die "can't delete draft $id"
    step "deleted the draft of $version from ${sha:0:9}"
  done <<<"$drafts"
  while read -r sha branch; do
    [ -n "$sha" ] || continue
    state=$(fate "$sha")
    [ "$state" = delete ] || continue
    timeout 30 git push -q --no-follow-tags origin ":$branch"
    step "deleted ${branch#refs/heads/}"
  done < <(timeout 20 git ls-remote origin 'refs/heads/candidate/*')
}

merge_back() {
  local version=$1 attempt
  valid_version "$version"
  for attempt in 1 2 3 4 5; do
    timeout 60 git fetch -q origin main
    git reset -q --hard origin/main # a fresh CI checkout (checked below), never someone's work
    if git merge-base --is-ancestor "$version^{commit}" HEAD; then
      step "main already has $version"
      return
    fi
    # A merge commit, so the tag is in main's history; the files are main's, with the release's changelogs in them.
    git merge -q -s ours --no-commit --no-ff "$version" >/dev/null
    go run ./.github/extensions merge-release "$version" || die "merge $version into main by hand"
    git add -A
    git commit -q -m "Merge $version" -m "Its changelogs and versions, by .github/candidate.sh. site.yml regenerates the site."
    if timeout 60 git push -q --no-follow-tags origin HEAD:main; then
      step "main has $version: $(git rev-parse --short HEAD)"
      return
    fi
    step "main moved; trying again ($attempt)"
  done
  die "main kept moving; run after-release.yml again"
}

wait_for() {
  local state status conclusion last="" deadline=$((SECONDS + 4800))
  while [ "$SECONDS" -lt "$deadline" ]; do
    state=$(timeout 30 gh api "repos/$repo/actions/runs/$1" --jq '"\(.status) \(.conclusion // "-")"') || state="unknown -"
    read -r status conclusion <<<"$state"
    [ "$state" = "$last" ] || step "run $1: $state"
    last=$state
    if [ "$status" = completed ]; then
      [ "$conclusion" = success ] || die "the candidate ended $conclusion: https://github.com/$repo/actions/runs/$1"
      return
    fi
    sleep 30
  done
  die "run $1 didn't finish in 80 minutes"
}

case "${1:-}" in
wait) [ $# = 2 ] || die "usage: $0 wait RUN"; wait_for "$2" ;;
prepare) prepare ;;
stage) [ $# = 4 ] || die "usage: $0 stage VERSION BASE OUT"; stage "$2" "$3" "$4" ;;
prune) prune ;;
merge-back)
  [ $# = 2 ] || die "usage: $0 merge-back VERSION"
  [ "${GITHUB_ACTIONS:-}" = true ] || die "merge-back resets its checkout, so it runs only in GitHub Actions"
  merge_back "$2"
  ;;
*) die "usage: $0 prepare | stage VERSION BASE OUT | wait RUN | prune | merge-back VERSION" ;;
esac
