// Command contractgen writes the code every PocketOne contract needs from its Go interface: the contract key, the
// guarded wrapper (scope check + action hooks), the routes' operations, typed hook helpers, the HTTP client and the JS
// adapter. Run it with go:generate in the contract's package:
//
//	//go:generate go run pocketone.dev/ext/contracts/cmd/contractgen
//
//	// Deployer sends a project's code to an app.
//	//
//	//contract:id deploy/v1
//	//contract:host
//	//contract:js hooks
//	type Deployer interface {
//		// Upload writes changed files. (becomes the MCP tool description)
//		//
//		//op: POST upload
//		Upload(ctx context.Context, a extkit.Auth, in UploadInput) (UploadResult, error)
//	}
//
// Directives:
//
//	contract:id <name>/v<N>           required
//	contract:cardinality one|many|keyed   default one
//	contract:key <Method>             keyed: the method returning each value's key (not an operation)
//	contract:perm <namespace>         the namespace of its operations' token scopes (default: the id's name, dots and
//	                                  dashes as "_": mail.suppression/v1 is mail_suppression); name one to share it
//	contract:title[:<group>] <name>   a token scope's name for people ("Key-value store"), required for each scope its
//	                                  operations have; the :read half shares it
//	contract:allows[:<group>][:read] <text>
//	                                  what a token scope allows, for the person granting it; required for each scope
//	                                  its operations have (a scope whose operations only read needs no :read text)
//	contract:host                     a multisite host may provide it for its instances (one provider, with operations)
//	contract:js closed|hooks|open     what an app's pb_hooks may do with it (default closed)
//
// Every method is callable in-process by Go code. A method with an //op: line is also an operation: an HTTP API at
// /api/_c/<id>/<path>, an MCP tool (on apps with an MCP server), a CLI command, action hooks and a client method. On a
// contract with many providers, an operation asks each one and returns one entry per provider ([extkit.Fanout]).
//
// An //op: line is `[METHOD] [path] [perm=<group>] [read] [owner=<field>|owned=<field>]` or
// `METHOD [path] public proof=signature|link|none [identity]`. Contracts speak only scopes and owners (ext/extkit's
// access.go): an op's token scope is the namespace, or "<namespace>:<group>" with perm; read marks a POST that only
// reads (a GET always does), so the scope's ":read" half also passes. owner= names the input field holding the owner's
// record id, owned= the one holding a thing's id, making it an owned op: a caller acting on another owner needs a grant
// reaching @all. An interface with owned= ops declares `OwnerOf(ctx context.Context, field, id string)
// (extkit.Principal, error)`, which reports who owns a thing. public ops need no caller and name how they prove the
// request; identity keeps a token scoped elsewhere visible to a discovery op. A bare //op: is POST <op name>. A
// {name} segment in a GET or DELETE op's path is a path parameter: it fills the input's field name (`GET /{id}`).
//
// Methods take ctx first; an operation takes extkit.Auth second; then at most one input value. They return error,
// or one value and error. The generated files are zz_contract.go and, for a contract pb_hooks can touch (contract:js
// hooks or open), zz_contract.d.ts: its TypeScript declarations (ts.go), which zz_contract.go embeds for ext/extkit to
// add to the app's types.d.ts.
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/template"
	"unicode"
)

type method struct {
	Name    string // Go name: Upload
	Op      string // operation: upload
	JSName  string // JS method name: upload
	Desc    string
	In      string // input type, "" when none
	Out     string // result type, "" when only error
	HookArg string // "in *UploadInput" or ""
	IsOp    bool   // it has an //op: line: an operation clients can call

	// operations
	HTTPMethod string // GET, POST, PUT, DELETE
	Path       string // under the contract's prefix ("" = the prefix)
	Perm       string // "" = the namespace itself
	Read       bool   // a POST that only reads
	Public     bool   // needs no caller
	Proof      string // public: how it proves the request
	Identity   bool   // public: a discovery op that sees any token's identity
	Owner      string // owned: the input field holding the owner's record id
	Owned      string // owned: the input field holding a thing's id
	RawIn      bool   // In is extkit.RawIn: the request body
	QueryIn    bool   // In comes from query parameters (GET, DELETE)
	OutKind    string // OutJSON, OutRaw, OutStream
}

type contract struct {
	Package     string
	Iface       string
	ID          string
	Wire        bool   // it has operations
	AllOps      bool   // every method is an operation
	Fanout      bool   // operations on a contract with many providers: one entry per provider
	Cardinality string // One, Many, Keyed
	Key         string
	NS          string      // wire: the namespace of its token scopes
	Titles      []scopeText // wire: each token scope's name for people
	Allows      []scopeText // wire: what each token scope allows
	OwnerOf     bool        // wire: declares OwnerOf, for its owned= ops
	Host        bool
	JS          string // JSClosed, JSHooks, JSOpen
	Methods     []method
	NeedsJSON   bool
	Imports     []string // extra imports the method types need ("ganigeorgiev.com/pocketbase/pocketbase/tools/mailer")
}

// scopeText is one token scope's name for people, or what it allows.
type scopeText struct{ Scope, Text string }

func main() {
	dir := "."
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	c, err := parse(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "contractgen:", err)
		os.Exit(1)
	}
	src, err := render(c)
	if err != nil {
		fmt.Fprintln(os.Stderr, "contractgen:", err)
		os.Exit(1)
	}
	ts, err := renderTS(dir, c)
	if err != nil {
		fmt.Fprintln(os.Stderr, "contractgen:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(filepath.Join(dir, "zz_contract.go"), src, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "contractgen:", err)
		os.Exit(1)
	}
	tsPath := filepath.Join(dir, "zz_contract.d.ts")
	if ts == "" {
		_ = os.Remove(tsPath)
	} else if err := os.WriteFile(tsPath, []byte(ts), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "contractgen:", err)
		os.Exit(1)
	}
}

func parse(dir string) (*contract, error) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, func(fi os.FileInfo) bool {
		n := fi.Name()
		return !strings.HasSuffix(n, "_test.go") && n != "zz_contract.go"
	}, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	var found *contract
	for pkgName, pkg := range pkgs {
		for _, f := range pkg.Files {
			for _, decl := range f.Decls {
				gd, ok := decl.(*ast.GenDecl)
				if !ok || gd.Tok != token.TYPE {
					continue
				}
				for _, spec := range gd.Specs {
					ts := spec.(*ast.TypeSpec)
					doc := ts.Doc
					if doc == nil {
						doc = gd.Doc
					}
					dirs := directives(doc)
					if dirs["id"] == "" {
						continue
					}
					it, ok := ts.Type.(*ast.InterfaceType)
					if !ok {
						return nil, fmt.Errorf("%s: contract:id on a non-interface type", ts.Name.Name)
					}
					if found != nil {
						return nil, fmt.Errorf("one contract per package (%s and %s)", found.Iface, ts.Name.Name)
					}
					c, err := build(pkgName, ts.Name.Name, dirs, it)
					if err != nil {
						return nil, fmt.Errorf("%s: %w", ts.Name.Name, err)
					}
					c.Imports = neededImports(f, c)
					found = c
				}
			}
		}
	}
	if found == nil {
		return nil, fmt.Errorf("no interface with a //contract:id directive in %s", dir)
	}
	return found, nil
}

// neededImports are the file's imports that the methods' types use (besides context and extkit, always imported).
func neededImports(f *ast.File, c *contract) []string {
	byName := map[string]string{}
	for _, imp := range f.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		name := path[strings.LastIndex(path, "/")+1:]
		if imp.Name != nil {
			name = imp.Name.Name
		}
		byName[name] = path
	}
	seen := map[string]bool{}
	var out []string
	for _, m := range c.Methods {
		for _, t := range []string{m.In, m.Out} {
			for name, path := range byName {
				if path == "context" || strings.HasSuffix(path, "/ext/extkit") || seen[path] {
					continue
				}
				if strings.Contains(t, name+".") {
					seen[path] = true
					spec := fmt.Sprintf("%q", path)
					if name != path[strings.LastIndex(path, "/")+1:] {
						spec = name + " " + spec
					}
					out = append(out, spec)
				}
			}
		}
	}
	sort.Strings(out)
	return out
}

func directives(doc *ast.CommentGroup) map[string]string {
	out := map[string]string{}
	if doc == nil {
		return out
	}
	for _, c := range doc.List {
		rest, ok := strings.CutPrefix(c.Text, "//contract:")
		if !ok {
			continue
		}
		k, v, _ := strings.Cut(strings.TrimSpace(rest), " ")
		out[k] = strings.TrimSpace(v)
		if v == "" {
			out[k] = "true"
		}
	}
	return out
}

func build(pkg, iface string, d map[string]string, it *ast.InterfaceType) (*contract, error) {
	c := &contract{Package: pkg, Iface: iface, ID: d["id"], NS: d["perm"], Host: d["host"] == "true", Key: d["key"]}
	if !strings.Contains(c.ID, "/v") {
		return nil, fmt.Errorf("contract:id %q must be <name>/v<N>", c.ID)
	}
	if d["kind"] != "" {
		return nil, fmt.Errorf("contract:kind is gone: mark the methods clients may call with //op:")
	}
	switch d["cardinality"] {
	case "", "one":
		c.Cardinality = "One"
	case "many":
		c.Cardinality = "Many"
	case "keyed":
		c.Cardinality = "Keyed"
		if c.Key == "" {
			return nil, fmt.Errorf("keyed contracts name their key method: //contract:key Name")
		}
	default:
		return nil, fmt.Errorf("contract:cardinality %q: want one, many or keyed", d["cardinality"])
	}
	switch d["js"] {
	case "", "closed":
		c.JS = "JSClosed"
	case "hooks":
		c.JS = "JSHooks"
	case "open":
		c.JS = "JSOpen"
	default:
		return nil, fmt.Errorf("contract:js %q: want closed, hooks or open", d["js"])
	}
	for _, f := range it.Methods.List {
		ft, ok := f.Type.(*ast.FuncType)
		if !ok || len(f.Names) != 1 {
			return nil, fmt.Errorf("contract interfaces list methods only (no embedding)")
		}
		name := f.Names[0].Name
		if name == c.Key {
			continue
		}
		if name == "OwnerOf" {
			if len(ft.Params.List) != 2 || ft.Results == nil || len(ft.Results.List) != 2 {
				return nil, fmt.Errorf("OwnerOf is OwnerOf(ctx context.Context, field, id string) (extkit.Principal, error)")
			}
			c.OwnerOf = true
			continue
		}
		desc, op, isOp := splitOp(f.Doc)
		m, err := buildMethod(name, ft, isOp)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		m.Desc = describe(name, desc)
		if isOp {
			m.IsOp = true
			c.Wire = true
			if err := wireOp(&m, op); err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			if m.Desc == "" {
				return nil, fmt.Errorf("%s: document it; the comment is the MCP tool's description", name)
			}
		}
		c.Methods = append(c.Methods, m)
	}
	if len(c.Methods) == 0 {
		return nil, fmt.Errorf("no methods")
	}
	owned := false
	for _, m := range c.Methods {
		owned = owned || m.Owned != ""
	}
	if owned && !c.OwnerOf {
		return nil, fmt.Errorf("an owned= op needs the interface to declare OwnerOf(ctx context.Context, field, id string) (extkit.Principal, error)")
	}
	if c.OwnerOf && !owned {
		return nil, fmt.Errorf("OwnerOf is only for contracts with owned= ops")
	}
	c.AllOps = true
	for _, m := range c.Methods {
		c.AllOps = c.AllOps && m.IsOp
	}
	if c.Wire {
		if d["scope"] != "" {
			return nil, fmt.Errorf("contract:scope is gone: ops say perm=; the namespace is the id's name or //contract:perm")
		}
		switch c.Cardinality {
		case "Keyed":
			return nil, fmt.Errorf("operations on keyed contracts aren't supported yet")
		case "Many":
			c.Fanout = true
			for _, m := range c.Methods {
				if m.IsOp && (m.RawIn || m.OutKind != "OutJSON" || m.Out == "") {
					return nil, fmt.Errorf("%s: an operation on a contract with many providers takes JSON and returns a value (one per provider)", m.Name)
				}
			}
		}
		if c.NS == "" {
			c.NS = strings.NewReplacer(".", "_", "-", "_").Replace(strings.SplitN(c.ID, "/", 2)[0])
		}
		if !validScope(c.NS) {
			return nil, fmt.Errorf("contract:perm %q: API token scopes are lower-case letters, digits, \":\" and \"_\" (no dots)", c.NS)
		}
	}
	if c.Host && (!c.Wire || c.Cardinality != "One") {
		return nil, fmt.Errorf("only a contract with operations and one provider can be host-provided (the host answers them over HTTP)")
	}
	if c.JS == "JSHooks" && !c.Wire {
		return nil, fmt.Errorf("contract:js hooks needs operations: methods without //op: have no action hooks")
	}
	if err := allows(c, d); err != nil {
		return nil, err
	}
	c.NeedsJSON = c.Wire || c.JS == "JSOpen"
	return c, nil
}

// allows fills c.Titles and c.Allows from the //contract:title and //contract:allows directives: a name for each token
// scope the operations have, and a text for it and its :read half.
func allows(c *contract, d map[string]string) error {
	reads, writes := map[string]bool{}, map[string]bool{} // by group: "" or ":<perm>"
	for _, m := range c.Methods {
		if !m.IsOp || m.Public {
			continue
		}
		group := ""
		if m.Perm != "" {
			group = ":" + m.Perm
		}
		if m.Read || m.HTTPMethod == "GET" {
			reads[group] = true
		} else {
			writes[group] = true
		}
	}
	used := map[string]bool{}
	add := func(suffix, from string) error {
		key := "allows" + from
		if d[key] == "" || d[key] == "true" {
			return fmt.Errorf("say what the token scope %s allows, for the person granting it: //contract:%s <text>", c.NS+suffix, key)
		}
		used[key] = true
		c.Allows = append(c.Allows, scopeText{c.NS + suffix, d[key]})
		return nil
	}
	for _, m := range c.Methods {
		group := ""
		if m.Perm != "" {
			group = ":" + m.Perm
		}
		if !reads[group] && !writes[group] {
			continue // public operations only, or done
		}
		title := d["title"+group]
		if title == "" || title == "true" {
			return fmt.Errorf("name the token scope %s, for the person granting it: //contract:title%s <name>", c.NS+group, group)
		}
		used["title"+group] = true
		c.Titles = append(c.Titles, scopeText{c.NS + group, title})
		if err := add(group, group); err != nil {
			return err
		}
		if reads[group] {
			from := group + ":read"
			if !writes[group] && d["allows"+from] == "" {
				from = group // the scope and its read half allow the same
			}
			if err := add(group+":read", from); err != nil {
				return err
			}
		}
		delete(reads, group)
		delete(writes, group)
	}
	keys := make([]string, 0, len(d))
	for k := range d {
		keys = append(keys, k)
	}
	sort.Strings(keys) // the same directive is reported every time
	for _, k := range keys {
		if (strings.HasPrefix(k, "allows") || strings.HasPrefix(k, "title")) && !used[k] {
			return fmt.Errorf("contract:%s: no operation has a token scope of its own there", k)
		}
	}
	return nil
}

// splitOp separates a method's doc comment from its `//op: METHOD path ...` line; isOp says whether it has one.
func splitOp(doc *ast.CommentGroup) (text, op string, isOp bool) {
	if doc == nil {
		return "", "", false
	}
	var lines []string
	for _, c := range doc.List {
		if rest, ok := strings.CutPrefix(c.Text, "//op:"); ok {
			op, isOp = strings.TrimSpace(rest), true
			continue
		}
		lines = append(lines, strings.TrimSpace(strings.TrimPrefix(c.Text, "//")))
	}
	return strings.Join(lines, "\n"), op, isOp
}

// wireOp fills an operation's HTTP side: its //op: line (default POST <op>), and the input and result kinds its types
// imply (extkit.RawIn, extkit.RawOut, extkit.Stream).
func wireOp(m *method, op string) error {
	m.HTTPMethod, m.Path, m.OutKind = "POST", m.Op, "OutJSON"
	if op != "" {
		f := strings.Fields(op)
		m.HTTPMethod = strings.ToUpper(f[0])
		m.Path = ""
		for _, x := range f[1:] {
			if strings.HasPrefix(x, "access=") {
				return fmt.Errorf("//op: %q: access= is gone: contracts speak scopes and owners; say public proof=..., owner=<field> or owned=<field>, and the app's policy says who holds the scope", op)
			} else if x == "public" {
				m.Public = true
			} else if v, ok := strings.CutPrefix(x, "proof="); ok {
				switch v {
				case "signature", "link", "none":
					m.Proof = v
				default:
					return fmt.Errorf("//op: %q: proof %q: want signature, link or none", op, v)
				}
			} else if x == "identity" {
				m.Identity = true
			} else if v, ok := strings.CutPrefix(x, "owner="); ok {
				m.Owner = v
			} else if v, ok := strings.CutPrefix(x, "owned="); ok {
				m.Owned = v
			} else if v, ok := strings.CutPrefix(x, "perm="); ok {
				if !validScope(v) || strings.HasSuffix(v, ":read") {
					return fmt.Errorf("//op: %q: perm %q: lower-case letters, digits, \":\" and \"_\"; read halves come from the method and the read flag", op, v)
				}
				m.Perm = v
			} else if x == "read" {
				m.Read = true
			} else if strings.HasPrefix(x, "scope=") {
				return fmt.Errorf("//op: %q: scope= is gone: say perm= (which group); reads come from the method or the read flag", op)
			} else if m.Path == "" {
				m.Path = strings.Trim(x, "/")
			} else {
				return fmt.Errorf("//op: %q: unexpected %q", op, x)
			}
		}
		switch m.HTTPMethod {
		case "GET", "POST", "PUT", "DELETE", "PATCH":
		default:
			return fmt.Errorf("//op: %q: method %s", op, m.HTTPMethod)
		}
	}
	switch {
	case m.Public && m.Proof == "":
		return fmt.Errorf("//op: %q: a public op names how it proves the request: proof=signature, proof=link or proof=none", op)
	case !m.Public && (m.Proof != "" || m.Identity):
		return fmt.Errorf("//op: %q: proof= and identity are for public ops", op)
	case m.Public && (m.Perm != "" || m.Owner != "" || m.Owned != "" || m.Read):
		return fmt.Errorf("//op: %q: a public op has no scope or owner: drop perm=, owner=, owned= and read", op)
	case (m.Owner != "" || m.Owned != "") && (m.In == "" || m.In == "extkit.RawIn"):
		return fmt.Errorf("//op: %q: owner= and owned= name a field of the op's input; it has none", op)
	}
	if strings.Contains(m.Path, "{") && (m.In == "" || m.In == "extkit.RawIn" || (m.HTTPMethod != "GET" && m.HTTPMethod != "DELETE")) {
		return fmt.Errorf("//op: %q: a {name} path segment fills a field of the op's input from the path: a GET or DELETE op with an input", op)
	}
	switch m.In {
	case "extkit.RawIn":
		m.RawIn = true
		if m.HTTPMethod == "GET" || m.HTTPMethod == "DELETE" {
			return fmt.Errorf("an upload (extkit.RawIn) needs POST or PUT")
		}
	case "":
	default:
		m.QueryIn = m.HTTPMethod == "GET" || m.HTTPMethod == "DELETE"
	}
	switch m.Out {
	case "extkit.RawOut":
		m.OutKind = "OutRaw"
	case "extkit.Stream":
		m.OutKind = "OutStream"
		if m.HTTPMethod != "GET" && m.HTTPMethod != "POST" {
			return fmt.Errorf("a stream (extkit.Stream) is a GET (input in the query) or a POST (input as a JSON body)")
		}
	}
	return nil
}

func buildMethod(name string, ft *ast.FuncType, isOp bool) (method, error) {
	m := method{Name: name, Op: snake(name), JSName: lowerFirst(name)}
	var params []string
	for _, p := range ft.Params.List {
		t := types.ExprString(p.Type)
		n := len(p.Names)
		if n == 0 {
			n = 1
		}
		for i := 0; i < n; i++ {
			params = append(params, t)
		}
	}
	want := []string{"context.Context"}
	if isOp {
		want = append(want, "extkit.Auth")
	}
	if len(params) < len(want) || len(params) > len(want)+1 {
		return m, fmt.Errorf("takes (%s[, input]); got (%s)", strings.Join(want, ", "), strings.Join(params, ", "))
	}
	for i, w := range want {
		if params[i] != w {
			return m, fmt.Errorf("parameter %d must be %s, got %s", i+1, w, params[i])
		}
	}
	if len(params) == len(want)+1 {
		m.In = params[len(want)]
		m.HookArg = "in *" + m.In
	}
	var results []string
	if ft.Results != nil {
		for _, r := range ft.Results.List {
			results = append(results, types.ExprString(r.Type))
		}
	}
	switch {
	case len(results) == 1 && results[0] == "error":
	case len(results) == 2 && results[1] == "error":
		m.Out = results[0]
	default:
		return m, fmt.Errorf("returns error or (value, error); got (%s)", strings.Join(results, ", "))
	}
	return m, nil
}

// describe turns a Go doc comment ("Upload writes changed files.") into a tool description ("Writes changed files.").
func describe(name, doc string) string {
	d := strings.Join(strings.Fields(doc), " ")
	if rest, ok := strings.CutPrefix(d, name+" "); ok && rest != "" {
		r := []rune(rest)
		r[0] = unicode.ToUpper(r[0])
		d = string(r)
	}
	return d
}

// snake turns a method name into an operation name, keeping acronyms whole: AddURL is add_url, URLKind url_kind.
func snake(s string) string {
	r := []rune(s)
	var b strings.Builder
	for i, c := range r {
		if unicode.IsUpper(c) && i > 0 && (!unicode.IsUpper(r[i-1]) || i+1 < len(r) && unicode.IsLower(r[i+1])) {
			b.WriteByte('_')
		}
		b.WriteRune(unicode.ToLower(c))
	}
	return b.String()
}

func lowerFirst(s string) string {
	r := []rune(s)
	r[0] = unicode.ToLower(r[0])
	return string(r)
}

func render(c *contract) ([]byte, error) {
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, c); err != nil {
		return nil, err
	}
	out, err := format.Source(buf.Bytes())
	if err != nil {
		return buf.Bytes(), fmt.Errorf("generated code doesn't format (a contractgen bug): %w", err)
	}
	return out, nil
}

var tpl = template.Must(template.New("").Funcs(template.FuncMap{
	"lower": lowerFirst,
}).Parse(`// Code generated by contractgen from {{.Iface}}. DO NOT EDIT.

package {{.Package}}

import (
	"context"
{{- if ne .JS "JSClosed"}}
	_ "embed"
{{- end}}
{{- if .NeedsJSON}}
	"encoding/json"
{{- end}}
{{- if .Wire}}
	"net/http"
	"reflect"
{{- end}}

	"pocketone.dev/ext/extkit"
{{- if or .Wire (eq .JS "JSOpen")}}{{/* only generated method code uses the methods' types */}}
{{- range .Imports}}
	{{.}}
{{- end}}
{{- end}}
)

var (
	_ context.Context
{{- if .Wire}}
	_ reflect.Type
{{- end}}
{{- if .NeedsJSON}}
	_ json.RawMessage
{{- end}}
)

// Contract is {{.ID}}.
var Contract = {{if eq .Cardinality "Keyed"}}extkit.NewKeyedContract[{{.Iface}}]("{{.ID}}", func(v {{.Iface}}) string { return v.{{.Key}}() }){{else}}extkit.NewContract[{{.Iface}}]("{{.ID}}", extkit.{{.Cardinality}}){{end}}
{{- if .Host}}.HostProvidable(){{end}}
{{- if ne .JS "JSClosed"}}.JS(extkit.{{.JS}}, {{if eq .JS "JSOpen"}}func(o *extkit.JSObject) {{.Iface}} { return js{{.Iface}}{o} }{{else}}nil{{end}}).JSTypes(jsTypes){{end}}
{{- if ne .JS "JSClosed"}}

// jsTypes is {{.ID}}'s TypeScript declarations for pb_hooks (zz_contract.d.ts), added to the app's types.d.ts.
//
//go:embed zz_contract.d.ts
var jsTypes string
{{- end}}

{{- if .Wire}}

// W is {{.ID}}'s operations: routes at /api/_c/{{.ID}}/<op>, action hooks, MCP tools and the client.
{{- if .Fanout}}
// Each call asks every provider and answers one entry per provider.{{end}}
var W = extkit.NewWire(Contract, "{{.NS}}", func(inner {{.Iface}}, g *extkit.Guard[{{.Iface}}]) {{.Iface}} {
	return &guard{{.Iface}}{inner, g}
},
{{- range .Methods}}{{if .IsOp}}
	extkit.Op[{{$.Iface}}]{
		Name:   "{{.Op}}",
		Desc:   {{printf "%q" .Desc}},
		Method: "{{.HTTPMethod}}",
		Path:   "{{.Path}}",
		{{- if .Public}}
		Public: true,
		Proof:  "{{.Proof}}",
		{{- end}}
		{{- if .Identity}}
		Identity: true,
		{{- end}}
		{{- if .Owner}}
		Owner:  "{{.Owner}}",
		{{- end}}
		{{- if .Owned}}
		Owned:  "{{.Owned}}",
		{{- end}}
		{{- if .Perm}}
		Perm:   "{{.Perm}}",
		{{- end}}
		{{- if .Read}}
		Read:   true,
		{{- end}}
		{{- if .RawIn}}
		RawIn:  true,
		{{- else if .In}}
		In:     reflect.TypeOf({{.In}}{}),
		{{- end}}
		Out:    extkit.{{.OutKind}},
		Invoke: func(ctx context.Context, impl {{$.Iface}}, a extkit.Auth, req extkit.OpRequest) (any, error) {
		{{- if .RawIn}}
			in := extkit.RawIn{Query: req.Query, Body: req.Body, ContentType: req.ContentType, Header: req.Header}
		{{- else if .QueryIn}}
			var in {{.In}}
			if err := extkit.DecodeQuery(req.Query, &in); err != nil {
				return nil, err
			}
		{{- else if .In}}
			var in {{.In}}
			if err := extkit.DecodeInput(req.JSON, &in); err != nil {
				return nil, err
			}
		{{- end}}
		{{- if .Out}}
			return impl.{{.Name}}(ctx, a{{if .In}}, in{{end}})
		{{- else}}
			return nil, impl.{{.Name}}(ctx, a{{if .In}}, in{{end}})
		{{- end}}
		},
	},
{{- end}}{{end}}
)
{{- if .Titles}}.Titles(map[string]string{
{{- range .Titles}}
	{{printf "%q" .Scope}}: {{printf "%q" .Text}},
{{- end}}
}){{end}}
{{- if .Allows}}.Allows(map[string]string{
{{- range .Allows}}
	{{printf "%q" .Scope}}: {{printf "%q" .Text}},
{{- end}}
}){{end}}

// guard{{.Iface}} is the outermost layer: every operation call, from any surface, passes the scope check and the
// action hooks.{{if not .AllOps}} Methods that aren't operations pass straight through.{{end}}
type guard{{.Iface}} struct {
	inner {{.Iface}}
	g     *extkit.Guard[{{.Iface}}]
}
{{- if .OwnerOf}}

// OwnerOf asks the provider who owns a thing (the access check's question, not an operation).
func (d *guard{{.Iface}}) OwnerOf(ctx context.Context, field, id string) (extkit.Principal, error) {
	return d.inner.OwnerOf(ctx, field, id)
}
{{- end}}
{{range .Methods}}{{if not .IsOp}}
func (d *guard{{$.Iface}}) {{.Name}}(ctx context.Context{{if .In}}, in {{.In}}{{end}}) ({{if .Out}}{{.Out}}, {{end}}error) {
	return d.inner.{{.Name}}(ctx{{if .In}}, in{{end}})
}
{{else}}
func (d *guard{{$.Iface}}) {{.Name}}(ctx context.Context, a extkit.Auth{{if .In}}, in {{.In}}{{end}}) ({{if .Out}}{{.Out}}, {{end}}error) {
{{- if not .In}}
	in := struct{}{}
{{- end}}
	{{if .Out}}return{{else}}_, err :={{end}} extkit.Run(ctx, d.g, a, "{{.Op}}", &in, func(in *{{if .In}}{{.In}}{{else}}struct{}{{end}}) ({{if .Out}}{{.Out}}{{else}}struct{}{{end}}, error) {
		{{if .Out}}return d.inner.{{.Name}}(ctx, a{{if .In}}, *in{{end}}){{else}}return struct{}{}, d.inner.{{.Name}}(ctx, a{{if .In}}, *in{{end}}){{end}}
	})
{{- if not .Out}}
	return err
{{- end}}
}

// On{{.Name}} binds fn to {{.Op}} calls on owner (an app, or a host's scope for calls the host answers). Call e.Next()
// to continue; return an error to refuse.{{if .In}} in is the call's input; changes reach the provider.{{end}}
func On{{.Name}}(owner any, fn func(e *extkit.CallEvent{{if .In}}, in *{{.In}}{{end}}) error) {
	W.On(owner, "{{.Op}}").BindFunc(func(e *extkit.CallEvent) error {
		return fn(e{{if .In}}, e.Input.(*{{.In}}){{end}})
	})
}
{{end}}{{end}}
// Client is {{.ID}}'s operations over HTTP, for the CLI and other apps.{{if and .AllOps (not .Fanout)}} It implements {{.Iface}}; the token it was
// made with is the credential, so the extkit.Auth argument is ignored.{{else}} The token it was made with is the
// credential, so the extkit.Auth argument is ignored.{{end}}{{if .Fanout}} Each operation answers one entry per provider.{{end}}
type Client struct{ c *extkit.Caller }

// NewClient calls {{.ID}} on the app at baseURL with token (a PocketBase auth token or an API token).
func NewClient(baseURL, token string, hc *http.Client) *Client {
	return &Client{W.Client(baseURL, token, hc)}
}

{{- if and .AllOps (not .Fanout)}}

var _ {{.Iface}} = (*Client)(nil)
{{- if .OwnerOf}}

// OwnerOf is answered on the server, where the access check runs; a client never asks it.
func (c *Client) OwnerOf(context.Context, string, string) (extkit.Principal, error) {
	return extkit.Principal{}, &extkit.Error{Code: "server_only", Message: "OwnerOf is the server's access check"}
}
{{- end}}
{{- end}}
{{range .Methods}}{{if .IsOp}}{{if $.Fanout}}
func (c *Client) {{.Name}}(ctx context.Context, _ extkit.Auth{{if .In}}, in {{.In}}{{end}}) ([]extkit.Each[{{.Out}}], error) {
	var out extkit.Fanout[{{.Out}}]
	return out.Providers, c.c.Call(ctx, "{{.HTTPMethod}}", "{{.Path}}", {{if .In}}in{{else}}struct{}{}{{end}}, &out)
}
{{else}}
func (c *Client) {{.Name}}(ctx context.Context, _ extkit.Auth{{if .In}}, in {{.In}}{{end}}) ({{if .Out}}{{.Out}}, {{end}}error) {
{{- if eq .OutKind "OutRaw"}}
	return c.c.CallRawOut(ctx, "{{.HTTPMethod}}", "{{.Path}}", {{if .In}}in{{else}}nil{{end}})
{{- else if eq .OutKind "OutStream"}}
	return c.c.CallStreamMethod(ctx, "{{.HTTPMethod}}", "{{.Path}}", {{if .In}}in{{else}}nil{{end}})
{{- else if .RawIn}}
{{- if .Out}}
	var out {{.Out}}
	return out, c.c.CallRawIn(ctx, "{{.HTTPMethod}}", "{{.Path}}", in, &out)
{{- else}}
	return c.c.CallRawIn(ctx, "{{.HTTPMethod}}", "{{.Path}}", in, nil)
{{- end}}
{{- else if .Out}}
	var out {{.Out}}
	return out, c.c.Call(ctx, "{{.HTTPMethod}}", "{{.Path}}", {{if .In}}in{{else}}struct{}{}{{end}}, &out)
{{- else}}
	return c.c.Call(ctx, "{{.HTTPMethod}}", "{{.Path}}", {{if .In}}in{{else}}struct{}{}{{end}}, nil)
{{- end}}
}
{{end}}{{end}}{{end}}
{{- end}}

{{- if eq .JS "JSOpen"}}

// js{{.Iface}} is a provider written in pb_hooks: onContracts((e) => e.provide("{{.ID}}", { {{range $i, $m := .Methods}}{{if $i}}, {{end}}{{.JSName}}({{if .In}}in{{end}}{{if .IsOp}}{{if .In}}, {{end}}auth{{end}}) {...}{{end}} })).
// Inputs and results cross as JSON, so JS sees their json field names.
type js{{.Iface}} struct{ o *extkit.JSObject }
{{if eq .Cardinality "Keyed"}}
// {{.Key}} is the JS object's {{lower .Key}}(): its key.
func (j js{{.Iface}}) {{.Key}}() string {
	var k string
	_ = j.o.CallJSON(context.Background(), "{{lower .Key}}", &k)
	return k
}
{{end}}{{range .Methods}}
func (j js{{$.Iface}}) {{.Name}}(ctx context.Context{{if .IsOp}}, a extkit.Auth{{end}}{{if .In}}, in {{.In}}{{end}}) ({{if .Out}}{{.Out}}, {{end}}error) {
{{- if .Out}}
	var out {{.Out}}
	return out, j.o.CallJSON(ctx, "{{.JSName}}", &out{{if .In}}, in{{end}}{{if .IsOp}}, a{{end}})
{{- else}}
	return j.o.CallJSON(ctx, "{{.JSName}}", nil{{if .In}}, in{{end}}{{if .IsOp}}, a{{end}})
{{- end}}
}
{{end}}
{{- end}}
`))

// validScope reports whether s may name an API token scope (ext/api-tokens' rule): lower-case letters, digits, ":"
// and "_", starting with a letter or digit.
func validScope(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		ok := r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || i > 0 && (r == ':' || r == '_')
		if !ok {
			return false
		}
	}
	return true
}
