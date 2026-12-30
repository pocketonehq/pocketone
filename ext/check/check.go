// Package check reads an app folder (and optionally its pb_data/data.db) and reports what won't work, or might not,
// when the app moves to PocketOne on the newest PocketBase: code written for an older PocketBase, PocketPages too old
// to run, files with syntax errors, calls the sandbox turns off, requests the egress policy refuses, and data an upgrade makes unsavable.
//
// It only reads: no app is started, nothing is written, no network. The database is opened read-only, so run it on a
// copy or a stopped app, never on a database another process is writing.
package check

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Severities.
const (
	// Blocks: the app won't start, or something that works on the old PocketBase fails every time.
	Blocks = "blocks"
	// Check: might break; look at it.
	Check = "check"
)

// DocBase is the move checks guide (ext/check/docs): each check has a section there, DocBase + "#" + id.
const DocBase = "https://pocketone.dev/docs/move-checks"

// docs are the checks whose fix is a guide of its own rather than their section of DocBase.
var docs = map[string]string{
	IDPocketPages09: "https://pocketone.dev/docs/pages/moving-from-0x",
	IDPocketPages0x: "https://pocketone.dev/docs/pages/moving-from-0x",
}

// DocFor is the page that says how to fix a finding of check id.
func DocFor(id string) string {
	if d, ok := docs[id]; ok {
		return d
	}
	return DocBase + "#" + id
}

// Finding is one thing to change (or look at) before the app runs on the newest PocketBase.
type Finding struct {
	ID       string `json:"id"`
	Severity string `json:"severity"`
	File     string `json:"file,omitempty"` // relative to the folder, slash-separated
	Line     int    `json:"line,omitempty"`
	What     string `json:"what"`
	Fix      string `json:"fix"`
	Doc      string `json:"doc"`
	// StartErrors are pieces of the start error an app shows when this finding is why it won't start, so a host can
	// tie the error to the finding.
	StartErrors []string `json:"startErrors,omitempty"`
}

// Report is the result of [Run].
type Report struct {
	Checker  string         `json:"checker"`
	From     string         `json:"from"` // the PocketBase version the app was made for ("" unknown)
	At       time.Time      `json:"at"`
	Error    string         `json:"error,omitempty"`
	Findings []Finding      `json:"findings"`
	More     map[string]int `json:"more,omitempty"` // per check id, findings left out by [Report.Cap]
}

// Blocking reports whether any finding blocks.
func (r Report) Blocking() bool {
	for _, f := range r.Findings {
		if f.Severity == Blocks {
			return true
		}
	}
	return false
}

// Cap keeps at most n findings (blocking ones first) and counts the rest in More.
func (r *Report) Cap(n int) {
	if len(r.Findings) <= n {
		return
	}
	if r.More == nil {
		r.More = map[string]int{}
	}
	for _, f := range r.Findings[n:] {
		r.More[f.ID]++
	}
	r.Findings = r.Findings[:n]
}

// Options say what to check.
type Options struct {
	// From is the PocketBase version the app runs on today ("0.22.10", "0.36.*"). "" runs every check. A PocketOne
	// version ("p1:...") runs only the checks that aren't about an older PocketBase.
	From string
	// DB also reads pb_data/data.db (read-only).
	DB bool
	// Outgoing also lists the services the app connects to (outgoing-calls), for a move that changes the server's IP
	// address. With DB, the ones in its mail, storage and sign-in settings too.
	Outgoing bool
	// OwnHosts are names outgoing-calls leaves out, with everything under them: the host's own ("example.com" also
	// covers "app.example.com"). The app's own address, this machine and private networks are always left out.
	OwnHosts []string
	// Syntax finds the hook and migration files that can't be parsed (syntax-error). This package has no JavaScript
	// parser, so whoever builds the binary passes the one its engine has: jsvm.Settings{}.CheckSyntax of ext/jsvm, with
	// the app's `quickjs` settings. nil leaves the check out.
	Syntax SyntaxFunc
	// Checker names what ran the check, for the report ("pocketone 0.0.12").
	Checker string
}

// version is a parsed From: major.minor, or unknown (every gate passes) or current (no gate passes).
type version struct {
	known, current bool
	major, minor   int
}

var versionRe = regexp.MustCompile(`(\d+)\.(\d+)`)

func parseVersion(s string) version {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "p1") {
		return version{known: true, current: true}
	}
	m := versionRe.FindStringSubmatch(s)
	if m == nil {
		return version{}
	}
	maj, _ := strconv.Atoi(m[1])
	min, _ := strconv.Atoi(m[2])
	return version{known: true, major: maj, minor: min}
}

// below reports whether the app's version is below major.minor (true when unknown).
func (v version) below(major, minor int) bool {
	if !v.known {
		return true
	}
	if v.current {
		return false
	}
	return v.major < major || (v.major == major && v.minor < minor)
}

// codeDirs are the folders whose code is read; codeExts the files in them.
var (
	codeDirs = []string{"pb_hooks", "pb_migrations", "pb_pages"}
	codeExts = map[string]bool{".js": true, ".ts": true, ".mjs": true, ".cjs": true, ".ejs": true, ".ets": true}
)

// file is one code file: its path and its text with comments blanked (strings kept, line breaks kept).
type file struct {
	rel  string
	code string // strings blanked: for patterns of code
	text string // strings kept: for patterns of literals (paths, URLs, header names)
}

// Run checks the app folder dir.
func Run(ctx context.Context, dir string, opts Options) (Report, error) {
	r := Report{Checker: opts.Checker, From: opts.From, At: time.Now().UTC(), Findings: []Finding{}}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return r, fmt.Errorf("%s isn't a folder", dir)
	}
	v := parseVersion(opts.From)
	files, err := readCode(ctx, dir)
	if err != nil {
		return r, err
	}
	var out []Finding
	if v.below(0, 23) {
		out = append(out, hooks022(files)...)
	}
	pp, err := pocketPages(dir, files)
	if err != nil {
		return r, err
	}
	out = append(out, pp...)
	se, err := syntaxErrors(ctx, dir, opts)
	if err != nil {
		return r, err
	}
	out = append(out, se...)
	out = append(out, sandboxAPI(files)...)
	out = append(out, sandboxPath(files)...)
	out = append(out, rootCmd(files)...)
	out = append(out, installerFunc(files)...)
	out = append(out, egressPrivate(files)...)
	if v.below(0, 42) {
		out = append(out, authHeader(files)...)
	}
	if opts.DB && v.below(0, 28) {
		j, err := json1MB(ctx, filepath.Join(dir, "pb_data", "data.db"))
		if err != nil {
			return r, err
		}
		out = append(out, j...)
	}
	if opts.Outgoing {
		db := ""
		if opts.DB {
			db = filepath.Join(dir, "pb_data", "data.db")
		}
		o, err := outgoingCalls(ctx, files, db, opts.OwnHosts)
		if err != nil {
			return r, err
		}
		out = append(out, o...)
	}
	for i := range out {
		out[i].Doc = DocFor(out[i].ID)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if (a.Severity == Blocks) != (b.Severity == Blocks) {
			return a.Severity == Blocks
		}
		if a.File != b.File {
			return a.File < b.File
		}
		return a.Line < b.Line
	})
	r.Findings = out
	return r, nil
}

// readCode reads every code file under codeDirs, skipping node_modules.
func readCode(ctx context.Context, dir string) ([]file, error) {
	var out []file
	for _, d := range codeDirs {
		root := filepath.Join(dir, d)
		if _, err := os.Stat(root); err != nil {
			continue
		}
		err := filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if e.IsDir() {
				if e.Name() == "node_modules" {
					return filepath.SkipDir
				}
				return nil
			}
			ext := filepath.Ext(p)
			if !codeExts[ext] || !e.Type().IsRegular() {
				return nil
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(dir, p)
			text := string(b)
			if ext == ".ejs" || ext == ".ets" {
				text = templateCode(text)
			}
			out = append(out, file{rel: filepath.ToSlash(rel), code: stripComments(text, true), text: stripComments(text, false)})
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// lineAt is the 1-based line of offset i in s.
func lineAt(s string, i int) int { return strings.Count(s[:i], "\n") + 1 }

// matches returns a finding per match of re in each file's code (strings blanked), built by mk from the submatches.
func matches(files []file, re *regexp.Regexp, mk func(f file, m []string) Finding) []Finding {
	return find(files, re, false, nil, mk)
}

// literals is matches on the text with strings kept.
func literals(files []file, re *regexp.Regexp, mk func(f file, m []string) Finding) []Finding {
	return find(files, re, true, nil, mk)
}

// where is matches without the ones keep turns down. keep gets the match's span.
func where(files []file, re *regexp.Regexp, keep func(f file, start, end int) bool, mk func(f file, m []string) Finding) []Finding {
	return find(files, re, false, keep, mk)
}

// literalsWhere is literals without the matches keep turns down. keep gets the match's span.
func literalsWhere(files []file, re *regexp.Regexp, keep func(f file, start, end int) bool, mk func(f file, m []string) Finding) []Finding {
	return find(files, re, true, keep, mk)
}

func find(files []file, re *regexp.Regexp, withStrings bool, keep func(f file, start, end int) bool, mk func(f file, m []string) Finding) []Finding {
	var out []Finding
	for _, f := range files {
		src := f.code
		if withStrings {
			src = f.text
		}
		for _, loc := range re.FindAllStringSubmatchIndex(src, -1) {
			if keep != nil && !keep(f, loc[0], loc[1]) {
				continue
			}
			m := make([]string, len(loc)/2)
			for i := range m {
				if loc[2*i] >= 0 {
					m[i] = src[loc[2*i]:loc[2*i+1]]
				}
			}
			fd := mk(f, m)
			start := loc[0]
			for start < loc[1]-1 && strings.ContainsRune(" \t\r\n", rune(src[start])) {
				start++ // a pattern's leading context may be the line break before the match
			}
			fd.File, fd.Line = f.rel, lineAt(src, start)
			out = append(out, fd)
		}
	}
	return out
}
