package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"pocketone.dev/ext/config"
	"pocketone.dev/ext/multisite"
	"pocketone.dev/ext/pocker"
	"pocketone.dev/ext/sessions"
	"pocketone.dev/ext/standard"
)

func main() {
	cfg, err := config.Load(config.FromArgs(os.Args[1:]))
	if err != nil {
		log.Fatal(err)
	}
	set := standard.New().Add(sessions.New(sessions.Config{}))
	set.Providers = standard.ConfiguredProviders()
	if len(os.Args) > 1 && os.Args[1] == "serve" {
		h, err := multisite.FromConfig(multisite.Options{Resolve: cfg.ResolvePath, Logger: slog.Default(), Choices: set.Providers, Extensions: []multisite.Extension{&pocker.Provider{Resolve: cfg.ResolvePath, Standard: set}}})
		if err == nil {
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			if err = h.Run(ctx); err != nil {
				log.Fatal(err)
			}
			return
		}
		if !errors.Is(err, multisite.ErrNoProvider) {
			log.Fatal(err)
		}
	}
	opt, err := standard.AppFromConfig(cfg)
	if err != nil {
		log.Fatal(err)
	}
	app := set.NewApp(opt.PocketBase, opt.JS)
	if err = app.Start(); err != nil {
		log.Fatal(err)
	}
}
