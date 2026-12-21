package main

import (
	"path"
	"strings"
	"testing"
)

// TestSidebar: a nav of its own folds in under its landing page's link without its title, back link and Home; a
// nested nav (Stripe in Billing) is a group with only its own pages, or a plain link when it has none; a heading with
// nothing under it is dropped.
func TestSidebar(t *testing.T) {
	dir := path.Dir(tocFile)
	out := map[string]string{
		tocFile: "# Billing\n\n- [Billing](/docs/billing)\n- [Hooks](/docs/hooks)\n",
		dir + "/toc-billing.md": "# Billing\n\n- [← PocketOne docs](/docs)\n- [Home](/docs/billing)\n\n# Guides\n\n- [Checkout](/docs/billing/checkout)\n\n" +
			"# Processors\n\n- [Stripe](/docs/billing/stripe)\n- [Creem](/docs/billing/creem)\n\n# Empty\n",
		dir + "/toc-stripe.md": "# Stripe\n\n- [← Billing](/docs/billing)\n- [Home](/docs/billing/stripe)\n- [Checkout](/docs/billing/checkout)\n- [Webhooks](/docs/billing/stripe/webhooks)\n",
		dir + "/toc-creem.md":  "# Creem\n\n- [← Billing](/docs/billing)\n- [Home](/docs/billing/creem)\n- [Checkout](/docs/billing/checkout)\n",
	}
	for name := range sectionLanding {
		out[dir+"/toc-"+name+".md"] = "# " + name + "\n"
	}
	m := &manifest{trees: []*docsTree{
		{Name: "billing", mount: "/docs/billing", nav: "x"},
		{Name: "stripe", mount: "/docs/billing/stripe", nav: "x"},
		{Name: "creem", mount: "/docs/billing/creem", nav: "x"},
	}}
	got, err := sidebar(t.TempDir(), m, out)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<h1>Billing</h1>`,
		`<details data-group="/docs/billing"><summary><a href="/docs/billing">Billing</a></summary>`,
		`<p class="nav-heading">Guides</p>`,
		`<details data-group="/docs/billing/stripe"><summary><a href="/docs/billing/stripe">Stripe</a></summary>`,
		`<li><a href="/docs/billing/stripe/webhooks">Webhooks</a></li>`,
		`<li><a href="/docs/billing/creem">Creem</a></li>`,
		`<li><a href="/docs/hooks">Hooks</a></li>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in:\n%s", want, got)
		}
	}
	for _, not := range []string{"PocketOne docs", ">Home<", "Empty", `data-group="/docs/billing/creem"`} {
		if strings.Contains(got, not) {
			t.Errorf("%q shouldn't be in:\n%s", not, got)
		}
	}
	if strings.Count(got, `href="/docs/billing/checkout"`) != 1 {
		t.Errorf("a nested nav repeated its outer nav's page:\n%s", got)
	}
}

// TestSidebarDuplicates: a page linked twice in the sidebar, from two navs or one, fails site/sync.
func TestSidebarDuplicates(t *testing.T) {
	ok := `<li><a href="/docs/a">A</a></li><li><a href="/docs/b">B</a></li>`
	if err := sidebarDuplicates(ok); err != nil {
		t.Errorf("distinct links: %v", err)
	}
	dup := `<li><a href="/docs/extensions/apis">Extension APIs</a></li><li><a href="/docs/extensions/apis">Extension APIs</a></li>`
	if err := sidebarDuplicates(dup); err == nil || !strings.Contains(err.Error(), "/docs/extensions/apis") {
		t.Errorf("duplicate link: err = %v, want one naming /docs/extensions/apis", err)
	}
}
