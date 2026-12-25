---
owners: ["@benallfree"]
version: 0.1.1
title: "Config"
group: binary
summary: "The pocketone.yaml config file, with secrets in a .env beside it."
---

# Config

PocketOne's config file: `pocketone.yaml`, with secrets in a `.env` beside it. Put your app's settings in one file
instead of a long line of flags. Each extension has its own section in the file.

## Install

Config is built into `pocketone` and always on. Without a `pocketone.yaml`, nothing changes: every setting keeps its
default and the flags work as usual.

In your own Go build, load the file before the app is created, so its values can be the flags' defaults:

```go
cfg, err := config.Load(config.FromArgs(os.Args[1:]))
if err != nil {
	log.Fatal(err)
}
a, err := standard.AppFromConfig(cfg) // the whole app section, ext/standard
if err != nil {
	log.Fatal(err)
}
app := standard.New().NewApp(a.PocketBase, a.JS)
app.RootCmd.AddCommand(config.NewCommand(func() config.Options { return config.FromArgs(os.Args[1:]) }))
```

The module is `pocketone.dev/ext/config`. [`examples/pocketone/binary/binary.go`](../../examples/pocketone/binary/binary.go)
shows the full wiring: every `app` key as a flag default, and the `server` keys as the serve command's defaults.

## Configure

### Where the files are

- `pocketone.yaml` is looked for in the working directory, then next to the executable. `--config <path>` picks
  another file.
- The `.env` is looked for beside the config file (or in the working directory when there is no config file).
  `--env-file <path>` picks another one.
- Relative paths in the file are relative to the file's folder, so it works from any working directory.

### What goes in it

Each top-level key is one section, owned by the extension that uses it. This package owns three:

- `app`: your app, as every command that opens it reads it (`serve`, `migrate`, `superuser`, `litestream`, `token`,
  `oauth`, `template`): `dir`, `dev`, `encryption_env`, `query_timeout`, `jsvm`, `hooks_dir`, `hooks_pool`,
  `migrations_dir`, the defaults of those commands' flags of the same name, plus `env_allow`.
- `server`: what `serve` reads. `http`, `https` and `origins` are the defaults for `serve --http`, `--https` and
  `--origins`; for a single app, `public_dir`, `index_fallback`, `pages_dir`, `hooks_watch` and `automigrate` are the
  defaults for `--publicDir`, `--indexFallback`, `--pagesDir`, `--hooksWatch` and `--automigrate`.
- `multisite`: add it only to run many instances from one binary (see [Integrations](#integrations)); it runs pocker,
  or docker when there's a `docker` section.

```yaml
server:
  http: 127.0.0.1:8090
  origins: ["*"]
  public_dir: ./pb_public
app:
  dir: ./pb_data
  hooks_dir: ./pb_hooks
  env_allow: [STRIPE_KEY]
  js_limits:          # limits on the app's JS; none unless set here
    memory: 128MiB
    task_time: 10s
    await_time: 30m
litestream:
  retention: 168h
```

Other extensions' sections (such as `litestream` above) are described on their own pages. `pocketone config` lists every
section your binary knows.

### Flags win

A flag on the command line always wins over the file. The file only changes the defaults.

### Secrets in the .env

Write `$VAR` or `${VAR}` in any value, and keep the secret in the `.env`:

```yaml
autotls:
  dns:
    api_token: $CF_API_TOKEN
```

```bash
# .env
CF_API_TOKEN=abc123
```

- A name is looked up in the `.env` first, then in the process environment. `$$` is a literal `$`.
- A name that is set nowhere stops the app at startup, with the missing names listed.
- The `.env` takes `KEY=VALUE` lines. Blank lines, `# comments` and an `export ` prefix are fine. Quote a value to keep
  its spaces; double quotes also understand `\n`, `\t`, `\"` and `\\`.
- The `.env` is used only for these references. It is never put in the process environment, so your JS hooks
  (`$os.getenv`) don't see it, unless you list a name in `app.env_allow`.

## Use

### See every section

```bash
pocketone config
```

It prints each section with its description and defaults, as YAML you can copy into your file. For the same list as
JSON (each section's name, description, owning extension, and each key with its type and default):

```bash
pocketone config --json
```

### Check your file

```bash
pocketone config check
```

It reads the file and the `.env` and reports problems, or a line like:

```
/srv/app/pocketone.yaml: ok (3 sections), secrets from /srv/app/.env
```

With no file it says `no config file: defaults only`.

### What stops startup

The app won't start, and says why, when the file has:

- a top-level key no extension in the binary owns (usually a typo); the error lists the sections it knows;
- the same section twice;
- a value that doesn't fit its key (for example text where a number goes);
- a `$VAR` that is set in neither the `.env` nor the environment.

An empty section (`litestream:` with nothing after it) is allowed and means all defaults.

## Integrations

### Works with

| Extension | How they fit |
|---|---|
| Every extension with a section | Each extension declares its own section; its values become that extension's defaults or flag defaults. [Litestream](../litestream/README.md), [S3 Redirect](../s3redirect/README.md) and [Auto TLS](../autotls/README.md) are examples. |
| [Multisite](../multisite/README.md) | Add a `multisite` section and `pocketone serve` runs many instances instead of one app, on one runtime: [Docker](../docker/README.md) with a `docker` section, else [Pocker](../pocker/README.md). The `app` section and `env_allow` don't apply then; each instance has its own folder under its runtime's root. |

### The server section with many instances

On a multisite host, `server` has a few more keys: `https` is the main address, `http` then redirects plain HTTP to it
(`http` alone serves plain HTTP), `plain` lists extra plain-HTTP addresses with no redirect, `tls` names a certificate
and key file (reloaded when they change), and `shutdown_timeout` limits how long in-flight requests get at stop.

```yaml
multisite: {}
server:
  https: ":443"
  http: ":80"
  plain: [":8080"]
  tls: { cert: /etc/certs/cert.pem, key: /etc/certs/key.pem }
```

### Give your extension a section

Declare it in your own package with a typed key and defaults:

```go
type Config struct {
	Limit int `yaml:"limit" doc:"Requests per minute. The --limit flag wins."`
}

var Section = extkit.NewSection("firewall", Config{Limit: 60}, "Request limits for the app.")

cfg, found := firewall.Section.Get()   // the defaults with the file's values applied
cfg, err := firewall.Section.Require() // fails when the file doesn't have the section
```

- An extension reads a section only through its owner's key, so it can read only sections from packages it imports.
  There is no lookup by name and no access to the raw file.
- The `doc:"…"` tag on each field describes the key in `pocketone config --json` and in the key table on
  pocketone.dev.
- `config.Load` checks every section when the app starts, so a bad value fails early.

## Example

Config is built into `pocketone`: [`examples/pocketone/binary/binary.go`](../../examples/pocketone/binary/binary.go) loads `pocketone.yaml` with it before the app starts and adds the `config` command.

## Go API

- `config.FromArgs(args)` reads `--config` and `--env-file` before the full flag parse.
- `config.Load(opts)` finds, reads and checks the files, and makes them the source for every section.
  `config.Read(opts)` does the same without checking or installing them.
- `(*Config).ResolvePath(p)` makes a relative path from the file absolute, relative to the file's folder.
- `(*Config).AllowEnv(names)` copies those `.env` values into the process environment (what `app.env_allow` does).
- `config.Describe()` returns every section with its keys, types, defaults and docs (the data behind `--json`).
- `config.NewCommand(opts)` is the `config` command.

## License

MIT
