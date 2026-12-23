package check

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strings"
)

// --- outgoing-calls: the other services the app connects to, for a move that changes the server's IP address ---
//
// One finding per app, listing every host with where it's called from. Only host names and the names of environment
// variables are reported: never paths, query strings, user names, keys or a variable's value.

// maxListed caps the hosts, and the calls with an unreadable address, that the finding names.
const maxListed = 20

const outgoingFix = "After a move to another server, these calls come from a different IP address. Ask each service " +
	"whether it limits access by IP address. If it does, add the new server's addresses, IPv4 and IPv6, before you switch."

var (
	outgoingCallRe = regexp.MustCompile(`\$(?:http\s*\.\s*(send)|filesystem\s*\.\s*fileFromURL)(?:\s*\.\s*async)?\s*\(`)
	envRe          = regexp.MustCompile(`\$os\s*\.\s*getenv\s*\(\s*["'` + "`" + `]([A-Za-z_]\w*)["'` + "`" + `]|process\s*\.\s*env\s*(?:\.\s*([A-Za-z_]\w*)|\[\s*["'` + "`" + `]([A-Za-z_]\w*)["'` + "`" + `])`)
	identRe        = regexp.MustCompile(`^[A-Za-z_$][\w$]*`)
	memberRe       = regexp.MustCompile(`^([A-Za-z_$][\w$]*)\s*\.\s*([A-Za-z_$][\w$]*)\s*(?:\+|$)`)
	keyRe          = regexp.MustCompile(`^\s*["']?([A-Za-z_$][\w$]*)["']?\s*:`)
	schemeRe       = regexp.MustCompile(`^(?i:https?)://`)
)

// target is where one call goes: a host, or (host "") an address built at run time, from env when that's readable.
// skip is a call whose address isn't an http(s) URL at all.
type target struct {
	host, env string
	skip      bool
}

// outgoing is what the app connects to.
type outgoing struct {
	order   []string            // hosts, in the order found
	places  map[string][]string // host -> where it's named
	runtime []string            // calls whose address is built at run time, as "file:line" or "file:line (from NAME)"
	envs    []string            // per runtime entry, the variable's name ("" unknown)
	own     func(host string) bool
	// encrypted: the settings couldn't be read, so mail, storage and sign-in servers aren't in the list.
	encrypted bool
}

func (o *outgoing) add(host, where string) {
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	if host == "" || o.own(host) {
		return
	}
	if o.places[host] == nil {
		o.order = append(o.order, host)
	}
	for _, p := range o.places[host] {
		if p == where {
			return
		}
	}
	o.places[host] = append(o.places[host], where)
}

// outgoingCalls reports the services the app connects to from its hooks and pages and, when dbPath isn't "", from its
// mail, storage and sign-in settings.
func outgoingCalls(ctx context.Context, files []file, dbPath string, ownHosts []string) ([]Finding, error) {
	o := &outgoing{places: map[string][]string{}}
	var set *savedSettings
	if dbPath != "" {
		var err error
		if set, err = readSettings(ctx, dbPath); err != nil {
			return nil, err
		}
	}
	if set != nil && set.appHost != "" {
		ownHosts = append([]string{set.appHost}, ownHosts...)
	}
	o.own = func(host string) bool { return isOwnHost(host, ownHosts) }
	for _, f := range files {
		if strings.HasPrefix(f.rel, "pb_migrations/") {
			continue // already run
		}
		for _, loc := range outgoingCallRe.FindAllStringSubmatchIndex(f.code, -1) {
			where := fmt.Sprintf("%s:%d", f.rel, lineAt(f.code, loc[0]))
			t := f.callTarget(loc[1], loc[2] >= 0)
			switch {
			case t.skip:
			case t.host != "":
				o.add(t.host, where)
			default:
				o.runtime, o.envs = append(o.runtime, where), append(o.envs, t.env)
			}
		}
	}
	if set != nil {
		o.encrypted = set.encrypted
		for _, s := range set.services {
			o.add(s.host, s.what)
		}
	}
	if len(o.order) == 0 && len(o.runtime) == 0 && !o.encrypted {
		return nil, nil
	}
	return []Finding{{ID: IDOutgoingCalls, Severity: Check, What: o.what(), Fix: outgoingFix}}, nil
}

func (o *outgoing) what() string {
	var parts []string
	if len(o.order) > 0 {
		var hosts []string
		for _, h := range o.order {
			at := o.places[h][0]
			if n := len(o.places[h]) - 1; n > 0 {
				at += fmt.Sprintf(" and %d more", n)
			}
			hosts = append(hosts, h+" ("+at+")")
		}
		parts = append(parts, "This app connects to other services: "+list(hosts)+".")
	}
	if n := len(o.runtime); n > 0 {
		more := ""
		if len(o.order) > 0 {
			more = " more"
		}
		if n == 1 {
			from := ""
			if o.envs[0] != "" {
				from = ", from " + o.envs[0]
			}
			parts = append(parts, fmt.Sprintf("One%s call builds its address at run time%s: %s.", more, from, o.runtime[0]))
		} else {
			calls := make([]string, n)
			for i, r := range o.runtime {
				calls[i] = r
				if o.envs[i] != "" {
					calls[i] += " (from " + o.envs[i] + ")"
				}
			}
			parts = append(parts, fmt.Sprintf("%d%s calls build their address at run time: %s.", n, more, list(calls)))
		}
	}
	if o.encrypted {
		parts = append(parts, "This app's settings are encrypted, so its mail, storage and sign-in servers couldn't be read.")
	}
	return strings.Join(parts, " ")
}

func list(all []string) string {
	if n := len(all) - maxListed; n > 0 {
		return strings.Join(all[:maxListed], ", ") + fmt.Sprintf(" and %d more", n)
	}
	return strings.Join(all, ", ")
}

// isOwnHost reports whether host is the app itself, this machine, a private network, or one of own (or under it).
func isOwnHost(host string, own []string) bool {
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback() || ip.IsUnspecified() || ip.IsPrivate() || ip.IsLinkLocalUnicast()
	}
	for _, o := range own {
		o = strings.ToLower(strings.Trim(o, "."))
		if o != "" && (host == o || strings.HasSuffix(host, "."+o)) {
			return true
		}
	}
	return false
}

// callTarget reads the address of the call whose arguments start at i: $http.send's url, or fileFromURL's first
// argument.
func (f file) callTarget(i int, send bool) target {
	start, end := f.firstArg(i)
	if send {
		return f.objectTarget(start, end, "url", 0)
	}
	return f.resolve(start, end, 0)
}

// The helpers below work on spans of f.code (strings blanked, so brackets and commas in strings don't count) and read
// the text from f.text: the two have the same offsets.

// firstArg is the span of the first argument of a call whose "(" ends at i.
func (f file) firstArg(i int) (int, int) { return i, f.exprEnd(i, false) }

// exprEnd is where the expression starting at i ends: at a top-level comma, semicolon or closing bracket, or with
// lines, at a line break that ends the statement.
func (f file) exprEnd(i int, lines bool) int {
	depth := 0
	for ; i < len(f.code); i++ {
		switch c := f.code[i]; c {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth == 0 {
				return i
			}
			depth--
		case ',', ';':
			if depth == 0 {
				return i
			}
		case '\n':
			if !lines || depth > 0 {
				continue
			}
			next := strings.TrimLeft(f.code[i:], " \t\r\n")
			prev := strings.TrimRight(f.code[:i], " \t\r")
			if next != "" && strings.IndexByte("+.?:|&", next[0]) >= 0 || prev != "" && strings.IndexByte("+=?:|&(", prev[len(prev)-1]) >= 0 {
				continue
			}
			return i
		}
	}
	return i
}

func (f file) trim(start, end int) (int, int) {
	for start < end && strings.IndexByte(" \t\r\n", f.code[start]) >= 0 {
		start++
	}
	for end > start && strings.IndexByte(" \t\r\n", f.code[end-1]) >= 0 {
		end--
	}
	return start, end
}

// objectTarget resolves property key of the object written in the span, or of the object a variable there holds.
func (f file) objectTarget(start, end int, key string, depth int) target {
	start, end = f.trim(start, end)
	if start >= end || depth > 4 {
		return target{}
	}
	if f.code[start] != '{' {
		name := f.code[start:end]
		if identRe.FindString(name) != name {
			return target{env: envName(f.text[start:end])}
		}
		if s, e, ok := f.declared(name, start); ok {
			return f.objectTarget(s, e, key, depth+1)
		}
		return target{}
	}
	for i := start + 1; i < end-1; {
		e := f.exprEnd(i, false)
		s, pe := f.trim(i, e)
		if m := keyRe.FindStringSubmatch(f.text[s:pe]); m != nil && m[1] == key {
			return f.resolve(s+len(m[0]), pe, depth+1)
		}
		if f.code[s:pe] == key { // { url }
			return f.resolve(s, pe, depth+1)
		}
		i = e + 1
	}
	return target{}
}

// resolve reads the address the expression in the span starts with: a string or template literal, or a variable that
// holds one.
func (f file) resolve(start, end, depth int) target {
	start, end = f.trim(start, end)
	if start >= end || depth > 4 {
		return target{}
	}
	switch c := f.code[start]; c {
	case '"', '\'', '`':
		close := strings.IndexByte(f.code[start+1:end], c)
		if close < 0 {
			return target{}
		}
		lit, rest := f.text[start+1:start+1+close], strings.TrimSpace(f.code[start+close+2:end])
		if c == '`' && strings.HasPrefix(lit, "${") {
			if j := strings.IndexByte(lit, '}'); j > 0 {
				// the code form of a template is blank: read the variable's name from the text
				return f.named(strings.TrimSpace(lit[2:j]), start, depth)
			}
			return target{}
		}
		if rest != "" && rest[0] != '+' {
			return target{} // a ternary, a method call, ...
		}
		t := literalTarget(lit, c == '`', rest != "")
		if t.host != "" || t.skip {
			return t
		}
		// "https://" + $os.getenv("HOST") or `https://${HOST}/x`: say which variable the host comes from
		if i := strings.Index(lit, "${"); c == '`' && i >= 0 {
			if j := strings.IndexByte(lit[i:], '}'); j > 0 {
				return target{env: f.named(strings.TrimSpace(lit[i+2:i+j]), start, depth).env}
			}
		} else if rest != "" {
			s := start + close + 2 + strings.IndexByte(f.code[start+close+2:end], '+') + 1
			return target{env: f.resolve(s, f.operandEnd(s, end), depth+1).env}
		}
		return target{}
	}
	if env := envName(f.text[start:f.operandEnd(start, end)]); env != "" {
		return target{env: env}
	}
	src := f.code[start:end]
	if m := memberRe.FindStringSubmatch(src); m != nil {
		if s, e, ok := f.declared(m[1], start); ok {
			if s, e = f.trim(s, e); s < e && f.code[s] == '{' {
				return f.objectTarget(s, e, m[2], depth+1)
			}
		}
		return target{}
	}
	name := identRe.FindString(src)
	if rest := strings.TrimSpace(src[len(name):]); name == "" || rest != "" && rest[0] != '+' {
		return target{}
	}
	return f.variable(name, start, depth)
}

// named resolves the expression inside a template's ${...}: a variable, or one that reads the environment.
func (f file) named(expr string, at, depth int) target {
	if env := envName(expr); env != "" {
		return target{env: env}
	}
	if expr != "" && identRe.FindString(expr) == expr {
		return f.variable(expr, at, depth)
	}
	return target{}
}

// operandEnd is where the first operand of a + b + ... in the span ends.
func (f file) operandEnd(start, end int) int {
	depth := 0
	for i := start; i < end; i++ {
		switch f.code[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case '+':
			if depth == 0 {
				return i
			}
		}
	}
	return end
}

func (f file) variable(name string, at, depth int) target {
	if s, e, ok := f.declared(name, at); ok {
		return f.resolve(s, e, depth+1)
	}
	return target{}
}

// declared is the span of the value given to name: by the last const, let or var before at, else the first after it.
// A function's parameter of that name hides an earlier declaration: its value isn't readable.
func (f file) declared(name string, at int) (int, int, bool) {
	q := regexp.QuoteMeta(name)
	decl := regexp.MustCompile(`(?:^|[^\w$])(?:const|let|var)\s+` + q + `\s*=[^=>]`)
	best := -1
	for _, loc := range decl.FindAllStringIndex(f.code, -1) {
		if loc[1] <= at || best < 0 {
			best = loc[1] - 1
		}
	}
	if best < 0 {
		return 0, 0, false
	}
	if best < at {
		between := f.code[best:at]
		param := regexp.MustCompile(`\((?:[^()]*[^\w$.])?` + q + `(?:[^\w$][^()]*)?\)\s*(?:=>|\{)|(?:^|[^\w$.])` + q + `\s*=>`)
		for _, loc := range param.FindAllStringIndex(between, -1) {
			before := strings.TrimRight(between[:loc[0]], " \t\r\n")
			if w := lastWord(before); w == "if" || w == "while" || w == "for" || w == "switch" {
				continue
			}
			return 0, 0, false
		}
	}
	return best, f.exprEnd(best, true), true
}

func lastWord(s string) string {
	i := len(s)
	for i > 0 && isWordByte(s[i-1]) {
		i--
	}
	return s[i:]
}

// envName is the first environment variable code reads ("" none).
func envName(code string) string {
	m := envRe.FindStringSubmatch(code)
	if m == nil {
		return ""
	}
	return m[1] + m[2] + m[3]
}

// literalTarget is the host of a URL literal. In a template, or when more text is added to it (joined), the host counts
// only when the literal holds all of it.
func literalTarget(lit string, template, joined bool) target {
	scheme := schemeRe.FindString(lit)
	if scheme == "" {
		if lit == "" || strings.HasPrefix("https://", lit) || strings.Contains(lit, "${") {
			return target{}
		}
		return target{skip: true} // not an http(s) address: the call can't work
	}
	host := lit[len(scheme):]
	whole := false
	if i := strings.IndexAny(host, "/?#"); i >= 0 {
		// a "/" inside ${...} isn't the end of the host
		if j := strings.Index(host, "${"); !template || j < 0 || i < j {
			host, whole = host[:i], true
		}
	}
	if !whole {
		if i := strings.Index(host, "${"); template && i >= 0 {
			after := host[i:]
			if j := strings.IndexByte(after, '}'); j < 0 || j+1 < len(after) && !strings.ContainsRune("/?#$", rune(after[j+1])) {
				return target{} // text of the host follows the variable
			}
			host, joined = host[:i], true
		}
		// "https://api.example.com" + path: the host is all there; "https://api." + region isn't
		if joined && (!strings.Contains(host, ".") || strings.HasSuffix(host, ".") || strings.HasSuffix(host, "-") || strings.HasSuffix(host, ":")) {
			return target{}
		}
	}
	h := hostOf(scheme + host)
	return target{host: h, skip: h == ""}
}

// hostOf is the host name in raw, a URL or a bare host ("" when it isn't one). User names and ports are left out.
func hostOf(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Hostname())
}

// service is a server the app's settings name.
type service struct{ host, what string }

type savedSettings struct {
	appHost   string
	services  []service
	encrypted bool
}

type s3Settings struct {
	Enabled  bool   `json:"enabled"`
	Endpoint string `json:"endpoint"`
}

type oauth2URLs struct {
	Enabled     bool           `json:"enabled"` // 0.22
	Name        string         `json:"name"`
	TokenURL    string         `json:"tokenURL"` // field names match ignoring case, so 0.22's tokenUrl too
	UserInfoURL string         `json:"userInfoURL"`
	UserAPIURL  string         `json:"userApiURL"` // 0.22
	Extra       map[string]any `json:"extra"`
}

// readSettings reads the servers in the app's saved settings, read-only: mail, S3 storage and backups when they're on,
// and the sign-in providers that have their own addresses (built-in ones such as Google don't store any). A missing
// database is nil.
func readSettings(ctx context.Context, path string) (*savedSettings, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, nil
	}
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro&immutable=1")
	if err != nil {
		return nil, err
	}
	defer db.Close()
	hasColumn := func(table, col string) (bool, error) {
		var n int
		err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?`, table, col).Scan(&n)
		return n > 0, err
	}
	out := &savedSettings{}
	provider := func(name string, p oauth2URLs) {
		jwks, _ := p.Extra["jwksURL"].(string)
		for _, u := range []string{p.TokenURL, p.UserInfoURL, p.UserAPIURL, jwks} {
			if h := hostOf(u); h != "" {
				out.services = append(out.services, service{h, "sign-in with " + name})
			}
		}
	}

	// 0.23 and later name the settings row by id, 0.22 and older by key
	by := "id"
	if old, err := hasColumn("_params", "key"); err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	} else if old {
		by = "key"
	}
	var raw []byte
	err = db.QueryRowContext(ctx, `SELECT value FROM _params WHERE `+by+` = 'settings'`).Scan(&raw)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	if raw = bytes.TrimSpace(raw); len(raw) > 0 && raw[0] != '{' {
		out.encrypted = true
	} else if len(raw) > 0 {
		var s struct {
			Meta struct {
				AppURL string `json:"appURL"`
			} `json:"meta"`
			SMTP struct {
				Enabled bool   `json:"enabled"`
				Host    string `json:"host"`
			} `json:"smtp"`
			S3      s3Settings `json:"s3"`
			Backups struct {
				S3 s3Settings `json:"s3"`
			} `json:"backups"`
		}
		var all map[string]json.RawMessage
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, fmt.Errorf("reading the settings in %s: %w", path, err)
		}
		if err := json.Unmarshal(raw, &all); err != nil {
			return nil, fmt.Errorf("reading the settings in %s: %w", path, err)
		}
		out.appHost = hostOf(s.Meta.AppURL)
		if s.SMTP.Enabled {
			out.services = append(out.services, service{hostOf(s.SMTP.Host), "mail settings"})
		}
		if s.S3.Enabled {
			out.services = append(out.services, service{hostOf(s.S3.Endpoint), "file storage settings"})
		}
		if s.Backups.S3.Enabled {
			out.services = append(out.services, service{hostOf(s.Backups.S3.Endpoint), "backup settings"})
		}
		var names []string
		for k := range all {
			if strings.HasSuffix(k, "Auth") { // 0.22: googleAuth, oidcAuth, ...
				names = append(names, k)
			}
		}
		sort.Strings(names)
		for _, k := range names {
			var p oauth2URLs
			if json.Unmarshal(all[k], &p) == nil && p.Enabled {
				provider(strings.TrimSuffix(k, "Auth"), p)
			}
		}
	}

	// 0.23 and later keep the providers on each auth collection
	if ok, err := hasColumn("_collections", "options"); err != nil || !ok {
		return out, err
	}
	rows, err := db.QueryContext(ctx, `SELECT options FROM _collections WHERE type = 'auth' ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	defer rows.Close()
	for rows.Next() {
		var raw sql.NullString
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var c struct {
			OAuth2 struct {
				Enabled   bool         `json:"enabled"`
				Providers []oauth2URLs `json:"providers"`
			} `json:"oauth2"`
		}
		if json.Unmarshal([]byte(raw.String), &c) != nil || !c.OAuth2.Enabled {
			continue
		}
		for _, p := range c.OAuth2.Providers {
			provider(p.Name, p)
		}
	}
	return out, rows.Err()
}
