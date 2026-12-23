#!/usr/bin/env bash
# Releases PocketOne in two steps: --stage does everything slow before the release is decided (the release check, the
# builds, the uploads, the desktop build image), and the release itself only publishes what was staged. It releases
# only a commit that passed the release check (.github/workflows/release-check.yml: every module, PocketBase's suite on
# our core, ext/jsvm on 32-bit ARM, every release target). Run from a clean checkout of main, in sync with origin:
#
#   go run ./.github/extensions release vX.Y.Z      # stamp the changelogs; write Highlights, and the blog post
#                                                    # (site/pb_pages/(main)/blog/pocketone-vX-Y-Z.md) when the
#                                                    # release has a user-facing feature; land them
#   examples/pocketone/release.sh --stage vX.Y.Z     # start the release check and the desktop build image on GitHub,
#                                                    # build here, upload to a draft release (only people with write
#                                                    # access to the repo see it; no tag is pushed)
#   examples/pocketone/release.sh --status           # how the check, the image and the staged release are doing
#   examples/pocketone/release.sh vX.Y.Z             # RELEASE: tag, publish the draft, update Homebrew and Scoop
#
# A commit pushed to main after --stage makes the staged release stale: stage again. `--check` starts only the release
# check. If a release stops part way, run the same command again: it does what is left.
#
# How the binaries are tied to the tag: they are built in a clone of the commit, Go records the commit in each one,
# --stage checks that and that every zip and Linux package holds exactly those binaries, and the release goes ahead only
# if GitHub's SHA-256 of every file in the draft matches the local build.
#
# Needs gh (signed in), goreleaser, jq and bsdtar. Staged builds are in ~/.cache/pocketone-release (P1_RELEASE_DIR).
set -euo pipefail

repo=pocketonehq/pocketone
config=examples/pocketone/.goreleaser.yaml
stages=${P1_RELEASE_DIR:-$HOME/.cache/pocketone-release}
cd "$(dirname "$0")/../.."

step() { echo "$(date +%T) $*" >&2; }
die() { echo "release: $*" >&2; exit 1; }
# macOS has no timeout unless coreutils is installed; then the limits are skipped.
command -v timeout >/dev/null || timeout() { shift; "$@"; }

# bg runs a command in the background; join waits for all of them and fails if any did.
pids=()
bg() { "$@" & pids+=($!); }
join() {
  local p failed=0
  for p in "${pids[@]}"; do wait "$p" || failed=1; done
  pids=()
  return $failed
}

# The commit to release: HEAD, which must be origin/main with nothing uncommitted.
in_sync() {
  [ "$(git symbolic-ref --short -q HEAD || true)" = main ] || die "not on main"
  [ -z "$(git status --porcelain)" ] || die "the working tree has changes; commit them first"
  step "fetching origin"
  timeout 30 git fetch -q origin main || die "git fetch origin main failed"
  [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || die "HEAD is not origin/main; push or pull first"
  git rev-parse HEAD
}

valid_version() {
  [[ "$1" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$ ]] || die "not a version: $1"
}

# The newest run of a workflow on a commit, "<id> <status> <conclusion> <url>", or nothing. $3 is a jq filter on the run.
latest_run() {
  timeout 30 gh run list -R "$repo" --workflow "$1" --commit "$2" --limit 20 \
    --json databaseId,status,conclusion,url,displayTitle,event \
    --jq "[.[] | select(${3:-true})][0] | select(.) | \"\(.databaseId) \(.status) \(if (.conclusion // \"\") == \"\" then \"-\" else .conclusion end) \(.url)\""
}
check_run() { latest_run release-check.yml "$1"; }
# build-image.yml names its runs "build image vX.Y.Z (staged)" and "build image vX.Y.Z"
staged_image_run() { latest_run build-image.yml "$1" ".displayTitle == \"build image $2 (staged)\""; }
tag_image_run() { latest_run build-image.yml "$1" ".event == \"push\" and .displayTitle == \"build image $2\""; }

# start NAME RUN COMMAND...: runs the command unless RUN (from latest_run) is under way or passed.
start() {
  local name=$1 run=$2 status conclusion url
  shift 2
  if [ -n "$run" ]; then
    read -r _ status conclusion url <<<"$run"
    if [ "$status" != completed ] || [ "$conclusion" = success ]; then
      step "$name: already there ($status $conclusion): $url"
      return
    fi
  fi
  step "$name: starting"
  timeout 30 "$@" >&2
}
start_check() {
  local run
  run=$(check_run "$1") || die "gh run list failed"
  start "release check on ${1:0:9}" "$run" gh workflow run release-check.yml -R "$repo" --ref main
}
start_image() {
  local run
  run=$(staged_image_run "$1" "$2") || die "gh run list failed"
  start "desktop build image for $2" "$run" \
    gh workflow run build-image.yml -R "$repo" --ref main -f "tag=$2" -F staged=true
}

# passed NAME RUN: the run is there, finished and green.
passed() {
  local status conclusion url
  [ -n "$2" ] || die "no $1; start it with: examples/pocketone/release.sh --stage vX.Y.Z"
  read -r _ status conclusion url <<<"$2"
  [ "$status" = completed ] || die "the $1 is still $status: $url"
  [ "$conclusion" = success ] || die "the $1 ended $conclusion: $url"
  step "$1 passed: $url"
}

# The Go version a release check used, from the names of its target jobs ("builds linux/amd64 (go1.27.5)"); nothing
# while those jobs haven't been made yet.
check_go() {
  timeout 30 gh api --paginate "repos/$repo/actions/runs/$1/jobs?per_page=100" \
    --jq '.jobs[].name | capture("^builds .*\\((?<go>go[0-9][^)]*)\\)$") | .go' | sort -u
}

# A tag the Go proxy has seen can never point at another commit, so a version it knows is burned.
version_unused() {
  local version=$1 sha=$2 tagged code
  tagged=$(git rev-parse -q --verify "refs/tags/$version^{commit}" || true)
  [ -z "$tagged" ] || [ "$tagged" = "$sha" ] || die "tag $version already exists on another commit"
  code=$(curl -s -m 10 -o /dev/null -w '%{http_code}' "https://proxy.golang.org/pocketone.dev/@v/$version.info" || true)
  [ "$code" != 200 ] || [ "$tagged" = "$sha" ] || die "the Go proxy already knows $version; pick the next version"
  step "version $version is unused"
}

# artifacts DIST TYPE: the paths of a staged build's files of one type, from goreleaser's own list.
artifacts() { jq -r --arg t "$2" '.[] | select(.type == $t) | .path' "$1/artifacts.json"; }

# Every binary goreleaser built carries the commit, with nothing uncommitted, and was built with Go version $3.
binaries_from() {
  local clone=$1 sha=$2 go=$3 path info n=0
  while IFS= read -r path; do
    info=$(go version -m "$clone/$path") || die "no build information in $path"
    grep -q "vcs.revision=$sha\$" <<<"$info" || die "$path was not built from $sha"
    grep -q 'vcs.modified=false$' <<<"$info" || die "$path was built with uncommitted changes"
    [[ "$(head -1 <<<"$info")" == *": $go" ]] || die "$path was not built with $go"
    n=$((n + 1))
  done < <(artifacts "$clone/.builds" Binary)
  [ "$n" -gt 0 ] || die "no binaries in $clone/.builds"
  step "all $n binaries carry commit ${sha:0:9}, built with $go"
}

sum() { shasum -a 256 | cut -d' ' -f1; }

# Every zip and Linux package holds exactly the binary goreleaser built for that system and processor.
packages_hold_binaries() {
  local clone=$1 list=$1/.builds/artifacts.json path target built packed n=0
  while IFS=$'\t' read -r path target; do
    built=$(jq -r --arg t "$target" '.[] | select(.type == "Binary" and "\(.goos)/\(.goarch)/\(.goarm)" == $t) | .path' "$list")
    [ -n "$built" ] && [ -f "$clone/$built" ] || die "no binary for $path ($target)"
    case "$path" in
    *.zip) packed=$(unzip -p "$clone/$path" "$(basename "$built")" | sum) ;;
    *.deb) packed=$(bsdtar -xOf "$clone/$path" 'data.tar*' | bsdtar -xOf - '*usr/bin/pocketone' | sum) ;;
    *.rpm | *.apk) packed=$(bsdtar -xOf "$clone/$path" '*usr/bin/pocketone' | sum) ;;
    *) die "don't know how to look inside $path" ;;
    esac
    [ "$packed" = "$(sum <"$clone/$built")" ] || die "$path doesn't hold the binary in $built"
    n=$((n + 1))
  done < <(jq -r '.[] | select(.type == "Archive" or .type == "Linux Package") | [.path, "\(.goos)/\(.goarch)/\(.goarm)"] | @tsv' "$list")
  [ "$n" -gt 0 ] || die "no packages in $clone/.builds"
  step "all $n zips and packages hold those binaries"
}

# The local files still match checksums.txt.
files_unchanged() {
  (cd "$1/.builds" && shasum -a 256 -c checksums.txt >/dev/null) || die "the files in $1/.builds changed since they were built"
  step "the staged files are unchanged"
}

# The release on GitHub holds exactly the files built here, by GitHub's own SHA-256 of each.
uploads_match() {
  local dist=$1/.builds id=$2 want got
  want=$( (cat "$dist/checksums.txt"; cd "$dist"; shasum -a 256 checksums.txt) | awk '{print $1, $2}' | sort)
  got=$(timeout 30 gh api "repos/$repo/releases/$id" --jq '.assets[] | "\(.digest // "none" | ltrimstr("sha256:")) \(.name)"' | sort) ||
    die "can't read release $id"
  [ "$got" = "$want" ] || {
    diff <(echo "$want") <(echo "$got") >&2 || true
    die "the files on GitHub aren't the ones built here (< local, > GitHub)"
  }
  step "GitHub has all $(wc -l <<<"$want" | tr -d ' ') files, with the same SHA-256"
}

# The Homebrew formula and the Scoop manifest, which goreleaser leaves out of checksums.txt.
formula=.builds/homebrew/Formula/pocketone.rb manifest=.builds/scoop/bucket/pocketone.json
tap_sums() { (cd "$1" && [ -s "$formula" ] && [ -s "$manifest" ] && cat "$formula" "$manifest" | sum) || die "no formula or manifest in $1/.builds"; }
tap_files_unchanged() {
  local now
  now=$(tap_sums "$1") || exit 1
  [ "$now" = "$2" ] || die "the Homebrew formula or Scoop manifest changed since it was staged"
  step "the Homebrew formula and Scoop manifest are unchanged"
}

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

case "${1:-}" in
--check)
  sha=$(in_sync)
  start_check "$sha"
  step "examples/pocketone/release.sh --status shows how it's doing"
  exit 0
  ;;

--status)
  sha=$(in_sync)
  ok=0
  run=$(check_run "$sha") || die "gh run list failed"
  if [ -z "$run" ]; then
    step "no release check on ${sha:0:9} yet; start one with --stage vX.Y.Z"
    ok=1
  else
    read -r _ status conclusion url <<<"$run"
    step "release check on ${sha:0:9}: $status $conclusion $url"
    [ "$status $conclusion" = "completed success" ] || ok=1
  fi
  for record in "$stages"/v*.json; do
    [ -f "$record" ] || continue
    version=$(jq -r .version "$record")
    if [ "$(jq -r .commit "$record")" != "$sha" ]; then
      step "$version: staged from another commit ($(jq -r '.commit[0:9]' "$record")); stage it again to release it"
      continue
    fi
    step "$version: staged, draft $(jq -r .url "$record")"
    run=$(staged_image_run "$sha" "$version") || die "gh run list failed"
    if [ -z "$run" ]; then
      step "$version: no desktop build image yet; stage it again"
      ok=1
    else
      read -r _ status conclusion url <<<"$run"
      step "$version: desktop build image: $status $conclusion $url"
      [ "$status $conclusion" = "completed success" ] || ok=1
    fi
  done
  exit $ok
  ;;

--stage)
  version=${2:-}
  valid_version "$version"
  for tool in gh goreleaser jq bsdtar unzip; do command -v "$tool" >/dev/null || die "$tool isn't installed"; done
  sha=$(in_sync)
  version_unused "$version" "$sha"
  published=$(timeout 30 gh api "repos/$repo/releases?per_page=100" --jq ".[] | select(.tag_name == \"$version\" and (.draft | not)) | .html_url")
  [ -z "$published" ] || die "$version is already released: $published"

  mkdir -p "$stages"
  stages=$(cd "$stages" && pwd)
  clone=$stages/$version record=$stages/$version.json notes=$stages/$version.md
  rm -f "${stages:?}/${version:?}.json" # until everything below passed, nothing is staged
  step "release notes for $version"
  examples/pocketone/release-notes.sh "$version" >"$notes" ||
    die "no release notes; stamp the changelogs first (go run ./.github/extensions release $version)"
  [ -s "$notes" ] || die "the release notes for $version are empty"
  # A release with a user-facing feature has a blog post, which the notes link to and the Discussions announcement
  # carries; a maintenance release (fixes only) has none (CHANGELOG.md). The header links the post only when it exists.
  post="site/pb_pages/(main)/blog/pocketone-${version//./-}.md"
  if [ -f "$post" ]; then
    export POCKETONE_BLOG_URL="https://pocketone.dev/blog/pocketone-${version//./-}"
    step "blog post: $post"
  else
    export POCKETONE_BLOG_URL=""
    step "no blog post for $version (maintenance release): the notes won't link one"
  fi

  start_check "$sha"
  start_image "$sha" "$version"

  # Build in a clone of the commit: files that aren't committed can't get in, and this checkout stays free. The tag
  # goreleaser needs exists only in the clone, which can't push.
  step "cloning ${sha:0:9} into $clone"
  rm -rf "${stages:?}/${version:?}"
  git clone -q --no-tags --no-checkout "$PWD" "$clone"
  git -C "$clone" remote set-url origin "https://github.com/$repo.git"
  git -C "$clone" remote set-url --push origin DISABLED
  git -C "$clone" checkout -q --detach "$sha"
  git -C "$clone" tag -a "$version" -m "PocketOne $version" "$sha"
  # Ask the check which Go it uses before spending minutes on a build it wouldn't match.
  go=$(cd "$clone" && go env GOVERSION)
  same_go() {
    [ "$1" = "$go" ] || die "this machine has $go, but the release check uses $1: use the same Go (upgrade it with its package manager) and stage again"
  }
  checked=""
  for _ in 1 2 3 4 5 6 7 8 9; do
    run=$(check_run "$sha") || die "gh run list failed"
    [ -z "$run" ] || checked=$(check_go "${run%% *}")
    [ -z "$checked" ] || break
    step "waiting for the release check to say which Go it uses"
    sleep 10
  done
  if [ -n "$checked" ]; then same_go "$checked"; else step "it hasn't said yet; the release compares it with $go"; fi

  step "goreleaser: build, package, and upload to a draft release"
  GITHUB_TOKEN="${GITHUB_TOKEN:-$(gh auth token)}"
  export GITHUB_TOKEN
  (cd "$clone" && goreleaser release --config "$config" --clean --timeout 30m --release-notes "$notes")

  release=$(timeout 30 gh api "repos/$repo/releases?per_page=100" --jq ".[] | select(.draft and .tag_name == \"$version\") | \"\(.id) \(.html_url)\"")
  [ "$(grep -c . <<<"$release")" = 1 ] || die "expected one draft release for $version, found: ${release:-none}"
  read -r id url <<<"$release"
  bg binaries_from "$clone" "$sha" "$go"
  bg packages_hold_binaries "$clone"
  bg uploads_match "$clone" "$id"
  join || die "$version is not staged"

  taps=$(tap_sums "$clone")
  jq -n --arg version "$version" --arg commit "$sha" --arg go "$go" --arg id "$id" --arg url "$url" --arg taps "$taps" \
    '{version: $version, commit: $commit, go: $go, release: $id, url: $url, taps: $taps}' >"$record.tmp"
  mv "$record.tmp" "$record"
  step "$version is staged from ${sha:0:9}: read the draft at $url"
  step "once --status shows the check and the image passed: examples/pocketone/release.sh $version"
  exit 0
  ;;

v*) ;;
*) die "usage: $0 --stage vX.Y.Z | --status | --check | vX.Y.Z" ;;
esac

version=$1
valid_version "$version"
clone=$stages/$version record=$stages/$version.json
[ -f "$record" ] || die "$version isn't staged; first: examples/pocketone/release.sh --stage $version"
IFS=$'\t' read -r staged go id taps < <(jq -r '[.commit, .go, .release, .taps] | @tsv' "$record")
SECONDS=0
# Once the tag is on GitHub the release has started, and it's finished from the staged commit wherever main is by now.
pushed=$(timeout 20 git ls-remote origin "refs/tags/$version^{}" | cut -f1) || die "can't read origin's tags"
if [ -n "$pushed" ]; then
  [ "$pushed" = "$staged" ] || die "tag $version on GitHub is ${pushed:0:9}, not the staged ${staged:0:9}"
  step "tag $version is already on GitHub; finishing its release"
  timeout 30 git fetch -q origin "refs/tags/$version:refs/tags/$version" || die "can't fetch tag $version"
  sha=$staged
else
  sha=$(in_sync)
  [ "$sha" = "$staged" ] || die "$version was staged from ${staged:0:9}, but main is at ${sha:0:9}; stage it again"
fi

# Everything is checked before anything public changes.
check_passed() {
  local run checked
  run=$(check_run "$sha") || die "gh run list failed"
  passed "release check on ${sha:0:9}" "$run"
  checked=$(check_go "${run%% *}") || die "can't read the release check's jobs"
  [ "$checked" = "$go" ] || die "built with $go, but the release check used ${checked:-an unknown Go}; stage again with the same Go"
}
image_passed() {
  local run
  run=$(staged_image_run "$sha" "$version") || die "gh run list failed"
  passed "desktop build image for $version" "$run"
}
bg check_passed
bg image_passed
bg version_unused "$version" "$sha"
bg files_unchanged "$clone"
bg tap_files_unchanged "$clone" "$taps"
bg binaries_from "$clone" "$sha" "$go"
bg uploads_match "$clone" "$id"
join || die "$version is not released$([ -n "$pushed" ] && echo " yet, or not completely" || echo "; nothing was changed")"
step "checked in ${SECONDS}s"

git rev-parse -q --verify "refs/tags/$version" >/dev/null || git tag -a "$version" -m "PocketOne $version" "$sha"
step "pushing tag $version"
timeout 60 git push -q origin "refs/tags/$version"
[ "$(timeout 20 gh api "repos/$repo/commits/$version" --jq .sha)" = "$sha" ] || die "tag $version on GitHub isn't ${sha:0:9}; not publishing"

# goreleaser leaves the discussion category out of a draft, so publishing sets it: it starts the announcement.
if [ "$(timeout 20 gh api "repos/$repo/releases/$id" --jq .draft)" = true ]; then
  step "publishing"
  timeout 30 gh api -X PATCH "repos/$repo/releases/$id" -f "tag_name=$version" -F draft=false \
    -f discussion_category_name=Announcements --jq .html_url >/dev/null || die "publishing failed; run this again"
fi
[ "$(timeout 20 gh api "repos/$repo/releases/tags/$version" --jq '"\(.id) \(.draft)"')" = "$id false" ] ||
  die "$version isn't the published release $id; look at https://github.com/$repo/releases"
[ -n "$(timeout 20 gh api "repos/$repo/releases/$id" --jq '.discussion_url // ""')" ] ||
  step "WARNING: GitHub shows no Discussions announcement for $version yet; check it"
step "published after ${SECONDS}s: https://github.com/$repo/releases/tag/$version"

# Anyone can download it: no sign-in here.
downloadable() {
  local i
  for i in 1 2 3 4 5; do
    if curl -fsSL -m 15 "https://github.com/$repo/releases/download/$version/checksums.txt" | cmp -s - "$clone/.builds/checksums.txt"; then
      step "the public download works"
      return
    fi
    step "the public download isn't there yet (attempt $i)"
    sleep 2
  done
  die "the public download of $version doesn't work"
}
# Pushing the tag made build-image.yml give the staged image its version tag.
image_tagged() {
  local run status="" conclusion url deadline=$((SECONDS + 180))
  while [ "$SECONDS" -lt "$deadline" ]; do
    run=$(tag_image_run "$sha" "$version") || run=""
    if [ -n "$run" ]; then
      read -r _ status conclusion url <<<"$run"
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
bg put_file pocketonehq/homebrew-tap Formula/pocketone.rb "$clone/$formula" \
  "Brew formula update for pocketone version $version"
bg put_file pocketonehq/scoop-bucket bucket/pocketone.json "$clone/$manifest" \
  "Scoop update for pocketone version $version"
bg downloadable
bg image_tagged
join || die "$version is published, but a step above failed: fix it and run this again"

rm -rf "${stages:?}/${version:?}"
rm -f "${stages:?}/${version:?}.json" "${stages:?}/${version:?}.md"
step "$version is out, ${SECONDS}s after the start: https://github.com/$repo/releases/tag/$version"
