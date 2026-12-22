package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const pbFixture = `/**
 * The running app.
 *
 * @group PocketBase
 */
declare var $app: PocketBase

interface PocketBase extends excludeHooks<core.App>{}

/** @group PocketBase */declare function onRecordCreate(handler: (e: core.RecordEvent) => void, ...tags: string[]): void

/**
 * Registers a cron job.
 */
declare function cronAdd(
  jobId: string,
  handler: () => void,
): void;

declare namespace $dbx {
  let _in: dbx._in
  export { _in as in }
  export let and: dbx.and
}

interface Collection extends core.Collection{
  type: "base"
} // merge
/** Collection model class. */
declare class Collection implements core.Collection {
  constructor(data?: Partial<Collection>)
}

declare namespace core {
 /**
  * Record is a row. See [App.FindRecordById].
  */
 interface Record extends _t001 {
  [key:string]: any;
  /**
   * GetString returns a value as a string.
   */
  getString(key: string): string
 }
 type _t001 = BaseModel
 interface Record {
  /**
   * Collection returns the record's collection.
   */
  collection(): (Collection)
 }
 interface BaseModel {
  id: string
 }
 interface RecordEvent {
  record?: Record
 }
 interface App {
  /**
   * OnRecordCreate is triggered before a record is created.
   */
  onRecordCreate(...tags: string[]): void
 }
}

declare namespace dbx {
 interface Expression {
 }
 interface and {
  /**
   * And joins expressions with AND.
   */
  (...exps: Expression[]): Expression
 }
 interface _in {
  /**
   * In checks membership.
   */
  (col: string, ...values: any[]): Expression
 }
}
`

func TestParsePBTypes(t *testing.T) {
	api := parsePBTypes(pbFixture)

	if len(api.Vars) != 1 || api.Vars[0].Name != "$app" || api.Vars[0].Type != "PocketBase" {
		t.Fatalf("vars = %+v", api.Vars)
	}
	if len(api.Hooks) != 1 || api.Hooks[0].Sig.Name != "onRecordCreate" {
		t.Fatalf("hooks = %+v", api.Hooks)
	}
	if len(api.Funcs) != 1 || api.Funcs[0].Sig.Name != "cronAdd" || len(api.Funcs[0].Sig.Params) != 2 {
		t.Fatalf("funcs = %+v", api.Funcs)
	}
	if len(api.Classes) != 1 || api.Classes[0].Implements != "core.Collection" || len(api.Classes[0].Ctors) != 1 {
		t.Fatalf("classes = %+v", api.Classes)
	}
	for _, tt := range api.Top {
		if tt.Name == "Collection" {
			t.Error("a class's merge interface listed as a type")
		}
	}

	// $dbx members resolve to the Go functions they are, renames applied
	got := map[string]apiEntry{}
	for _, e := range api.Members["$dbx"] {
		got[e.Path] = e
	}
	if e := got["$dbx.and"]; !e.Sig.Method || e.Doc.Summary != "And joins expressions with AND." || api.EntryNS["$dbx.and"] != "dbx" {
		t.Errorf("$dbx.and = %+v", e)
	}
	if e := got["$dbx.in"]; !e.Sig.Method || len(e.Sig.Params) != 2 {
		t.Errorf("$dbx.in = %+v", e)
	}

	// interface blocks of one type merge; embeds come through the alias
	rec := api.NS["core"]["Record"]
	if rec == nil || len(rec.Fields) != 2 || rec.Doc.Summary == "" || len(rec.Extends) != 1 {
		t.Fatalf("core.Record = %+v", rec)
	}
	if api.NS["dbx"]["and"].Call == nil {
		t.Error("dbx.and not read as a function")
	}

	if h := api.typeHTML("core", "Array<Record>|null"); !strings.Contains(h, `<a href="/docs/reference/javascript/pocketbase/core/records#corerecord">Record</a>`) ||
		strings.Contains(h, "|") || !strings.Contains(h, "&lt;") {
		t.Errorf("typeHTML = %s", h)
	}
	if d := api.docLinks("core", "See [App.FindRecordById] and [link](x) and `a[i]`."); !strings.Contains(d, "[`App.findRecordById`](/docs/reference/javascript/pocketbase/core#coreapp)") ||
		!strings.Contains(d, "[link](x)") || !strings.Contains(d, "`a[i]`") {
		t.Errorf("docLinks = %s", d)
	}

	page := pbGlobalsPage(api, nil)
	for _, want := range []string{"### $app", "### $dbx.and()", "### cronAdd()", "## Hooks", "`onRecordCreate(handler, ...tags)`",
		"`onRecordCreate` is triggered before a record is created.", "### Collection"} {
		if !strings.Contains(page, want) {
			t.Errorf("globals page lacks %q", want)
		}
	}
	ns := pbNSPage(api, "core", nil, "records")
	for _, want := range []string{"## core.Record", "Has everything", "corebasemodel", "`getString()`", "`collection()`"} {
		if !strings.Contains(ns, want) {
			t.Errorf("core page lacks %q", want)
		}
	}
}

// TestJSDocName: a doc comment that starts with the Go name reads with the JS name.
func TestJSDocName(t *testing.T) {
	for _, c := range []struct {
		doc, name string
		method    bool
		want      string
	}{
		{"RandomString generates a string.", "randomString", true, "`randomString()` generates a string."},
		{"Collection returns the collection.", "collection", true, "`collection()` returns the collection."},
		{"OnRecordCreate is triggered.", "onRecordCreate", false, "`onRecordCreate` is triggered."},
		{"Returns the id.", "pk", true, "Returns the id."},
		{"", "x", true, ""},
	} {
		if got := jsDocName(c.doc, c.name, c.method); got != c.want {
			t.Errorf("jsDocName(%q) = %q, want %q", c.doc, got, c.want)
		}
	}
}

// TestPBExamples: an example lands under its entry, Go-only methods are left out, and an example whose heading names
// no entry fails.
func TestPBExamples(t *testing.T) {
	root := t.TempDir()
	raw, err := os.ReadFile(filepath.Join("..", "..", pbTypesFile))
	if err != nil {
		t.Skip("no types.d.ts")
	}
	for name, body := range map[string]string{pbTypesFile: string(raw),
		pbExamplesFile: "## core.Record\n\n```js\nrecordExample()\n```\n\n## $security.randomString()\n\n```js\nrandomExample()\n```\n\n## onRecordCreate\n\n```js\nhookExample()\n```\n"} {
		os.MkdirAll(filepath.Join(root, filepath.Dir(name)), 0o755)
		os.WriteFile(filepath.Join(root, name), []byte(body), 0o644)
	}
	pages, _, err := pbJSPages(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	glob, rec := pages[pbJSURL], pages[pbNSURL("core/records")]
	for page, want := range map[*string]string{&glob: "randomExample()", &rec: "recordExample()"} {
		if !strings.Contains(*page, want) {
			t.Errorf("no %s", want)
		}
	}
	if !strings.Contains(glob, "### onRecordCreate\n\n```js\nhookExample()") {
		t.Error("the hook example isn't under its own heading")
	}
	if strings.Contains(rec, "`postScan()`") || strings.Contains(rec, "`tableName()`") {
		t.Error("a Go-only method is listed")
	}

	os.WriteFile(filepath.Join(root, pbExamplesFile), []byte("## core.NoSuchType\n\n```js\nx()\n```\n"), 0o644)
	if _, _, err := pbJSPages(root, nil); err == nil || !strings.Contains(err.Error(), "core.NoSuchType") {
		t.Errorf("an example for no entry: err = %v", err)
	}
}
