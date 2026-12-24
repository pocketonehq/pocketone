# Shared by examples/pocketone/release.sh (which releases a candidate) and .github/candidate.sh (which makes them).
repo=pocketonehq/pocketone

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

valid_version() {
  [[ "$1" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$ ]] || die "not a version: $1"
}

sum() { shasum -a 256 | cut -d' ' -f1; }

# The commit a tag on GitHub points at, or nothing.
remote_tag() {
  local refs
  refs=$(timeout 20 git ls-remote origin "refs/tags/$1" "refs/tags/$1^{}") || die "can't read origin's tags"
  tail -1 <<<"$refs" | cut -f1 # the ^{} line, the commit of an annotated tag, comes last
}

# A tag the Go proxy has seen can never point at another commit, so a version it knows is burned.
proxy_unaware() {
  local code
  code=$(curl -s -m 10 -o /dev/null -w '%{http_code}' "https://proxy.golang.org/pocketone.dev/@v/$1.info" || true)
  [ "$code" != 200 ] || die "the Go proxy already knows $1; pick the next version"
  step "version $1 is unused"
}

# Every candidate's run, newest first: "<id> <commit> <status> <conclusion> <version> <url>". Its runs are named
# "candidate vX.Y.Z". Only runs somebody with write access started, on a candidate branch: a pull request can change
# candidate.yml and give its own runs any name.
candidate_runs() {
  timeout 30 gh run list -R "$repo" --workflow candidate.yml --event workflow_dispatch --limit 200 \
    --json databaseId,headSha,headBranch,status,conclusion,displayTitle,url \
    --jq '.[] | select(.headBranch | startswith("candidate/")) | "\(.databaseId) \(.headSha) \(.status) \(if (.conclusion // "") == "" then "-" else .conclusion end) \(.displayTitle | ltrimstr("candidate ")) \(.url)"'
}

# Every draft that is a candidate: "<release id> <commit> <version> <url>".
candidate_drafts() {
  timeout 30 gh api "repos/$repo/releases?per_page=100" \
    --jq '.[] | select(.draft and (.name | test("^PocketOne v[^ ]+ \\(candidate [0-9a-f]+\\)$"))) | "\(.id) \(.target_commitish) \(.tag_name) \(.html_url)"'
}

# The release on GitHub holds exactly the files in checksums.txt (and that file), by GitHub's own SHA-256 of each.
uploads_match() {
  local sums=$1 id=$2 want got
  want=$( (cat "$sums"; echo "$(sum <"$sums")  checksums.txt") | awk '{print $1, $2}' | sort)
  got=$(timeout 30 gh api "repos/$repo/releases/$id" --jq '.assets[] | "\(.digest // "none" | ltrimstr("sha256:")) \(.name)"' | sort) ||
    die "can't read release $id"
  [ "$got" = "$want" ] || {
    diff <(echo "$want") <(echo "$got") >&2 || true
    die "the files on GitHub aren't the ones that were built (< built, > GitHub)"
  }
  step "GitHub has all $(wc -l <<<"$want" | tr -d ' ') files, with the SHA-256 they were built with"
}

# binary_from FILE NAME COMMIT GO: the binary carries the commit, with nothing uncommitted, and was built with GO.
binary_from() {
  local info
  info=$(go version -m "$1") || die "no build information in $2"
  grep -q "vcs.revision=$3\$" <<<"$info" || die "$2 was not built from $3"
  grep -q 'vcs.modified=false$' <<<"$info" || die "$2 was built with uncommitted changes"
  [[ "$(head -1 <<<"$info")" == *": $4" ]] || die "$2 was not built with $4"
}

# Every release that adds something has Highlights, which a person writes. Without them this says so.
warn_highlights() {
  local section
  section=$(git show "$2:CHANGELOG.md" | awk -v v="$1" '/^## /{ on = ($2 == v) } on')
  if grep -q '^### Added' <<<"$section" && ! grep -q '^### Highlights' <<<"$section"; then
    step "WARNING: $1 adds something but has no Highlights: write them under ## Unreleased in CHANGELOG.md on main"
  fi
}
