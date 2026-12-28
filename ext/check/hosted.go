package check

import (
	"regexp"
	"strings"
)

// --- root-cmd and installer-func: PocketBase calls with nothing to act on in an app that shares its process ---

var (
	rootCmdRe      = regexp.MustCompile(`\$app\s*\.\s*rootCmd\s*!?\s*\.`)
	rootCmdTest    = regexp.MustCompile(`\$app\s*\.\s*rootCmd\b`)
	installerRe    = regexp.MustCompile(`[\w$]+\s*\.\s*installerFunc\s*=`)
	installerTest  = regexp.MustCompile(`[\w$]+\s*\.\s*installerFunc\b`)
	installerNulls = regexp.MustCompile(`\b(?:null|undefined)\b`)
)

func rootCmd(files []file) []Finding {
	return where(files, rootCmdRe, func(f file, start, _ int) bool { return !f.guarded(start, rootCmdTest) }, func(file, []string) Finding {
		return Finding{ID: IDRootCmd, Severity: Check,
			What: "This adds a console command. On hosts that run many apps side by side an app has no command line: " +
				"the command is ignored, and on PocketOne v0.0.1-alpha.18 and older the app doesn't start.",
			Fix:         "Put it in if ($app.rootCmd) { ... }. For work you ran with the command, add a route or a cronAdd job.",
			StartErrors: []string{"cannot read property 'addCommand' of undefined"}}
	})
}

func installerFunc(files []file) []Finding {
	assigned := func(f file, _, end int) bool { return assigns(f.code[end-1:]) }
	off := func(f file, end int) bool { return installerNulls.MatchString(f.code[end:f.exprEnd(end, true)]) }
	errs := []string{`cannot set "installerFunc"`}
	out := where(files, installerRe, func(f file, start, end int) bool {
		return assigned(f, start, end) && off(f, end) && !f.guarded(start, installerTest)
	}, func(file, []string) Finding {
		return Finding{ID: IDInstallerFunc, Severity: Check,
			What: "This turns off PocketBase's installer. On hosts that run many apps side by side there is no installer, " +
				"and on PocketOne v0.0.1-alpha.18 and older setting installerFunc stops the app from starting.",
			Fix:         "Put it in if (e.installerFunc) { ... }, with your event's name for e.",
			StartErrors: errs}
	})
	return append(out, where(files, installerRe, func(f file, start, end int) bool {
		return assigned(f, start, end) && !off(f, end) && !f.guarded(start, installerTest)
	}, func(file, []string) Finding {
		return Finding{ID: IDInstallerFunc, Severity: Blocks,
			What: "This sets an installer of the app's own. On hosts that run many apps side by side an app can only set " +
				"installerFunc to null; setting a function stops the app from starting.",
			Fix:         "Put it in if (e.installerFunc) { ... }, with your event's name for e.",
			StartErrors: errs}
	})...)
}

// guarded reports whether the code at offset at runs only when test (the member it uses) is there, or can't stop the
// app: after `test &&` or `test ?`, in an if on it, after `if (!test) return`, or in a try block.
func (f file) guarded(at int, test *regexp.Regexp) bool {
	for i := f.blockStart(at); i >= 0; i = f.blockStart(i) {
		if lastWord(strings.TrimRight(f.code[:i], " \t\r\n")) == "try" {
			return true
		}
	}
	for _, loc := range test.FindAllStringIndex(f.code[:at], -1) {
		next := strings.TrimLeft(f.code[loc[1]:], " \t\r\n")
		if (strings.HasPrefix(next, "&&") || strings.HasPrefix(next, "?") && !strings.HasPrefix(next, "?.")) && f.exprEnd(loc[1], true) > at {
			return true
		}
		open := strings.LastIndexByte(f.code[:loc[0]], '(')
		for open >= 0 && f.exprEndAll(open+1) < loc[0] {
			open = strings.LastIndexByte(f.code[:open], '(') // a pair that closed before the test
		}
		if open < 0 || lastWord(strings.TrimRight(f.code[:open], " \t\r\n")) != "if" {
			continue
		}
		end := f.exprEndAll(open + 1)
		cond := f.code[open+1 : min(end, len(f.code))]
		body, bodyEnd := f.statement(end + 1)
		missing := strings.HasSuffix(strings.TrimRight(f.code[open+1:loc[0]], " \t\r\n"), "!") || regexp.MustCompile(`[^!]==`).MatchString(cond)
		if !missing {
			if at < bodyEnd {
				return true
			}
			continue
		}
		if rest := strings.TrimLeft(f.code[bodyEnd:], " \t\r\n;"); strings.HasPrefix(rest, "else") {
			if s, e := f.statement(len(f.code) - len(rest) + len("else")); at >= s && at < e {
				return true
			}
		}
		if leaves.MatchString(f.code[body:bodyEnd]) && at >= bodyEnd && f.blockStart(at) >= 0 && f.exprEndAll(bodyEnd) > at {
			return true
		}
	}
	return false
}

var leaves = regexp.MustCompile(`\b(?:return|throw|continue|break)\b`)

// blockStart is the offset of the "{" around offset i, -1 for none.
func (f file) blockStart(i int) int {
	depth := 0
	for i--; i >= 0; i-- {
		switch f.code[i] {
		case '}':
			depth++
		case '{':
			if depth == 0 {
				return i
			}
			depth--
		}
	}
	return -1
}

// exprEndAll is where the bracket around offset i closes.
func (f file) exprEndAll(i int) int {
	for i < len(f.code) {
		if i = f.exprEnd(i, false); i < len(f.code) && (f.code[i] == ',' || f.code[i] == ';') {
			i++
			continue
		}
		break
	}
	return i
}

// statement is the span of the statement starting at or after i: a block or one expression.
func (f file) statement(i int) (int, int) {
	for i < len(f.code) && strings.IndexByte(" \t\r\n", f.code[i]) >= 0 {
		i++
	}
	if i >= len(f.code) {
		return len(f.code), len(f.code)
	}
	if f.code[i] == '{' {
		return i, min(f.exprEndAll(i+1)+1, len(f.code))
	}
	return i, f.exprEnd(i, true)
}
