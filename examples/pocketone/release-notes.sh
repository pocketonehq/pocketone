#!/usr/bin/env bash
# Prints one release's notes for GitHub: a link to its blog post when it has one, how to install or upgrade
# (release-header.md), then its section of CHANGELOG.md (without its heading), with relative links (each extension's new
# version, in its own changelog) pointing at the release on GitHub. The changelogs must be stamped with the version;
# .github/candidate.sh does that.
#
# GitHub renders every newline in release notes as a line break: never hard-wrap release-header.md or a changelog line.
# Usage: examples/pocketone/release-notes.sh v0.0.1-alpha.3 > /tmp/notes.md
set -euo pipefail

version="${1:?usage: $0 vX.Y.Z}"
cd "$(dirname "$0")/../.."
notes=$(go run ./.github/extensions release-notes "$version")
[ -n "$notes" ] || { echo "no release notes for $version" >&2; exit 1; }
# A release with a user-facing feature has a blog post; a maintenance release (fixes only) has none (CHANGELOG.md).
post=pocketone-${version//./-}
if [ -f "site/pb_pages/(main)/blog/$post.md" ]; then
  printf '**[Read the announcement on the blog](https://pocketone.dev/blog/%s)**\n\n' "$post"
fi
cat examples/pocketone/release-header.md
printf '\n%s\n' "$notes"
