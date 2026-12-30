package sandbox

import (
	"errors"
	"reflect"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/cron"
)

// PocketBase's types show $app.cron().setTimezone(new Timezone("America/New_York")). The scheduler stays hidden: a
// function JS adds to it would run on another goroutine (cronAdd is the way to add a job), and JS could stop it, tick it
// every nanosecond or remove the platform's jobs. $app.cron() gives JS a stand-in that sets the zone.

// cronStandIn is what $app.cron() returns to JS.
type cronStandIn struct{ cron *cron.Cron }

// SetTimezone sets the zone the app's cron expressions are read in. The scheduler panics on its next tick when it has
// none, which would end the process every app shares, so a missing zone is refused.
func (c *cronStandIn) SetTimezone(zone *time.Location) error {
	if zone == nil {
		return errors.New(`$app.cron().setTimezone needs a time zone, such as new Timezone("America/New_York")`)
	}
	c.cron.SetTimezone(zone)
	return nil
}

var appType = reflect.TypeOf((*core.App)(nil)).Elem()

// ReplaceMethod implements js.Replacer.
func (s *Sandbox) ReplaceMethod(t reflect.Type, m reflect.Method) func(recv any) any {
	if m.Name != "Cron" || !t.Implements(appType) {
		return nil
	}
	return func(recv any) any {
		return func() *cronStandIn { return &cronStandIn{recv.(core.App).Cron()} }
	}
}

// missingCronMethods are the scheduler's methods the stand-in doesn't have, for the app's types.
func missingCronMethods() []string {
	have, all := reflect.TypeOf(&cronStandIn{}), reflect.TypeOf(&cron.Cron{})
	var out []string
	for i := 0; i < all.NumMethod(); i++ {
		if n := all.Method(i).Name; !hasMethod(have, n) {
			out = append(out, n)
		}
	}
	return out
}

func hasMethod(t reflect.Type, name string) bool {
	_, ok := t.MethodByName(name)
	return ok
}
