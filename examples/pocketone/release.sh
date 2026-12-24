#!/usr/bin/env bash
# Releases PocketOne: publishes the newest candidate that passed. GitHub keeps one ready: every push to main is stamped,
# put through the whole release check, built for every target and uploaded to a draft release (.github/candidate.sh).
# So a release takes seconds, and it holds main as of that candidate; --status lists what it leaves out.
#
#   examples/pocketone/release.sh --status       # what is ready to release, what is on its way, what main has since
#   examples/pocketone/release.sh vX.Y.Z         # RELEASE: tag, publish, update Homebrew and Scoop
#
# Before anything public changes it checks that candidate again: its run passed, its commit is main plus stamped
# changelogs, GitHub's SHA-256 of every file is the one it was built with, and this machine's binary carries the commit.
# If a release stops part way, run the same command again: it does what is left.
#
# The version is the next number after the last release; for another one, put it in .github/next-version on main. Highlights, and the blog post when the release has one, go on main
# first (CHANGELOG.md). Afterwards after-release.yml brings the stamped changelogs back to main.
#
# Runs from any clone, on any branch. Needs gh (signed in), go, jq and unzip.
set -euo pipefail
cd "$(dirname "$0")/../.."
. .github/release-lib.sh

# The commits on main that a candidate built from $1 leaves out (not counting merges).
left_out() { git log --no-merges --format='%h %s' "$1..origin/main"; }

status() {
  local runs drafts ready="" id sha status conclusion version url draft base newer tag
  timeout 30 git fetch -q origin main '+refs/heads/candidate/*:refs/remotes/origin/candidate/*' || die "git fetch failed"
  runs=$(candidate_runs) || die "can't list the candidate runs"
  drafts=$(candidate_drafts) || die "can't list the drafts"
  while read -r id sha status conclusion version url; do
    [ -n "$id" ] || continue
    if [ "$status" != completed ]; then
      step "on its way: $version from ${sha:0:9}: $url"
    elif [ "$conclusion" != success ]; then
      step "failed: $version from ${sha:0:9} ended $conclusion: $url"
    else
      draft=$(awk -v sha="$sha" '$2 == sha { print $4 }' <<<"$drafts")
      [ -n "$draft" ] || continue # released, or replaced
      tag=$(remote_tag "$version")
      if [ -n "$tag" ]; then
        step "$version is released; the next candidate comes once after-release.yml has merged it into main"
        break
      fi
      ready=$version
      step "READY: $version from ${sha:0:9}: $draft"
      step "  release it: examples/pocketone/release.sh $version"
      warn_highlights "$version" "$sha"
      base=$(git log -1 --format=%B "$sha" | sed -n 's/^Changelogs and versions stamped from \([0-9a-f]*\) .*/\1/p')
      newer=$(left_out "${base:-$sha}")
      [ -z "$newer" ] || {
        step "  main has $(wc -l <<<"$newer" | tr -d ' ') newer commits it leaves out:"
        head -20 <<<"$newer" | sed 's/^/             /' >&2
      }
      break
    fi
  done <<<"$runs"
  [ -n "$ready" ] || { step "nothing is ready to release"; return 1; }
}

case "${1:-}" in
--status) status; exit ;;
v*) ;;
*) die "usage: $0 --status | vX.Y.Z" ;;
esac

version=$1
valid_version "$version"
SECONDS=0
work=$(mktemp -d)
trap 'rm -rf "${work:?}"' EXIT

# Once the tag is on GitHub the release has started, and it's finished with the commit that was tagged.
step "looking for the newest $version that passed"
sha=$(remote_tag "$version")
tagged=$sha
runs=$(candidate_runs) || die "can't list the candidate runs"
# Not released yet: the newest one that still has its draft (one that was replaced has none, even if it passes later).
drafts=$(candidate_drafts) || die "can't list the drafts"
run=$(awk -v v="$version" -v sha="$sha" 'NR == FNR { draft[$2] = 1; next }
  $5 == v && $3 == "completed" && $4 == "success" && (sha == "" ? $2 in draft : $2 == sha) { print; exit }' \
  <(echo "${drafts:-none}") <(echo "$runs"))
[ -n "$run" ] || die "no $version candidate has passed${sha:+ for its tag, ${sha:0:9}}; see examples/pocketone/release.sh --status"
read -r run_id sha _ _ _ run_url <<<"$run"
[ -z "$tagged" ] || step "tag $version is already on GitHub; finishing its release"
step "$version from ${sha:0:9}, passed: $run_url"

fetch_commit() { timeout 30 git fetch -q origin main "$sha" || die "can't fetch ${sha:0:9}"; }
fetch_record() { timeout 60 gh run download "$run_id" -R "$repo" -n staged -D "$work/staged" || die "can't download what the candidate's run recorded"; }
bg fetch_commit
bg fetch_record
join || die "$version is not released"
IFS=$'\t' read -r r_version r_commit base go id < <(jq -r '[.version, .commit, .base, .go, .release] | @tsv' "$work/staged/record.json")
[ "$r_version $r_commit" = "$version $sha" ] || die "the run recorded $r_version from $r_commit, not $version from $sha"

# Everything is checked before anything public changes.
is_main_stamped() {
  git merge-base --is-ancestor "$base" origin/main || die "the candidate was made from ${base:0:9}, which isn't on main"
  [ "$sha" = "$base" ] || [ "$(git rev-parse "$sha^")" = "$base" ] || die "${sha:0:9} isn't one commit on top of main"
  if git diff --name-only "$base" "$sha" | grep -E '\.go$|(^|/)go\.(mod|sum)$|^\.github/' >&2; then
    die "the candidate changes code main doesn't have"
  fi
  step "${sha:0:9} is main at ${base:0:9} with its changelogs stamped"
}
# A binary from the draft, looked into here: it carries the commit, whatever the run said.
own_binary() {
  local name asset
  name=pocketone_${version#v}_$(go env GOOS)_$(go env GOARCH).zip
  asset=$(timeout 30 gh api "repos/$repo/releases/$id" --jq ".assets[] | select(.name == \"$name\") | .id") || die "can't read release $id"
  timeout 60 gh api -H 'Accept: application/octet-stream' "repos/$repo/releases/assets/$asset" >"$work/own.zip" || die "can't download $name"
  grep -q "^$(sum <"$work/own.zip")  $name\$" "$work/staged/checksums.txt" || die "$name isn't the file that was built"
  unzip -q -o "$work/own.zip" 'pocketone*' -d "$work/own"
  binary_from "$work/own/pocketone$(go env GOEXE)" "$name" "$sha" "$go"
  step "$name carries commit ${sha:0:9}, built with $go"
}
tap_files() {
  local f
  for f in pocketone.rb pocketone.json; do
    grep -q "${version#v}" "$work/staged/$f" || die "$f isn't for $version"
  done
}
bg is_main_stamped
bg own_binary
bg tap_files
bg uploads_match "$work/staged/checksums.txt" "$id"
[ -n "$tagged" ] || bg proxy_unaware "$version"
join || die "$version is not released$([ -n "$tagged" ] && echo " completely" || echo "; nothing was changed")"
step "checked in ${SECONDS}s"

if [ -z "$tagged" ]; then
  # -f: a leftover local tag of this name was never pushed
  git -c tag.gpgSign=false tag -f -a "$version" -m "PocketOne $version" "$sha" >/dev/null
  step "pushing tag $version"
  timeout 60 git push -q --no-follow-tags origin "refs/tags/$version"
fi
[ "$(timeout 20 gh api "repos/$repo/commits/$version" --jq .sha)" = "$sha" ] || die "tag $version on GitHub isn't ${sha:0:9}; not publishing"

if [ "$(timeout 20 gh api "repos/$repo/releases/$id" --jq .draft)" = true ]; then
  step "publishing"
  # the discussion category starts its announcement in Discussions, with the release notes
  timeout 30 gh api -X PATCH "repos/$repo/releases/$id" -f "tag_name=$version" -f "name=PocketOne $version" -F draft=false \
    -f discussion_category_name=Announcements --jq .html_url >/dev/null || die "publishing failed; run this again"
fi
[ "$(timeout 20 gh api "repos/$repo/releases/tags/$version" --jq '"\(.id) \(.draft)"')" = "$id false" ] ||
  die "$version isn't the published release $id; look at https://github.com/$repo/releases"
[ -n "$(timeout 20 gh api "repos/$repo/releases/$id" --jq '.discussion_url // ""')" ] ||
  step "WARNING: GitHub shows no Discussions announcement for $version yet; check it"
step "published after ${SECONDS}s: https://github.com/$repo/releases/tag/$version"

# put_file REPO PATH FILE MESSAGE: commits one file to a repo's default branch, unless it's already the same.
put_file() {
  local current content
  [ -s "$3" ] || die "$3 is missing or empty"
  content=$(base64 <"$3" | tr -d '\n') || die "can't read $3"
  current=$(timeout 20 gh api "repos/$1/contents/$2" --jq .sha) || die "can't read $2 in $1"
  if [ "$current" = "$(git hash-object --no-filters "$3")" ]; then
    step "$1: $2 is already up to date"
    return
  fi
  jq -n --arg m "$4" --arg s "$current" --arg c "$content" \
    '{message: $m, content: $c, sha: $s, committer: {name: "PocketOne HQ", email: "noreply@pocketone.dev"}}' |
    timeout 20 gh api -X PUT "repos/$1/contents/$2" --input - --jq .commit.sha >/dev/null || die "can't update $2 in $1"
  step "$1: $2 updated"
}
# Anyone can download it: no sign-in here.
downloadable() {
  local i
  for i in 1 2 3 4 5; do
    if curl -fsSL -m 15 "https://github.com/$repo/releases/download/$version/checksums.txt" | cmp -s - "$work/staged/checksums.txt"; then
      step "the public download works"
      return
    fi
    step "the public download isn't there yet (attempt $i)"
    sleep 2
  done
  die "the public download of $version doesn't work"
}
# Pushing the tag made build-image.yml give the candidate's image its version tag.
image_tagged() {
  local run status="" conclusion url deadline=$((SECONDS + 180))
  while [ "$SECONDS" -lt "$deadline" ]; do
    run=$(timeout 30 gh run list -R "$repo" --workflow build-image.yml --commit "$sha" --event push --limit 5 \
      --json status,conclusion,url,displayTitle \
      --jq "[.[] | select(.displayTitle == \"build image $version\")][0] | select(.) | \"\(.status) \(if (.conclusion // \"\") == \"\" then \"-\" else .conclusion end) \(.url)\"") || run=""
    if [ -n "$run" ]; then
      read -r status conclusion url <<<"$run"
      if [ "$status" = completed ]; then
        [ "$conclusion" = success ] || die "tagging the desktop build image ended $conclusion: $url (re-run it there)"
        step "desktop build image tagged $version"
        return
      fi
    fi
    step "desktop build image: ${status:-waiting for the run}"
    sleep 3
  done
  die "the desktop build image wasn't tagged in 180 s: https://github.com/$repo/actions/workflows/build-image.yml"
}
# Finishing an old release again never takes Homebrew and Scoop back to it.
newest=$(timeout 30 gh api "repos/$repo/releases?per_page=30" --jq '[.[] | select(.draft | not)] | max_by(.published_at) | .tag_name') ||
  die "can't list the releases; run this again"
if [ "$newest" = "$version" ]; then
  bg put_file pocketonehq/homebrew-tap Formula/pocketone.rb "$work/staged/pocketone.rb" "Brew formula update for pocketone version $version"
  bg put_file pocketonehq/scoop-bucket bucket/pocketone.json "$work/staged/pocketone.json" "Scoop update for pocketone version $version"
else
  step "$newest is newer: Homebrew and Scoop stay with it"
fi
bg downloadable
bg image_tagged
join || die "$version is published, but a step above failed: fix it and run this again"

step "$version is out, ${SECONDS}s after the start: https://github.com/$repo/releases/tag/$version"
newer=$(left_out "$base")
[ -z "$newer" ] || step "main has $(wc -l <<<"$newer" | tr -d ' ') newer commits that wait for the next one"
step "its changelogs come back to main by https://github.com/$repo/actions/workflows/after-release.yml"
