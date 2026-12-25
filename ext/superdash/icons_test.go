package superdash_test

import (
	"strings"
	"testing"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/superdash/superdashtest"
)

// A page has each icon it shows once, whatever plugin asked for it and however often.
func TestIcons(t *testing.T) {
	t.Parallel()
	own := `<svg viewBox="0 0 24 24"><path d="M1 1h22"/></svg>`
	s := superdashtest.New(t, nil,
		plugin{"ext-named", "named", map[string]string{
			"+plugin.ts": `export default { menu: [{ heading: 'Named', icon: 'rocket', tabs: [{ label: 'Rows' }] }] }`,
			"index.ets":  `<% const ui = require('ui') %><%- ui.table({ columns: ['Name', { label: 'Remove', end: true }], rows: [1, 2, 3].map((n) => ['Row ' + n, ui.button({ icon: 'trash-2', title: 'Remove ' + n })]) }) %><%- ui.icons('pin') %>`,
			"bad.ets":    `<%- require('ui').icon('no-such-icon') %>`,
		}},
		plugin{"ext-drawn", "drawn", map[string]string{"+plugin.ts": `export default { menu: [{ heading: 'Drawn', icon: '` + own + `', tabs: [{ label: 'Own' }] }] }`, "index.ets": ""}},
		plugin{"ext-wrong", "wrong", map[string]string{"+plugin.ts": `export default { menu: [{ heading: 'Wrong', icon: 'no-such-icon', tabs: [{ label: 'Wrong' }] }] }`, "index.ets": ""}},
		plugin{"ext-none", "none", map[string]string{"+plugin.ts": `export default { menu: [{ heading: 'None', tabs: [{ label: 'None' }] }] }`, "index.ets": ""}},
	)
	super := s.SignedIn(devusers.SuperuserEmail)
	page := s.Page("/_/named/", super, 200, []string{
		`aria-current="page">Named</a><svg class="icon" aria-hidden="true"><use href="#i-rocket">`,
		`<symbol id="i-rocket" viewBox="0 0 24 24">`, `<symbol id="i-pin" `,
		`>Drawn</a><svg class="icon" aria-hidden="true" viewBox="0 0 24 24"><path d="M1 1h22"/></svg>`,
		`>Wrong</a><svg class="icon" aria-hidden="true"><use href="#i-puzzle">`, `>None</a><svg class="icon" aria-hidden="true"><use href="#i-puzzle">`,
		`<button class="button icon-only" aria-label="Remove 2" title="Remove 2">`,
	}, []string{"no-such-icon"})
	for name, n := range map[string]int{"trash-2": 3, "puzzle": 2, "rocket": 1} {
		if got := strings.Count(page, `<use href="#i-`+name+`"`); got != n {
			t.Errorf("%s is shown %d times, want %d", name, got, n)
		}
		if got := strings.Count(page, `<symbol id="i-`+name+`"`); got != 1 {
			t.Errorf("%s is drawn %d times", name, got)
		}
	}
	if strings.Count(page, `<svg class="sprite"`) != 1 {
		t.Error("the page doesn't have one sprite")
	}
	s.Page("/_/named/bad", super, 500, []string{"Something went wrong"}, nil)
}
