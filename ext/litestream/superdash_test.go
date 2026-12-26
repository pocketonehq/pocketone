package litestream_test

import (
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/litestream"
	"pocketone.dev/ext/settings"
	"pocketone.dev/ext/superdash/superdashtest"
)

const page = "/_/litestream/"

// The page's restore: the history's window, a form, a page that asks, and the app told to restart.
func TestSuperdashRestore(t *testing.T) {
	s := superdashtest.New(t, nil, settings.New(), litestream.New(litestream.Config{}))
	restarts := make(chan struct{}, 1)
	s.App.OnTerminate().Bind(&hook.Handler[*core.TerminateEvent]{Priority: -99999, Func: func(e *core.TerminateEvent) error {
		if !e.IsRestart {
			return e.Next()
		}
		restarts <- struct{}{}
		return errors.New("a restart would replace the test's process")
	}})
	super := s.SignedIn(devusers.SuperuserEmail)

	if _, err := s.App.DB().NewQuery("CREATE TABLE notes (title TEXT)").Execute(); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(20 * time.Second); !strings.Contains(s.Body(s.Do("GET", page, nil, super)), "back to any second from"); {
		if time.Now().After(deadline) {
			t.Fatal("no history after 20 s")
		}
		time.Sleep(200 * time.Millisecond)
	}
	s.Page(page, super, 200, []string{"on the server&#39;s disk", "not uploaded files", `name="at"`, `step="1"`, "Keep the history in my own S3 bucket"}, []string{"isn't built yet", "Last restore"})

	// the last restore, with the moment just before it
	last := func(l litestream.LastRestore) {
		t.Helper()
		b, err := json.Marshal(l)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(s.App.DataDir(), litestream.DirName, "last-restore.json"), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	done := time.Now().Add(time.Minute).Truncate(time.Second)
	last(litestream.LastRestore{At: done.Add(-time.Hour), RestoredAt: done})
	before := done.Add(-time.Second).UTC().Format("2006-01-02T15:04:05")
	s.Page(page, super, 200, []string{"on " + done.UTC().Format("2006-01-02 15:04:05") + " UTC", `href="?at=` + before + `"`}, nil)
	s.Page(page+"?at="+before, super, 200, []string{`value="` + before + `"`}, nil)
	last(litestream.LastRestore{At: done, RestoredAt: done.Add(-time.Hour)}) // from before the history
	s.Page(page, super, 200, []string{"Last restore"}, []string{"just before it"})
	last(litestream.LastRestore{At: done, RestoredAt: done, Error: "no <room>"})
	s.Page(page, super, 200, []string{"failed: no &lt;room&gt;"}, []string{"just before it", "<room>"})

	time.Sleep(2 * time.Second) // so a whole second is inside the history
	at := time.Now().Add(-500 * time.Millisecond).UTC().Format("2006-01-02T15:04:05")
	ask := page + "restore?at=" + at
	s.Page(ask, super, 200, []string{strings.Replace(at, "T", " ", 1) + " UTC", "The app restarts", "Uploaded files stay as they are."}, nil)
	s.Refused(s.Do("GET", page+"restore?at=soon", nil, super), "Pick the date and time")
	s.Refused(s.Do("POST", page+"restore?at=2000-01-01T00:00", url.Values{}, super), "istory starts")
	select {
	case <-restarts:
		t.Fatal("restarted without a restore")
	default:
	}
	user := s.SignedIn(devusers.UserEmail)
	s.Page(page, user, 404, nil, nil)
	s.Page(ask, user, 404, nil, nil)

	res := s.Do("POST", ask, url.Values{}, super)
	if body := s.Body(res); res.StatusCode != 200 || !strings.Contains(body, "data-restoring") {
		t.Fatalf("status %d\n%s", res.StatusCode, body)
	}
	select {
	case <-restarts:
	case <-time.After(10 * time.Second):
		t.Fatal("the app wasn't restarted")
	}
	if _, err := os.Stat(filepath.Join(s.App.DataDir(), litestream.DirName, "pending.db")); err != nil {
		t.Fatalf("nothing staged: %v", err)
	}
	s.Page(page, super, 200, []string{"data-restoring", "/litestream/restoring."}, []string{`name="at"`})
}

func TestSuperdashSettings(t *testing.T) {
	s := superdashtest.New(t, nil, settings.New(), litestream.New(litestream.Config{}))
	super := s.SignedIn(devusers.SuperuserEmail)
	const secret = "very-secret"
	if err := litestream.SaveSettings(s.App, litestream.Settings{S3: litestream.S3Settings{Bucket: "old", Secret: secret}}); err != nil {
		t.Fatal(err)
	}
	s.Page(page, super, 200, []string{"Set. Type to replace it.", `value="old"`}, []string{secret})
	s.Saved(s.Do("POST", page, s.Form(page, super).With("bucket", "new"), super))
	if got, err := litestream.LoadSettings(s.App); err != nil || got.S3.Bucket != "new" || got.S3.Secret != secret {
		t.Fatalf("saved %+v, %v", got, err)
	}

	again := s.Refused(s.Do("POST", page, s.Form(page, super).With("enabled", "on", "region", "<b>eu", "secret", "another"), super), "issing S3 endpoint")
	if form := superdashtest.ReadForm(t, again).Values; form.Get("region") != "<b>eu" || form.Get("enabled") != "on" || strings.Contains(again, "another") {
		t.Fatalf("shown again: %v", form)
	}
	if got, _ := litestream.LoadSettings(s.App); got.S3.Enabled || got.S3.Secret != secret {
		t.Fatalf("a refused form was saved: %+v", got)
	}

	// storage that can't be opened still leaves the settings to fix it with
	s.App.OnFilesystemCreate().BindFunc(func(e *core.FilesystemCreateEvent) error {
		if e.Kind == litestream.Kind {
			return errors.New("no such bucket")
		}
		return e.Next()
	})
	s.Page(page, super, 200, []string{"The history can't be read", `name="bucket"`}, []string{`name="at"`})
}

// A history in the app's own bucket is a backup: the home page doesn't ask for one.
func TestSuperdashHome(t *testing.T) {
	s := superdashtest.New(t, nil, settings.New(), litestream.New(litestream.Config{}))
	s.App.Settings().Backups.Cron = ""
	super := s.SignedIn(devusers.SuperuserEmail)
	s.Page("/_/", super, 200, []string{"Schedule backups"}, nil)
	if err := litestream.SaveSettings(s.App, litestream.Settings{S3: litestream.S3Settings{Enabled: true, Bucket: "b", Region: "r", Endpoint: "http://127.0.0.1:1", AccessKey: "k", Secret: "s"}}); err != nil {
		t.Fatal(err)
	}
	s.Page("/_/", super, 200, nil, []string{"Schedule backups"})
}
