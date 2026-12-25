module pocketone.dev/ext/deploy

go 1.27

require (
	ganigeorgiev.com/pocketbase/pocketbase v0.0.0-00010101000000-000000000000
	github.com/fsnotify/fsnotify v1.10.1
	github.com/spf13/cobra v1.10.2
	golang.org/x/term v0.49.0
	pocketone.dev/ext/api-tokens v0.0.0-00010101000000-000000000000
	pocketone.dev/ext/contracts v0.0.0-00010101000000-000000000000
	pocketone.dev/ext/devusers v0.0.0-00010101000000-000000000000
	pocketone.dev/ext/extkit v0.0.0-00010101000000-000000000000
	pocketone.dev/ext/jsvm v0.0.0-00010101000000-000000000000
	pocketone.dev/ext/kv v0.0.0-00010101000000-000000000000
	pocketone.dev/ext/oauth-server v0.0.0-00010101000000-000000000000
	pocketone.dev/ext/pocker v0.0.0-00010101000000-000000000000
	pocketone.dev/ext/remotes v0.0.0-00010101000000-000000000000
)

require (
	ganigeorgiev.com/fexpr v0.7.0 // indirect
	ganigeorgiev.com/pocketbase/dbx v1.14.0 // indirect
	ganigeorgiev.com/pocketbase/ozzo-validation/v4 v4.4.1 // indirect
	github.com/andybalholm/brotli v1.3.0 // indirect
	github.com/asaskevich/govalidator v0.0.0-20230301143203-a9d515a09cc2 // indirect
	github.com/coder/websocket v1.8.15 // indirect
	github.com/disintegration/imaging v1.6.2 // indirect
	github.com/domodwyer/mailyak/v3 v3.6.2 // indirect
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/evanw/esbuild v0.28.2 // indirect
	github.com/fatih/color v1.19.0 // indirect
	github.com/gabriel-vasile/mimetype v1.4.16 // indirect
	github.com/golang-jwt/jwt/v5 v5.3.1 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/mattn/go-colorable v0.1.16 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/spf13/cast v1.10.0 // indirect
	github.com/spf13/pflag v1.1.0 // indirect
	golang.org/x/crypto v0.62.0 // indirect
	golang.org/x/image v0.49.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/oauth2 v0.38.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
	modernc.org/sqlite v1.64.0 // indirect
	pocketone.dev/ext/config v0.0.0-00010101000000-000000000000 // indirect
	pocketone.dev/ext/multisite v0.0.0-00010101000000-000000000000 // indirect
	pocketone.dev/ext/sandbox v0.0.0-00010101000000-000000000000 // indirect
	pocketone.dev/quickjs v0.1.0 // indirect
	pocketone.dev/wazero v0.1.3 // indirect
)

replace ganigeorgiev.com/pocketbase/pocketbase => ../..

replace pocketone.dev/ext/devusers => ../devusers

replace pocketone.dev/ext/pocker => ../pocker

replace pocketone.dev/ext/sandbox => ../sandbox

replace pocketone.dev/ext/api-tokens => ../api-tokens

replace pocketone.dev/ext/remotes => ../remotes

replace pocketone.dev/ext/edge => ../edge

replace pocketone.dev/ext/multisite => ../multisite

replace pocketone.dev/ext/extkit => ../extkit

replace pocketone.dev/ext/config => ../config

replace pocketone.dev/ext/contracts => ../contracts

replace pocketone.dev/ext/mailtrap => ../mailtrap

replace pocketone.dev/ext/autotls => ../autotls

replace pocketone.dev/ext/upgrade => ../upgrade

replace pocketone.dev/ext/docker => ../docker

replace pocketone.dev/ext/mcp => ../mcp

replace pocketone.dev/ext/firewall => ../firewall

replace pocketone.dev/ext/servertiming => ../servertiming

replace pocketone.dev/ext/bundle => ../bundle

replace pocketone.dev/ext/bulkmail => ../bulkmail

replace pocketone.dev/ext/mailrelay => ../mailrelay

replace pocketone.dev/ext/s3-fallback => ../s3-fallback

replace pocketone.dev/ext/litestream => ../litestream

replace pocketone.dev/ext/pages => ../pages

replace pocketone.dev/ext/stats => ../stats

replace pocketone.dev/ext/s3redirect => ../s3redirect

replace pocketone.dev/ext/mothership => ../mothership

replace pocketone.dev/ext/jsvm => ../jsvm

replace pocketone.dev/ext/templates => ../templates

replace pocketone.dev/ext/ses => ../ses

replace pocketone.dev/ext/oauth-server => ../oauth-server

replace pocketone.dev/ext/settings => ../settings

replace pocketone.dev/ext/kv => ../kv

replace pocketone.dev/ext/superdash => ../superdash
