package superdash_test

import (
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/superdash/superdashtest"
)

// The plugin the pocketone-superdash skill teaches from works as it's written there.
func TestSkillExample(t *testing.T) {
	t.Parallel()
	skill, err := os.ReadFile("../../agent/skills/pocketone-superdash/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	_, example, _ := strings.Cut(string(skill), "\n## A whole plugin\n")
	example, _, _ = strings.Cut(example, "\n## ")
	files := regexp.MustCompile("(?s)```\\w+\n(?://|<!--) (\\S+)(?: -->)?\n(.*?)```").FindAllStringSubmatch(example, -1)
	if len(files) != 8 {
		t.Fatalf("%d files in the example", len(files))
	}
	s := superdashtest.New(t, nil)
	for _, f := range files {
		s.Write("orders/"+f[1], f[2])
	}
	orders := core.NewBaseCollection("orders")
	orders.Fields.Add(&core.TextField{Name: "customer", Required: true, Max: 40}, &core.NumberField{Name: "total"}, &core.SelectField{Name: "state", Values: []string{"new", "sent"}})
	if err := s.App.Save(orders); err != nil {
		t.Fatal(err)
	}
	super, user := s.SignedIn(devusers.SuperuserEmail), s.SignedIn(devusers.UserEmail)
	s.Page("/_/orders", super, 200, []string{">Shop</a>", "<h1>Orders</h1>", "No orders yet."}, nil)
	var ids []string
	for _, name := range []string{"Ann <b>", "Bo"} {
		r := core.NewRecord(orders)
		r.Load(map[string]any{"customer": name, "total": 12, "state": "new"})
		if err := s.App.Save(r); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, r.Id)
	}
	at := "/_/orders/" + ids[0]
	s.Page("/_/orders", super, 200, []string{"Ann &lt;b&gt;", "$12.00", "2 orders", `href="` + at + `"`}, []string{"Ann <b>", "undefined"})
	s.Page("/_/orders?q=o&sort=total&page=1", super, 200, []string{`aria-sort="ascending"`, `<input type="hidden" name="sort" value="total">`, `href="?q=o"`}, nil)
	s.Page("/_/orders?q=bo&state=new", super, 200, []string{"1 order<", ">Bo<"}, []string{"Ann"})
	s.Page("/_/orders?state=sent", super, 200, []string{"No orders match."}, nil)
	s.Page("/_/orders", user, 404, nil, nil)
	s.Page("/_/orders/nope", super, 404, nil, nil)
	s.Page(at, super, 200, []string{"<h1>Ann &lt;b&gt;</h1>", at + "/delete"}, nil)

	send := func(path string, form url.Values) string { return s.Body(s.Do("POST", path, form, super)) }
	open := s.Form(at, super).With("total", "14", "state", "sent")
	s.Refused(s.Do("POST", at, s.Form(at, super).With("total", "lots"), super), "This must be a number.")
	if long := strings.Repeat("x", 41); !strings.Contains(send(at, s.Form(at, super).With("customer", long)), long) {
		t.Error("a refusal loses what was typed")
	}
	s.Saved(s.Do("POST", at, s.Form(at, super).With("customer", "Cy", "total", "13.5"), super))
	if r, _ := s.App.FindRecordById("orders", ids[0]); r.GetString("customer") != "Cy" || r.GetFloat("total") != 13.5 {
		t.Errorf("saved %v", r)
	}
	s.Refused(s.Do("POST", at, open, super), "Someone else changed this")

	s.Page(at+"/delete", super, 200, []string{"Delete the order of <strong>Cy</strong>?"}, nil)
	s.Do("POST", at+"/delete", s.Form(at+"/delete", super).With(), super)
	if _, err := s.App.FindRecordById("orders", ids[0]); err == nil {
		t.Error("it isn't deleted")
	}

	// what it says about allow
	allow := func(rule string) {
		s.Write("orders/+plugin.ts", "export default { menu: [{ heading: 'Shop', tabs: [{ label: 'Orders' }] }], allow: (ctx) => "+rule+" }")
	}
	allow("ctx.auth.isSuperuser() || ctx.auth.collection().name === 'users'")
	s.Page("/_/orders/", super, 200, nil, nil)
	orders.ListRule = types.Pointer("customer = 'Bo'") // the API rules still say what an allowed account sees
	if err := s.App.Save(orders); err != nil {
		t.Fatal(err)
	}
	s.Page("/_/orders/", user, 200, []string{">Bo<", "1 order<"}, nil)
	allow("ctx.auth.collection().name === 'users'")
	s.Page("/_/orders/", super, 404, nil, nil)
}
