# Syncing with upstream PocketBase

## The `upstream` remote

The `upstream` remote is pocketonehq's mirror of PocketBase,
[`github.com/pocketonehq/pocketbase`](https://github.com/pocketonehq/pocketbase): every PocketBase branch and tag,
fast-forwarded once a day from `https://ganigeorgiev.com/git/pocketbase/pocketbase` by the mirror's own workflow, so
day-to-day fetches never reach PocketBase's server. Never fetch PocketBase's server from your own machine. Set it up once
per clone, without tags (PocketBase's `v0.x` tags must never land here, or Go would take them for PocketOne releases):

```
git remote add upstream https://github.com/pocketonehq/pocketbase.git
git config remote.upstream.tagopt --no-tags
```

To fetch one release without its tag: `git fetch upstream refs/tags/vX.Y.Z`.

## Merging a PocketBase release

Merge `upstream/master` (a PocketBase release) into `main` on a side branch in its own worktree, never on `main`
directly, and review it before it lands:

1. `git worktree add -b upstream-sync/vX.Y.Z <dir> origin/main`, then `git merge --no-ff --no-commit upstream/master`.
   Resolve conflicts at the `// PocketOne:` spots. Then run `.github/upstream-changelog.sh`: `CHANGELOG.md` is ours, and
   it copies upstream's `CHANGELOG.md` into `CHANGELOG.pocketbase.md`.
2. Review what changed (`git log --oneline <old base>..upstream/master` and `CHANGELOG.pocketbase.md`): for each change,
   what it means for our hooks, extensions and contracts, and fix in `ext/` what it breaks.
3. Check each bug fix in [Core changes that aren't hooks](../../.github/core-audit/README.md#core-changes-that-arent-hooks):
   if upstream now fixes it, drop ours (and its `core-bugfix/<name>` branch and README row); if upstream changed the code
   around it, keep ours only for what is still broken.
4. `go mod tidy` in every module (upstream's dependency bumps reach them), build, vet, and run the full test suite.
5. Commit with `Core-Audit: upstream-merge vX.Y.Z`, add the **PocketBase** line to `CHANGELOG.md`, rebuild the
   core branches with `core-changes-branch.sh` ([core branches](../../.github/core-audit/README.md#branches-that-show-our-core-changes)),
   then merge the side branch into local `main` and push it.
