# Core audit and core branches

Core is every path outside what PocketOne owns (see [AGENTS.md](../../AGENTS.md)). Core changes only for hooks that let
`ext/` extend or override behavior, and for upstream bug fixes. This folder holds the scripts that check them.

## Every core change gets an independent audit before it reaches main

Any commit to `main` that changes core must pass an audit by a reviewer who didn't write it (a fresh agent with no
context from the change's session, or a human), and must record the result in a `Core-Audit:` commit trailer. Pushes
to `main` don't wait on CI, so the audit happens before you push; the nightly run (`.github/workflows/nightly.yml`)
flags any core commit of the day that lacks one, and pull requests are checked on the pull request.

1. Get the core diff: `.github/core-audit/core-diff.sh origin/main HEAD` (or `<sha>^ <sha>` for one commit).
2. Give the reviewer only that diff, this section, and the commit message. For each changed hunk it answers:
   - **Necessary:** could this live in `ext/` instead, using hooks core already has (upstream's own, or PocketOne's existing
     seams such as `OnFilesystemCreate`, `BaseAppConfig.AppMigrations`/`OnLog`, or the `ext/jsvm` engine's extension methods)?
   - **Minimal:** is it the smallest seam that works, with no feature logic, policy or extension-specific names in core?
   - **Sensible:** marked `// PocketOne:`, documented on the hook, upstream behavior unchanged when nothing uses it, tested?
   - **Listed:** a new or changed hook is on its `core-hook/<name>` branch (a new one is added to `HOOK_STACK`) and has
     its row in the README's "Changes we made to PocketBase" Hooks table (what it lets extensions do, which extensions
     use it, its diff); a bug fix has its `core-bugfix/<name>` branch and its row in the Bugfixes table.
3. Pass: add the trailer and push. Fail: move the logic to `ext/` or shrink the seam, then audit again.

Trailer forms (the last line of the commit message, after a blank line):

```
Core-Audit: pass - <one line: what the core change is and why it can't live in ext/>
Core-Audit: upstream-merge v0.x.y
```

`upstream-merge` is only for merging a PocketBase release; resolve conflicts in the `// PocketOne:` spots and audit any
PocketOne change the merge forced.

## Branches that show our core changes

Three kinds, all on upstream `master` (PocketBase's release line; `develop` is unstable and never a base) and code only
(no `_test.go` files), rebuilt and force-pushed (never merged) by `core-changes-branch.sh` after every upstream pull
and after a core change lands on main:

- `core-changes`: upstream `master` plus one commit holding every core change on `main` (no `ext/` or other
  PocketOne-owned paths), to audit all of it in one diff.
- `core-hook/<name>`: one hook each, stacked in the script's `HOOK_STACK` order (each on the one before), so its diff
  against the previous branch shows just that hook.
- `core-bugfix/<name>`: one upstream bug fix each, written for upstream (no `// PocketOne:` markers).

The script ends with a sum check: the hook stack plus every bugfix branch must match `core-changes` in code (comments
may differ), so a core change on `main` without its branch fails it. Run
`git fetch upstream origin && .github/core-audit/core-changes-branch.sh`, then
`git push --force origin core-changes 'refs/heads/core-hook/*' 'refs/heads/core-bugfix/*'`, and commit `README.md` if
the script repinned its compare links. Conflicts stop the script with the worktree left to resolve; resolutions are
remembered (rerere) for later runs.

The `upstream` remote and syncing with it: [docs/maintainers/upstream-sync.md](../../docs/maintainers/upstream-sync.md).

## Core changes that aren't hooks

Bug fixes to upstream behavior, each tested and meant for upstream; drop each one once upstream has it:

- `apis/middlewares.go` `logRequest`: logs the status the client actually got for a plain error, not 0.
- `core/notify_watcher.go`: keeps the notify file until the next write, so macOS (kqueue) sees the change.
- `core/notify_watcher.go`: stops the watcher goroutine (and waits for it) before `ClearBootstrap`, which it raced
  (`TestNotifyWatcher_StoppedBeforeClearBootstrap`, `TestNotifyWatcher_QueuedReloadAfterClearBootstrap`).
- `tools/cron/cron.go` `Start`: the ticker goroutine keeps its own ticker, since `Stop` (buffered `tickerDone`
  since v0.42) no longer waits for it before setting `c.ticker` to nil (`TestCronStopDoesNotRaceTicker`).
- `apis/realtime.go` record and dry-cache broadcasts: messages go through `subscriptions.SendOrdered`
  (`tools/subscriptions/ordered.go`), one ordered queue per client, instead of a goroutine per message, which
  delivered them in any order (`TestRealtimeBroadcastKeepsOrderPerClient`, `TestSendOrdered`).
- `tools/subscriptions/client.go` `DefaultClient`: `Discard` ends pending sends and waits for them before it closes
  the channel, instead of closing it under them and recovering their panic (`TestDiscardWhileSending`).
