module pocketone.dev/ext/litestream

go 1.27

require (
	ganigeorgiev.com/pocketbase/dbx v1.14.0
	ganigeorgiev.com/pocketbase/pocketbase v0.0.0-00010101000000-000000000000
	github.com/benbjohnson/litestream v0.5.18
	github.com/spf13/cobra v1.10.2
	github.com/superfly/ltx v0.5.2
	golang.org/x/sys v0.51.0
	gopkg.in/yaml.v3 v3.0.1
	modernc.org/sqlite v1.64.0
	pocketone.dev/ext/contracts v0.0.0-00010101000000-000000000000
	pocketone.dev/ext/devusers v0.0.0-00010101000000-000000000000
	pocketone.dev/ext/extkit v0.0.0-00010101000000-000000000000
	pocketone.dev/ext/pocker v0.0.0-00010101000000-000000000000
	pocketone.dev/ext/settings v0.0.0-00010101000000-000000000000
	pocketone.dev/ext/superdash v0.0.0-00010101000000-000000000000
)

require (
	ganigeorgiev.com/fexpr v0.7.0 // indirect
	ganigeorgiev.com/pocketbase/ozzo-validation/v4 v4.4.1 // indirect
	github.com/andybalholm/brotli v1.3.0 // indirect
	github.com/asaskevich/govalidator v0.0.0-20230301143203-a9d515a09cc2 // indirect
	github.com/beorn7/perks v1.0.1 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/coder/websocket v1.8.15 // indirect
	github.com/disintegration/imaging v1.6.2 // indirect
	github.com/domodwyer/mailyak/v3 v3.6.2 // indirect
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/evanw/esbuild v0.28.2 // indirect
	github.com/fatih/color v1.19.0 // indirect
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/gabriel-vasile/mimetype v1.4.16 // indirect
	github.com/golang-jwt/jwt/v5 v5.3.1 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/hablullah/go-hijri v1.0.2 // indirect
	github.com/hablullah/go-juliandays v1.0.0 // indirect
	github.com/hashicorp/golang-lru/v2 v2.0.7 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/jalaali/go-jalaali v0.0.0-20210801064154-80525e88d958 // indirect
	github.com/lmittmann/tint v1.1.3 // indirect
	github.com/magefile/mage v1.14.0 // indirect
	github.com/markusmobius/go-dateparser v1.2.4 // indirect
	github.com/mattn/go-colorable v0.1.16 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/matttproud/golang_protobuf_extensions/v2 v2.0.0 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/pierrec/lz4/v4 v4.1.23 // indirect
	github.com/prometheus/client_golang v1.17.0 // indirect
	github.com/prometheus/client_model v0.6.2 // indirect
	github.com/prometheus/common v0.45.0 // indirect
	github.com/prometheus/procfs v0.12.0 // indirect
	github.com/psanford/sqlite3vfs v0.0.0-20260519004904-f9180fa2acc9 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/spf13/cast v1.10.0 // indirect
	github.com/spf13/pflag v1.1.0 // indirect
	github.com/tetratelabs/wazero v1.12.0 // indirect
	github.com/wasilibs/go-re2 v1.3.0 // indirect
	github.com/yuin/goldmark v1.8.7 // indirect
	golang.org/x/crypto v0.62.0 // indirect
	golang.org/x/image v0.49.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/oauth2 v0.38.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	google.golang.org/protobuf v1.36.11 // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
	pocketone.dev/ext/config v0.0.0-00010101000000-000000000000 // indirect
	pocketone.dev/ext/jsvm v0.0.0-00010101000000-000000000000 // indirect
	pocketone.dev/ext/kv v0.0.0-00010101000000-000000000000 // indirect
	pocketone.dev/ext/multisite v0.0.0-00010101000000-000000000000 // indirect
	pocketone.dev/ext/pages v0.0.0-00010101000000-000000000000 // indirect
	pocketone.dev/ext/sandbox v0.0.0-00010101000000-000000000000 // indirect
	pocketone.dev/quickjs v0.1.0 // indirect
	pocketone.dev/wazero v0.1.3 // indirect
)

replace ganigeorgiev.com/pocketbase/pocketbase => ../..

replace pocketone.dev/ext/devusers => ../devusers

replace pocketone.dev/ext/edge => ../edge

replace pocketone.dev/ext/multisite => ../multisite

replace pocketone.dev/ext/extkit => ../extkit

replace pocketone.dev/ext/config => ../config

replace pocketone.dev/ext/contracts => ../contracts

replace pocketone.dev/ext/jsvm => ../jsvm

replace pocketone.dev/ext/access => ../access

replace pocketone.dev/ext/pocker => ../pocker

replace pocketone.dev/ext/sandbox => ../sandbox

replace pocketone.dev/ext/bulkmail => ../bulkmail

replace pocketone.dev/ext/deploy => ../deploy

replace pocketone.dev/ext/mcp => ../mcp

replace pocketone.dev/ext/pages => ../pages

replace pocketone.dev/ext/remotes => ../remotes

replace pocketone.dev/ext/s3-fallback => ../s3-fallback

replace pocketone.dev/ext/s3redirect => ../s3redirect

replace pocketone.dev/ext/api-tokens => ../api-tokens

replace pocketone.dev/ext/settings => ../settings

replace pocketone.dev/ext/standard => ../standard

replace pocketone.dev/ext/templates => ../templates

replace pocketone.dev/ext/cache => ../cache

replace pocketone.dev/ext/llm => ../llm

replace pocketone.dev/ext/uicache => ../uicache

replace pocketone.dev/ext/llm-chat => ../llm-chat

replace pocketone.dev/ext/kv => ../kv

replace pocketone.dev/ext/llm-search => ../llm-search

replace pocketone.dev/ext/llms-txt => ../llms-txt

replace pocketone.dev/ext/api-url => ../api-url

replace pocketone.dev/ext/robots-txt => ../robots-txt

replace pocketone.dev/ext/sitemap-xml => ../sitemap-xml

replace pocketone.dev/ext/ses => ../ses

replace pocketone.dev/ext/oauth-server => ../oauth-server

replace pocketone.dev/ext/superdash => ../superdash
