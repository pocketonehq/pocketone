module pocketone.dev/ext/s3-fallback

go 1.27

require (
	ganigeorgiev.com/pocketbase/pocketbase v0.0.0-00010101000000-000000000000
	pocketone.dev/ext/contracts v0.0.0-00010101000000-000000000000
	pocketone.dev/ext/extkit v0.0.0-00010101000000-000000000000
	pocketone.dev/ext/pocker v0.0.0-00010101000000-000000000000
	pocketone.dev/ext/s3redirect v0.0.0-00010101000000-000000000000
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
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/gabriel-vasile/mimetype v1.4.16 // indirect
	github.com/golang-jwt/jwt/v5 v5.3.1 // indirect
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/johannesboyne/gofakes3 v1.2.0 // indirect
	github.com/mattn/go-colorable v0.1.16 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/rogpeppe/go-internal v1.10.0 // indirect
	github.com/ryszard/goskiplist v0.0.0-20150312221310-2dfbae5fcf46 // indirect
	github.com/spf13/cast v1.10.0 // indirect
	github.com/spf13/cobra v1.10.2 // indirect
	github.com/spf13/pflag v1.1.0 // indirect
	github.com/stretchr/testify v1.9.0 // indirect
	go.shabbyrobe.org/gocovmerge v0.0.0-20230507111327-fa4f82cfbf4d // indirect
	golang.org/x/crypto v0.62.0 // indirect
	golang.org/x/image v0.49.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/oauth2 v0.38.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/tools v0.53.0 // indirect
	google.golang.org/appengine v1.6.7 // indirect
	gopkg.in/check.v1 v1.0.0-20201130134442-10cb98267c6c // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
	modernc.org/sqlite v1.64.0 // indirect
	pocketone.dev/ext/config v0.0.0-00010101000000-000000000000 // indirect
	pocketone.dev/ext/jsvm v0.0.0-00010101000000-000000000000 // indirect
	pocketone.dev/ext/multisite v0.0.0-00010101000000-000000000000 // indirect
	pocketone.dev/ext/sandbox v0.0.0-00010101000000-000000000000 // indirect
	pocketone.dev/quickjs v0.1.0 // indirect
	pocketone.dev/wazero v0.1.2 // indirect
)

replace ganigeorgiev.com/pocketbase/pocketbase => ../..

replace (
	pocketone.dev/ext/pocker => ../pocker
	pocketone.dev/ext/s3redirect => ../s3redirect
	pocketone.dev/ext/sandbox => ../sandbox
)

replace pocketone.dev/ext/devusers => ../devusers

replace pocketone.dev/ext/edge => ../edge

replace pocketone.dev/ext/multisite => ../multisite

replace pocketone.dev/ext/extkit => ../extkit

replace pocketone.dev/ext/config => ../config

replace pocketone.dev/ext/contracts => ../contracts

replace pocketone.dev/ext/jsvm => ../jsvm
