# Mothership changelog

Changes to `ext/mothership`, newest first. A user-visible change adds its line under `## Unreleased` in the same
commit. Each PocketOne release raises this extension's `version:` when there's something under `## Unreleased` and
renames the section to that version ([Changelogs](../../docs/extensions.md#changelogs)).

## Unreleased

### Fixed

- After its stream to the mothership reconnects, an edge asks again for the instances it was serving, until each is answered. Before, a power-off, a suspension or a changed setting didn't reach a running app until a request named one of its hostnames. An instance first served while the stream was down is followed too.

## 0.0.2 (2026-12-20)

- instance.watch/v1 calls need the `instance_watch` scope (was `fleet`); edges signing in as superusers with full rights are unaffected.

### Fixed

- A panic on one of its background goroutines is logged (`background panic recovered`) instead of stopping the process, which on a multisite host stopped every instance.
- An edge's unwatch for a hostname it had asked for again no longer drops the newer watch, which left the edge serving its cached answer with no more changes for that hostname. Host events now carry the latest Watch number, and an unwatch that names an older number leaves the follow in place (instance.watch/v1: `Event.Watch`, `UnwatchInput.Watch`; an unwatch with no number works as before, so edges and the mothership can be upgraded in any order).

## 0.0.1 (2026-12-03)

### Upgrading

1. Edges follow the mothership lazily over instance.watch/v1 instead of PocketBase's realtime: run the mothership with `mothership: { serve: true, apex: <your apex> }` (the edges' `apex` moves there) before upgrading the edges. Go: the `mirror` package is gone; use `client.FromSection` / `client.New`, and provide cache/v1 on the host (`cache.Extension.Host`).

### Added

- instance.watch/v1 (`Server`): each edge opens one stream, asks for a hostname the first time a request names it, and hears its changes after that; the mothership resolves through instance.resolve/v1 (`Schema` provides the default over its collections).
- The edge client (`client`): instance.source/v1 and instance.lookup/v1 from the mothership, answers kept in the host's cache bucket `mothership.hosts`, served from cache while the mothership can't be reached.

### Fixed

- The watch server stops its resolves and waits for them when the app terminates, before the database closes; a resolve still running read through the closed app and the process panicked on every stop.

