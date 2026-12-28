package check

import (
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Check ids, also the guide's anchors.
const (
	IDSyntaxError   = "syntax-error"
	IDHooks022      = "hooks-0.22-api"
	IDPocketPages09 = "pocketpages-0.9"
	IDPocketPages0x = "pocketpages-0.x"
	IDSandboxAPI    = "sandbox-api"
	IDSandboxPath   = "sandbox-path"
	IDRootCmd       = "root-cmd"
	IDInstallerFunc = "installer-func"
	IDEgressPrivate = "egress-private"
	IDJSON1MB       = "json-1mb"
	IDAuthHeader042 = "auth-header-0.42"
	IDOutgoingCalls = "outgoing-calls"
)

// --- hooks-0.22-api: the PocketBase 0.22 hooks API, rewritten in 0.23 ---

var (
	// app hooks 0.23 renamed, and record/model hooks with Before/After in the name (0.23's are onRecordCreate,
	// onRecordAfterCreateSuccess, onRecordAfterCreateError, ...).
	oldHookRe = regexp.MustCompile(`(?:^|[^.\w$])(onAfterBootstrap|onBeforeBootstrap|onBeforeServe|onAfterApiError|onBeforeApiError|on[A-Z]\w*Before[A-Z]\w*|on[A-Z]\w*After[A-Z]\w*)\s*\(`)
	daoRe     = regexp.MustCompile(`\$app\s*\.\s*dao\s*\(|(?:^|[^.\w$])new\s+Dao\s*\(`)
	migrateRe = regexp.MustCompile(`(?:^|[^.\w$])migrate\s*\(\s*(?:\(\s*db\s*\)\s*=>|function\s*\w*\s*\(\s*db\s*\))`)
	echoRe    = regexp.MustCompile(`\(\s*next\s*\)\s*=>\s*\(?\s*c\s*\)?\s*=>|(?:^|[^.\w$])c\s*\.\s*(request\s*\(\s*\)|json\s*\(|file\s*\(|string\s*\(|html\s*\(|pathParam\s*\(|queryParam\s*\(|bind\s*\(|get\s*\(\s*["'](?:authRecord|admin)["'])`)
)

const hooksFix = "Rewrite it for the hooks API of PocketBase 0.23 and later: hooks get an event and call e.next(), " +
	"$app has the finders ($app.findRecordById, ...), migrations are migrate((app) => {...}), and routes are " +
	"routerAdd(method, path, (e) => e.json(...))."

func hooks022(files []file) []Finding {
	var out []Finding
	out = append(out, matches(files, oldHookRe, func(_ file, m []string) Finding {
		name := m[1]
		if strings.HasSuffix(name, "Success") || strings.HasSuffix(name, "Error") && !strings.HasSuffix(name, "ApiError") {
			return Finding{} // a 0.23 hook (onRecordAfterCreateSuccess)
		}
		return Finding{ID: IDHooks022, Severity: Blocks,
			What:        name + " is a PocketBase 0.22 hook. PocketBase 0.23 and later don't have it, so the app won't start.",
			Fix:         hooksFix,
			StartErrors: []string{"'" + name + "' is not defined"}}
	})...)
	out = append(out, matches(files, daoRe, func(_ file, m []string) Finding {
		return Finding{ID: IDHooks022, Severity: Blocks,
			What:        "$app.dao() and Dao are the PocketBase 0.22 data API. PocketBase 0.23 removed them.",
			Fix:         hooksFix,
			StartErrors: []string{"'Dao' is not defined", "dao"}}
	})...)
	out = append(out, matches(files, migrateRe, func(_ file, m []string) Finding {
		return Finding{ID: IDHooks022, Severity: Blocks,
			What: "migrate((db) => ...) is a PocketBase 0.22 migration. Since 0.23 a migration gets the app, not a db.",
			Fix:  hooksFix}
	})...)
	out = append(out, matches(files, echoRe, func(_ file, m []string) Finding {
		return Finding{ID: IDHooks022, Severity: Blocks,
			What: "This route or middleware uses the PocketBase 0.22 (echo) context: (next) => (c) => ..., c.json(), " +
				"c.request() and the like. Since 0.23 a handler gets one event: (e) => e.json(...).",
			Fix: hooksFix}
	})...)
	return dropEmpty(out)
}

func dropEmpty(in []Finding) []Finding {
	out := in[:0]
	for _, f := range in {
		if f.ID != "" {
			out = append(out, f)
		}
	}
	return out
}

// --- pocketpages-0.9 and pocketpages-0.x: the retired PocketPages npm package ---

var (
	ppBootRe = regexp.MustCompile(`require\s*\(\s*["'` + "`" + `]pocketpages/dist/hooks\.pb(?:\.js)?["'` + "`" + `]\s*\)`)
	ppReqRe  = regexp.MustCompile(`require\s*\(\s*["'` + "`" + `]pocketpages["'` + "`" + `]\s*\)`)
)

const (
	ppFix = "Upgrade PocketPages to 0.10 or later (0.10 to 0.22 run on PocketOne), or move the site to " +
		"PocketOne's built-in Pages."
	pp0xWhat = "PocketPages 0.x is retired, and Pages, built into PocketOne, replaces it. 0.10 to 0.22 still run on " +
		"PocketOne, but get no more fixes."
	pp0xFix = "Move the site to Pages. Moving from PocketPages 0.x covers every version from 0.0 to 0.22."
)

// pocketPages reports PocketPages 0.9 and older (pocketpages-0.9, blocks: they don't start on PocketBase 0.23) and any
// newer 0.x (pocketpages-0.x, check: it runs, but it's retired). The version comes from node_modules, else from
// package.json; with neither, a require('pocketpages') in the code still counts as 0.x.
func pocketPages(dir string, files []file) ([]Finding, error) {
	out := literals(files, ppBootRe, func(_ file, _ []string) Finding {
		return Finding{ID: IDPocketPages09, Severity: Blocks,
			What:        "This loads PocketPages 0.9 or older (pocketpages/dist/hooks.pb), written for PocketBase 0.22. It doesn't start on PocketBase 0.23 or later.",
			Fix:         ppFix,
			StartErrors: []string{"'onAfterBootstrap' is not defined", "pocketpages/dist/hooks.pb"}}
	})
	blocked := len(out) > 0
	found := false
	for _, base := range []string{"node_modules", "pb_hooks/node_modules"} {
		rel := base + "/pocketpages/package.json"
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		var pkg struct {
			Version string `json:"version"`
		}
		if json.Unmarshal(b, &pkg) != nil {
			continue
		}
		found = true
		v := parseVersion(pkg.Version)
		switch {
		case v.known && v.below(0, 10):
			blocked = true
			out = append(out, Finding{ID: IDPocketPages09, Severity: Blocks, File: rel,
				What:        fmt.Sprintf("PocketPages %s is installed. PocketPages 0.9 and older were written for PocketBase 0.22 and don't start on 0.23 or later.", pkg.Version),
				Fix:         ppFix,
				StartErrors: []string{"'onAfterBootstrap' is not defined"}})
		case !v.known || v.below(1, 0):
			out = append(out, Finding{ID: IDPocketPages0x, Severity: Check, File: rel,
				What: fmt.Sprintf("PocketPages %s is installed. ", pkg.Version) + pp0xWhat, Fix: pp0xFix})
		}
	}
	if found || blocked {
		return out, nil
	}
	b, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	var pkg struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if err == nil && json.Unmarshal(b, &pkg) == nil {
		spec, ok := pkg.Dependencies["pocketpages"]
		if !ok {
			spec, ok = pkg.DevDependencies["pocketpages"]
		}
		if ok {
			return append(out, Finding{ID: IDPocketPages0x, Severity: Check, File: "package.json",
				What: fmt.Sprintf("package.json asks for PocketPages %s. ", spec) + pp0xWhat, Fix: pp0xFix}), nil
		}
	}
	for _, f := range literals(files, ppReqRe, func(_ file, _ []string) Finding {
		return Finding{ID: IDPocketPages0x, Severity: Check, What: "This loads the PocketPages npm package. " + pp0xWhat, Fix: pp0xFix}
	}) {
		return append(out, f), nil // one is enough
	}
	return out, nil
}

// --- sandbox-api: calls the sandbox turns off on a shared host ---

var sandboxAPIRe = regexp.MustCompile(`\$os\s*\.\s*(exec|cmd|exit)\s*\(|\$filesystem\s*\.\s*(local)\b`)

func sandboxAPI(files []file) []Finding {
	return matches(files, sandboxAPIRe, func(_ file, m []string) Finding {
		call := "$os." + m[1]
		if m[2] != "" {
			call = "$filesystem.local"
		}
		return Finding{ID: IDSandboxAPI, Severity: Blocks,
			What: call + " is turned off on hosts that run many apps side by side (PocketOne's isolates mode, which " +
				"PocketHost's regions use). The call fails every time.",
			Fix: "Move that work out of the app: a separate service the app calls over HTTP, or a webhook."}
	})
}

// --- sandbox-path: absolute paths outside the app's folder ---

var absPathRe = regexp.MustCompile(`["'` + "`" + `](/(?:pb_data|pb_hooks|pb_public|pb_migrations|pb|tmp|home|root|etc|var|usr|mnt|app|srv|opt|data)(?:/[^"'` + "`" + `\s]*)?)["'` + "`" + `]`)

func sandboxPath(files []file) []Finding {
	return literalsWhere(files, absPathRe, startsPath, func(_ file, m []string) Finding {
		return Finding{ID: IDSandboxPath, Severity: Check,
			What: "The absolute path " + m[1] + " may be outside the app's folder. On a shared host the app reads " +
				"and writes only inside its own folder.",
			Fix: "Build paths from __hooks or $app.dataDir() instead of a fixed path."}
	})
}

// startsPath reports whether the string at start begins a path, rather than being added to one: in
// __hooks + "/data/x.json" it's the end of a path inside the app's folder.
func startsPath(f file, start, _ int) bool {
	before := strings.TrimRight(f.code[:start], " \t\r\n")
	return !strings.HasSuffix(before, "+") && !strings.HasSuffix(before, "+=")
}

// --- egress-private: requests the egress policy refuses ---

var (
	httpSendRe = regexp.MustCompile(`\$http\s*\.\s*send\s*\(`)
	urlLitRe   = regexp.MustCompile(`["'` + "`" + `](https?://[^"'` + "`" + `\s]+)["'` + "`" + `]`)
)

func egressPrivate(files []file) []Finding {
	var sends []file
	for _, f := range files {
		if httpSendRe.MatchString(f.code) {
			sends = append(sends, f)
		}
	}
	return dropEmpty(literals(sends, urlLitRe, func(_ file, m []string) Finding {
		u, err := url.Parse(m[1])
		if err != nil || strings.Contains(m[1], "${") {
			return Finding{}
		}
		host, port := u.Hostname(), u.Port()
		if port == "" {
			port = map[string]string{"http": "80", "https": "443"}[u.Scheme]
		}
		loop := host == "localhost" || strings.HasSuffix(host, ".localhost")
		ip := net.ParseIP(host)
		if ip != nil && (ip.IsLoopback() || ip.IsUnspecified()) {
			loop = true
		}
		switch {
		case loop && port == "8090":
			return Finding{} // the app's own API: served in-process
		case loop:
			return Finding{ID: IDEgressPrivate, Severity: Blocks,
				What: u.Host + " is on this machine. On a shared host the app can't reach other services on the machine; only its own API on port 8090 works.",
				Fix:  "Call that service at a public address."}
		case ip != nil && (ip.IsPrivate() || ip.IsLinkLocalUnicast()):
			return Finding{ID: IDEgressPrivate, Severity: Blocks,
				What: u.Host + " is a private network address. On a shared host the app can't reach private networks.",
				Fix:  "Call that service at a public address."}
		}
		return Finding{}
	}))
}

// --- auth-header-0.42: hooks that read the Authorization header ---

var authHeaderRe = regexp.MustCompile(`(?i)["'` + "`" + `]authorization["'` + "`" + `]|headers\s*\.\s*authorization\b`)

func authHeader(files []file) []Finding {
	return literalsWhere(files, authHeaderRe, readsHeader, func(_ file, _ []string) Finding {
		return Finding{ID: IDAuthHeader042, Severity: Check,
			What: "This reads the Authorization header. Since PocketBase 0.42 a request with an unknown or expired " +
				"token gets 401 instead of being treated as a guest.",
			Fix: "Check that the app's clients send a valid token or none, and sign them in again when a token expires."}
	})
}

// setterRe is a call that writes the header it's about to name: header.set("Authorization", ...).
var setterRe = regexp.MustCompile(`\.\s*(?:set|add|del|append|delete)\s*\(\s*$`)

// readsHeader reports whether the header name in the span may be a read. It isn't where the code only writes the
// header: a key of an object (the headers of the app's own $http.send), a setter's argument, or the left of an "=".
func readsHeader(f file, start, end int) bool {
	before := strings.TrimRight(f.code[:start], " \t\r\n")
	after := strings.TrimLeft(f.code[end:], " \t\r\n")
	if q := f.code[start]; q == '"' || q == '\'' || q == '`' {
		if strings.HasPrefix(after, ":") && (strings.HasSuffix(before, "{") || strings.HasSuffix(before, ",")) {
			return f.destructured(end)
		}
		if setterRe.MatchString(f.code[:start]) {
			return false
		}
		if strings.HasPrefix(after, "]") {
			after = strings.TrimLeft(after[1:], " \t\r\n")
		} else {
			return true
		}
	}
	return !assigns(after)
}

// destructured reports whether the {...} around offset i is taken apart (const { "authorization": h } = headers),
// which reads its keys.
func (f file) destructured(i int) bool {
	for i < len(f.code) {
		i = f.exprEnd(i, false)
		if i < len(f.code) && (f.code[i] == ',' || f.code[i] == ';') {
			i++
			continue
		}
		break
	}
	return i < len(f.code) && assigns(strings.TrimLeft(f.code[i+1:], " \t\r\n"))
}

// assigns reports whether s starts with "=", not "==" or "=>".
func assigns(s string) bool {
	return strings.HasPrefix(s, "=") && !strings.HasPrefix(s, "==") && !strings.HasPrefix(s, "=>")
}

// humanMB is n bytes in MB with one decimal.
func humanMB(n int64) string {
	return strconv.FormatFloat(float64(n)/(1<<20), 'f', 1, 64) + " MB"
}
