package pocker

import (
	"strings"
	"testing"
	"time"
)

// $app.cron().setTimezone(zone), as PocketBase's types show it, sets the zone of the app's own cron jobs.
func TestCronSetTimezone(t *testing.T) {
	const ok = "\nrouterAdd('GET', '/ok', (e) => e.string(200, 'ok'))\n"
	for name, hook := range map[string]string{
		"loading":   `$app.cron().setTimezone(new Timezone("America/New_York"))`,
		"guarded":   `if ($app.cron) { const c = $app.cron(); c.setTimezone(new Timezone("America/New_York")) }`,
		"bootstrap": `onBootstrap((e) => { e.next(); $app.cron().setTimezone(new Timezone("America/New_York")) })`,
		"event app": `onBootstrap((e) => { e.next(); e.app.cron().setTimezone(new Timezone("America/New_York")) })`,
		"serve":     `$app.onServe().bindFunc((e) => { e.app.cron().setTimezone(new Timezone("America/New_York")); return e.next() })`,
	} {
		t.Run(name, func(t *testing.T) {
			// due only in the hour it is now in New York, which is never the hour it is in UTC
			zone, err := time.LoadLocation("America/New_York")
			if err != nil {
				t.Fatal(err)
			}
			hour := time.Now().In(zone).Format("15")
			running, _, err := startWithHook(t, hook+"\ncronAdd('local', '* "+strings.TrimPrefix(hour, "0")+" * * *', () => { $app.store().set('ran', true) })"+ok)
			if err != nil {
				t.Fatal(err)
			}
			if got := serves(t, running); got != "ok" {
				t.Fatalf("/ok: %q", got)
			}
			running.app.Cron().SetInterval(50 * time.Millisecond) // restarts it when it has started ticking
			running.app.Cron().Start()
			for end := time.Now().Add(15 * time.Second); running.app.Store().Get("ran") != true; time.Sleep(20 * time.Millisecond) {
				if time.Now().After(end) {
					t.Fatal("the job for New York's current hour didn't run")
				}
			}
		})
	}
}

// Without a zone the scheduler's next tick would panic and end the process every app shares.
func TestCronRefusesNoTimezone(t *testing.T) {
	for _, arg := range []string{"", "null", "undefined", `"America/New_York"`} {
		if _, _, err := startWithHook(t, `$app.cron().setTimezone(`+arg+`)`); err == nil {
			t.Errorf("setTimezone(%s): want it refused", arg)
		} else if !strings.Contains(err.Error(), "time") {
			t.Errorf("setTimezone(%s): %v, want an error about the time zone", arg, err)
		} else {
			t.Logf("setTimezone(%s): %v", arg, err)
		}
	}
	// a zone JS makes up is a valid one, or is refused; either way the scheduler still ticks
	running, _, err := startWithHook(t, `
		try { $app.cron().setTimezone({}) } catch {}
		try { $app.cron().setTimezone(new Timezone("nowhere")) } catch {}
		cronAdd("tick", "* * * * *", () => { $app.store().set("ran", true) })`)
	if err != nil {
		t.Fatal(err)
	}
	running.app.Cron().SetInterval(50 * time.Millisecond)
	running.app.Cron().Start()
	for end := time.Now().Add(15 * time.Second); running.app.Store().Get("ran") != true; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the scheduler stopped ticking")
		}
	}
}

// The rest of the scheduler stays hidden, wherever JS gets it from.
func TestCronStandInHasNothingElse(t *testing.T) {
	running, _, err := startWithHook(t, `
		const rest = ["add", "mustAdd", "remove", "removeAll", "jobs", "total", "start", "stop", "hasStarted", "setInterval", "cron"]
		const seen = (app) => rest.filter((n) => typeof app.cron()[n] !== "undefined").concat(Object.keys(app.cron()), typeof app.cron().setTimezone).join()
		const atLoad = seen($app)
		routerAdd("GET", "/ok", (e) => e.string(200, [atLoad, seen($app), seen(e.app)].join("|")))`)
	if err != nil {
		t.Fatal(err)
	}
	if got := serves(t, running); got != "function|function|function" {
		t.Fatalf("members besides setTimezone: %q", got)
	}
}
