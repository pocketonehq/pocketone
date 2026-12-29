// Package binary is the standard PocketOne binary, for `pocketone` (examples/pocketone's main) and for builds on top of
// it that add their own commands (PocketHost's `pockethost`): PocketBase's examples/base plus the standard set
// (ext/standard: settings, tokens (with its OAuth server), remotes, mcp, pages, storage (s3-fallback), s3redirect,
// litestream, bulkmail, deploy, wasm, uicache) and the extras added here (autotls, mailtrap, upgrade).
package binary

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"pocketone.dev/ext/multisite"
	"pocketone.dev/ext/vacuum"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/cmd"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/plugins/migratecmd"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/osutils"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"pocketone.dev/ext/autotls"
	"pocketone.dev/ext/check"
	"pocketone.dev/ext/config"
	clicmdv1 "pocketone.dev/ext/contracts/cli/commands/v1"
	"pocketone.dev/ext/desktop"
	"pocketone.dev/ext/docker"
	"pocketone.dev/ext/extkit"
	"pocketone.dev/ext/litestream"
	"pocketone.dev/ext/mailtrap"
	"pocketone.dev/ext/mothership"
	"pocketone.dev/ext/pages"
	"pocketone.dev/ext/pocker"
	"pocketone.dev/ext/s3redirect"
	"pocketone.dev/ext/standard"
	"pocketone.dev/ext/upgrade"
)

// PoweredBy is the X-Powered-By this binary sends on every response: "PocketOne 0.0.2" (see pocker.Version).
var PoweredBy = "PocketOne " + pocker.Version()

// Options are what a build on top of PocketOne changes. The zero value is `pocketone`.
type Options struct {
	// Version is what `--version` prints (default "<PocketOne version> (PocketBase <version>)").
	Version string
	// Upgrade is where `upgrade` gets releases (default PocketOne's, pocketonehq/pocketone).
	Upgrade upgrade.Config
	// Commands are the build's own commands, added to PocketOne's; one with the name of a PocketOne command replaces
	// it. They run without opening the app, so they read no pocketone.yaml and take no app flags: each parses its own
	// arguments (set DisableFlagParsing for flag-package parsers).
	Commands []*cobra.Command
}

// Main runs the binary on os.Args and exits on error.
func Main(o Options) {
	if o.Version == "" {
		o.Version = versionString()
	}
	if versionRequested(os.Args[1:]) {
		// `--version` reads nothing: a missing or broken pocketone.yaml (or .env) must not stop it
		fmt.Println(o.Version)
		return
	}
	if own := ownCommand(o.Commands, os.Args[1:]); own != nil {
		// the build's own command: a root with only those, so nothing of the app is loaded
		root := &cobra.Command{Use: filepath.Base(os.Args[0]), Version: o.Version, SilenceUsage: true}
		root.SetVersionTemplate("{{.Version}}\n")
		root.AddCommand(o.Commands...)
		if err := root.Execute(); err != nil {
			os.Exit(1)
		}
		return
	}

	extkit.Version = pocker.Version() // remote/v1's status reports it
	// pocketone.yaml (and the .env beside it): each extension's section, defaults for the flags below (flags win)
	appDir := parentApp(os.Args[1:]) // "": the working directory
	cfgOpts := config.FromArgs(os.Args[1:])
	cfgOpts.Dir = appDir
	cfg, err := config.Load(cfgOpts)
	if err != nil {
		log.Fatal(err)
	}
	if _, host := multisite.Section.Get(); host && firstArg(os.Args[1:]) == "serve" {
		// a `multisite` section in pocketone.yaml: serve many instances (pocker, docker) instead of a single app
		if handled, err := serveMany(cfg); handled {
			if err != nil {
				log.Fatal(err)
			}
			return
		}
	}
	// the app section: what the app is built from, and the defaults of the app flags below
	appCfg, err := standard.AppFromConfig(cfg)
	if err != nil {
		log.Fatal(err)
	}

	if appDir != "" && appCfg.PocketBase.DefaultDataDir == "" {
		appCfg.PocketBase.DefaultDataDir = filepath.Join(appDir, "pb_data")
	}

	app := pocketbase.NewWithConfig(appCfg.PocketBase)
	// `pocketone --version`: "0.0.2 (PocketBase 0.41.1)", like `pockethost --version`
	app.RootCmd.Version = o.Version
	app.RootCmd.SetVersionTemplate("{{.Version}}\n")
	var cfgPath, envPath string
	app.RootCmd.PersistentFlags().StringVar(&cfgPath, "config", "", "the config file (default ./pocketone.yaml, else next to the executable)")
	app.RootCmd.PersistentFlags().StringVar(&envPath, "env-file", "", "secrets for $VAR references in the config file (default .env beside it); never passed to the app")
	app.RootCmd.AddCommand(config.NewCommand(func() config.Options { return cfgOpts }))
	// `check [folder]`: what won't work when an app moves to PocketOne and the newest PocketBase
	app.RootCmd.AddCommand(check.NewCommand(app.RootCmd.Name()+" "+o.Version, checkSyntax))
	// `docker seed|update`: a Docker host's release binaries, with a `docker` section in pocketone.yaml
	if sc, found := docker.Section.Get(); found {
		app.RootCmd.AddCommand(docker.NewCommand(func() (docker.SectionConfig, func(string) string) { return sc, cfg.ResolvePath }))
	}

	// The standard set: every PocketOne app's extensions (settings, tokens with its OAuth server, remotes, mcp, pages,
	// storage (s3-fallback), s3redirect, litestream, bulkmail, deploy, wasm, uicache). The flags below reconfigure members; extras are added after them.
	set := standard.New()
	set.Providers = standard.ConfiguredProviders() // pocketone.yaml's providers: section
	set.Add(vacuum.New())                          // compacts the app's databases on the `vacuum` section's schedule
	set.Add(mailtrap.New())                        // dev mode with SMTP off: mail goes to the inbox at http://127.0.0.1:8025, never sendmail
	desk := desktop.New()
	desk.Dir = appDir
	set.Add(desk) // `pocketone desktop build`: this folder's app as a native desktop app
	// `mothership: { serve: true }`: this app is a fleet's control plane (edges and instances collections, and the
	// instance.watch/v1 stream edges follow); off otherwise
	if m, _ := mothership.Section.Get(); m.Serve {
		set.Add(mothership.NewSchema(), mothership.NewServer())
	}

	// ---------------------------------------------------------------
	// Flags: each lives on the commands that read it (flags.go). The app flags go on every command that opens this
	// app (pocketone.yaml's app section is their defaults), the serve flags on serve (the server section and the
	// extensions' own sections are theirs). Only --config and --env-file are on every command.
	// ---------------------------------------------------------------

	appFlags := pflag.NewFlagSet("app", pflag.ContinueOnError)
	serveFlags := pflag.NewFlagSet("serve", pflag.ContinueOnError)
	moveCoreFlags(app.RootCmd, appFlags) // --dir, --dev, --encryptionEnv, --queryTimeout
	srv, _ := config.Server.Get()

	var hooksDir string
	appFlags.StringVar(
		&hooksDir,
		"hooksDir",
		appCfg.JS.HooksDir,
		"the directory with the JS app hooks",
	)

	var hooksWatch bool
	serveFlags.BoolVar(
		&hooksWatch,
		"hooksWatch",
		or(srv.HooksWatch, true),
		"auto restart the app on pb_hooks file change; it has no effect on Windows",
	)

	var jsEngine string
	appFlags.StringVar(
		&jsEngine,
		"jsvm",
		appCfg.JSEngine,
		"the JS engine: quickjs (PocketOne's) or goja (PocketBase's own, for pure PocketBase compatibility)",
	)

	var hooksPool int
	appFlags.IntVar(
		&hooksPool,
		"hooksPool",
		appCfg.JS.HooksPoolSize,
		"only with --jsvm goja: the JS runtimes kept ready for hooks",
	)

	var migrationsDir string
	appFlags.StringVar(
		&migrationsDir,
		"migrationsDir",
		appCfg.JS.MigrationsDir,
		"the directory with the user defined migrations",
	)

	var automigrate bool
	serveFlags.BoolVar(
		&automigrate,
		"automigrate",
		or(srv.Automigrate, true),
		"enable/disable auto migrations",
	)

	var publicDir string
	serveFlags.StringVar(
		&publicDir,
		"publicDir",
		orStr(cfg.ResolvePath(srv.PublicDir), defaultPublicDir(appDir)),
		"the directory to serve static files",
	)

	var indexFallback bool
	serveFlags.BoolVar(
		&indexFallback,
		"indexFallback",
		or(srv.IndexFallback, true),
		"fallback the request to index.html on missing static path, e.g. when pretty urls are used with SPA",
	)

	var pagesDir string
	serveFlags.StringVar(
		&pagesDir,
		"pagesDir",
		cfg.ResolvePath(srv.PagesDir),
		"the directory with the app's pages (default pb_pages next to pb_data); served when it exists",
	)

	// pocketone.yaml's s3redirect section sets the defaults for --s3Redirect and --s3RedirectTTL
	s3Cfg, _ := s3redirect.Section.Get()
	var s3Redirect bool
	serveFlags.BoolVar(
		&s3Redirect,
		"s3Redirect",
		or(s3Cfg.Enabled, true),
		"answer file downloads with a short-lived signed redirect to the bucket when S3 file storage is on",
	)

	var s3RedirectTTL time.Duration
	serveFlags.DurationVar(
		&s3RedirectTTL,
		"s3RedirectTTL",
		orDur(s3Cfg.TTL, s3redirect.DefaultTTL),
		"how long each signed file download URL stays valid",
	)

	// pocketone.yaml's litestream section sets the defaults for --litestream and --litestreamRetention, and the snapshot interval
	litestreamCfg, _ := litestream.Section.Get()
	var litestreamEnabled bool
	serveFlags.BoolVar(
		&litestreamEnabled,
		"litestream",
		or(litestreamCfg.Enabled, true),
		"point-in-time restore: replicate data.db into pb_data/litestream/ while serving",
	)

	var litestreamRetention time.Duration
	serveFlags.DurationVar(
		&litestreamRetention,
		"litestreamRetention",
		orDur(litestreamCfg.Retention, litestream.DefaultRetention),
		"how far back a point-in-time restore can go",
	)

	// pocketone.yaml's autotls section sets the defaults for the --autotls* flags (and the certificate storage)
	tlsCfg, _ := autotls.Section.Get()
	tlsDNS := autotls.DNSConfig{APITokenEnv: "CF_API_TOKEN"}
	if tlsCfg.DNS != nil {
		tlsDNS = *tlsCfg.DNS
	}
	var autoTLS bool
	serveFlags.BoolVar(
		&autoTLS,
		"autotls",
		tlsCfg.Auto,
		"HTTPS certificates through CertMagic instead of the built-in autocert (with serve <domain> or --https):\nother CAs, extra domains, wildcards through DNS-01",
	)

	var autoTLSEmail string
	serveFlags.StringVar(
		&autoTLSEmail,
		"autotlsEmail",
		tlsCfg.Email,
		"ACME account email for --autotls (expiry notices from the CA)",
	)

	var autoTLSCA string
	serveFlags.StringVar(
		&autoTLSCA,
		"autotlsCA",
		tlsCfg.CA,
		"certificate authority for --autotls: letsencrypt (default), letsencrypt-staging, zerossl, or an ACME directory URL",
	)

	var autoTLSDomains []string
	serveFlags.StringSliceVar(
		&autoTLSDomains,
		"autotlsDomains",
		tlsCfg.Domains,
		"extra domains for --autotls, obtained at start (comma separated; wildcards like *.example.com need --autotlsDNS)",
	)

	var autoTLSDNS string
	serveFlags.StringVar(
		&autoTLSDNS,
		"autotlsDNS",
		tlsDNS.Provider,
		"DNS provider for DNS-01 challenges with --autotls (supported: "+strings.Join(autotls.SupportedDNSProviders, ", ")+")",
	)

	var autoTLSDNSTokenEnv string
	serveFlags.StringVar(
		&autoTLSDNSTokenEnv,
		"autotlsDNSTokenEnv",
		orStr(tlsDNS.APITokenEnv, "CF_API_TOKEN"),
		"environment variable holding the DNS provider's API token for --autotlsDNS",
	)

	parseEarly(os.Args[1:], appFlags, serveFlags) // the extensions below are built from these, before cobra runs

	autoTLSConfig := autotls.Config{Auto: autoTLS, Email: autoTLSEmail, CA: autoTLSCA, Domains: autoTLSDomains,
		Storage: cfg.ResolvePath(tlsCfg.Storage)}
	if autoTLSDNS != "" {
		autoTLSConfig.DNS = &autotls.DNSConfig{Provider: autoTLSDNS, APITokenEnv: autoTLSDNSTokenEnv}
		if autoTLSDNS == tlsDNS.Provider {
			autoTLSConfig.DNS.APIToken = tlsDNS.APIToken // api_token: $VAR, from the .env (never in the process environment)
		}
	}
	// Auto TLS: off unless --autotls; then CertMagic serves the HTTPS certificates of `serve <domain>`
	if autoTLS {
		set.Add(autotls.NewApp(autoTLSConfig))
	}

	// members configured from the flags above
	set.Pages = pages.New(pages.Config{Dir: pagesDir}) // serves pb_pages when the folder exists
	// S3 redirects: with S3 file storage on, downloads redirect to a signed bucket URL after the access check
	// the flags win over `enabled` in pocketone.yaml
	set.Switches = func(name string) extkit.Config {
		switch name {
		case s3redirect.Name:
			return extkit.Config{{"enabled": s3Redirect}}
		case litestream.Name:
			return extkit.Config{{"enabled": litestreamEnabled}}
		}
		return standard.ConfiguredSwitches(name)
	}
	set.S3Redirect = s3redirect.New(s3redirect.Config{Enabled: &s3Redirect, TTL: s3RedirectTTL})
	// point-in-time restore: on by default (--litestream=false turns it off); history in pb_data/litestream/, restore from
	// Backups → Point-in-time restore or `pocketone litestream restore`
	set.Litestream = litestream.New(litestream.Config{Enabled: &litestreamEnabled, Retention: litestreamRetention, SnapshotInterval: litestreamCfg.SnapshotInterval})

	// ---------------------------------------------------------------
	// Extensions and hooks:
	// ---------------------------------------------------------------

	// the standard set, then pb_hooks and pb_migrations through the JS engine, then the contracts sealed
	jsCfg := appCfg.JS // js_limits and the rest of the app section, then the flags
	jsCfg.MigrationsDir = migrationsDir
	jsCfg.HooksDir = hooksDir
	jsCfg.HooksWatch = hooksWatch
	jsCfg.HooksPoolSize = hooksPool
	if err := registerSet(app, set, jsEngine, jsCfg); err != nil {
		log.Fatal(err)
	}

	// migrate command (with js templates)
	migratecmd.MustRegister(app, app.RootCmd, migratecmd.Config{
		TemplateLang: migratecmd.TemplateLangJS,
		Automigrate:  automigrate,
		Dir:          migrationsDir,
	})

	// upgrade command: latest PocketOne release from GitHub (pocketonehq/pocketone); keeps the old executable as
	// pocketone-<version>. Custom builds that publish their own releases set Owner/Repo/ArchivePrefix here.
	upgrade.MustRegister(app, app.RootCmd, o.Upgrade)

	// static route to serves files from the provided public dir
	// (if publicDir exists and the route path is not already defined)
	app.OnServe().Bind(&hook.Handler[*core.ServeEvent]{
		Func: func(e *core.ServeEvent) error {
			// name the server that answers (a host or proxy in front passes it through)
			e.Router.BindFunc(func(re *core.RequestEvent) error {
				re.Response.Header().Set("X-Powered-By", PoweredBy)
				return re.Next()
			})
			if !e.Router.HasRoute(http.MethodGet, "/{path...}") {
				e.Router.GET("/{path...}", apis.Static(os.DirFS(publicDir), indexFallback))
			}

			return e.Next()
		},
		Priority: 999, // execute as latest as possible to allow users to provide their own route
	})

	// system commands (what app.Start registers), with the server section as the serve command's defaults
	serveCmd := cmd.NewServeCommand(app, true)
	for flag, v := range map[string]string{"http": srv.HTTP, "https": srv.HTTPS, "origins": strings.Join(srv.Origins, ",")} {
		if v != "" {
			if err := serveCmd.PersistentFlags().Set(flag, v); err != nil {
				log.Fatalf("server.%s: %v", flag, err)
			}
		}
	}
	app.RootCmd.AddCommand(cmd.NewSuperuserCommand(app), serveCmd)
	attachFlags(app.RootCmd, appFlags, serveFlags)
	// the build's own commands, listed in help beside PocketOne's (ownCommand above runs them)
	for _, c := range o.Commands {
		for _, have := range app.RootCmd.Commands() {
			if have.Name() == c.Name() {
				app.RootCmd.RemoveCommand(have)
			}
		}
		app.RootCmd.AddCommand(c)
	}
	run := app.Execute
	if c, _, err := app.RootCmd.Find(os.Args[1:]); err == nil {
		if clicmdv1.IsClient(c) {
			run = app.RootCmd.Execute // it works over HTTP, and opens the app only when it's the one to serve it
		}
		if appDir != "" && opensApp(firstArg(os.Args[1:]), c.Flags().Lookup("remote") != nil, os.Args[1:]) {
			fmt.Fprintf(os.Stderr, "→ the app in %s\n", appDir)
		}
	}
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// ownCommand is the command of cmds that args name (by name or alias), or nil.
func ownCommand(cmds []*cobra.Command, args []string) *cobra.Command {
	name := firstArg(args)
	for _, c := range cmds {
		if c.Name() == name || c.HasAlias(name) {
			return c
		}
	}
	return nil
}

// versionRequested reports whether args ask the root for its version (--version or -v, with no command named), which
// cobra would answer only after the config is loaded and the app built.
func versionRequested(args []string) bool {
	if firstArg(args) != "" {
		return false
	}
	for _, a := range args {
		if a == "--" {
			return false
		}
		if a == "--version" || a == "-v" {
			return true
		}
	}
	return false
}

// firstArg is the first argument that isn't a flag (the command name), or "".
func firstArg(args []string) string {
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--config" || a == "--env-file":
			i++ // its value
		case len(a) > 0 && a[0] == '-':
		default:
			return a
		}
	}
	return ""
}

func or(v *bool, def bool) bool {
	if v != nil {
		return *v
	}
	return def
}

func orStr(v, def string) string {
	if v != "" {
		return v
	}
	return def
}

// the default pb_public dir location is relative to the executable, or in appDir when that's set
func defaultPublicDir(appDir string) string {
	if appDir != "" {
		return filepath.Join(appDir, "pb_public")
	}
	if osutils.IsProbablyGoRun() {
		return "./pb_public"
	}

	return filepath.Join(os.Args[0], "../pb_public")
}

func orDur(v, def time.Duration) time.Duration {
	if v > 0 {
		return v
	}
	return def
}
