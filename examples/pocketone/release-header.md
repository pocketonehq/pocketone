## Install or upgrade

**New install on macOS or Linux:**

```bash
brew install pocketonehq/tap/pocketone
```

That's Homebrew; the formula comes from [pocketonehq/homebrew-tap](https://github.com/pocketonehq/homebrew-tap).

**New install on Windows:**

```powershell
scoop bucket add pocketonehq https://github.com/pocketonehq/scoop-bucket
scoop install pocketone
```

That's [Scoop](https://scoop.sh); the manifest comes from [pocketonehq/scoop-bucket](https://github.com/pocketonehq/scoop-bucket). To install without Scoop, see [Windows without Scoop](https://pocketone.dev/docs/guides/advanced-installation#windows-without-scoop).

**Without Homebrew, on macOS or Linux:**

```bash
curl -fsSL https://pocketone.dev/install.sh | sh
```

On Linux it installs the `.deb`, `.rpm` or `.apk` package below for your system, which adds a systemd service ([Run PocketOne on a Linux server](https://pocketone.dev/docs/guides/linux-server) covers setting it up); on macOS it puts `pocketone` in `/usr/local/bin`.

**Upgrade:**

```bash
brew update && brew upgrade pocketone
```

`brew update` refreshes the tap first: Homebrew does that on its own only once a day, so a plain `brew upgrade` can miss a release that's hours old.

On Windows with Scoop, `scoop update pocketone`. If you used the install script (or a Linux package), run the script again. Otherwise, run `pocketone upgrade` (it keeps the old executable as `pocketone-<version>`, `pocketone-<version>.exe` on Windows) or download the zip below. Check the **Upgrading** section below, if this release has one, before you upgrade.

## What's in this release
