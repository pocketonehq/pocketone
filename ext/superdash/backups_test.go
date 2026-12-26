package superdash_test

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"pocketone.dev/ext/devusers"
	"pocketone.dev/ext/superdash/superdashtest"
)

// backupKeys are the names of the app's backups.
func backupKeys(s *superdashtest.Site) []string {
	s.T.Helper()
	fsys, err := s.App.NewBackupsFilesystem()
	if err != nil {
		s.T.Fatal(err)
	}
	defer fsys.Close()
	files, err := fsys.List("")
	if err != nil {
		s.T.Fatal(err)
	}
	var out []string
	for _, f := range files {
		out = append(out, f.Key)
	}
	return out
}

func TestBackups(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super, user := s.SignedIn(devusers.SuperuserEmail), s.SignedIn(devusers.UserEmail)
	const at = "/_/backups/"
	s.Page(at, super, 200, []string{"No backups yet.", `href="/_/backups/new"`, "Automatic backups are off."}, []string{"data-busy", "<table"})

	// make one, with a name and without
	s.Page(at+"new", super, 200, []string{"a little slower", "Made for you when left empty"}, []string{"Back them up separately"})
	s.App.Settings().S3.Enabled = true
	s.Page(at+"new", super, 200, []string{"Back them up separately"}, nil)
	s.App.Settings().S3.Enabled = false
	page := s.Refused(s.Do("POST", at+"new", s.Form(at+"new", super).With("name", "<Bad>"), super), "end it with .zip")
	if !strings.Contains(page, `value="&lt;Bad&gt;"`) || !strings.Contains(page, `id="name-error"`) {
		t.Errorf("what was typed is gone:\n%s", page)
	}
	res := s.Do("POST", at+"new", url.Values{"name": {"first.zip"}}, super)
	s.Saved(res)
	s.Refused(s.Do("POST", at+"new", url.Values{"name": {"first.zip"}}, super), "There is a backup with this name.")
	s.Saved(s.Do("POST", at+"new", url.Values{"name": {""}}, super))
	var made []string
	for range 100 { // under -race one may take longer than the page waits
		if made = backupKeys(s); len(made) == 2 && !s.App.Store().Has(core.StoreKeyActiveBackup) {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if len(made) != 2 || !slices.Contains(made, "first.zip") {
		t.Fatalf("made %v", made)
	}
	s.Page(at, super, 200, []string{"<td>first.zip</td>", "B</td>", `href="/_/backups/restore?name=first.zip"`, ">pb_backup_"}, []string{"No backups yet.", ">Automatic<"})

	// download: the API's own address, with a token
	res = s.Do("GET", at+"download?name=first.zip", nil, super)
	to := res.Header.Get("Location")
	if !strings.HasPrefix(to, "/api/backups/first.zip?token=") {
		t.Fatalf("download: %d to %q", res.StatusCode, to)
	}
	res = s.Do("GET", to, nil, nil)
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := zip.NewReader(bytes.NewReader(b), int64(len(b))); err != nil || !strings.HasPrefix(res.Header.Get("Content-Disposition"), "attachment") {
		t.Errorf("the download: %d %v %v", res.StatusCode, err, res.Header)
	}

	// upload it under another name; this one is larger than PocketBase's usual limit for a request
	big := append(slices.Clone(b), make([]byte, 40<<20)...)
	s.Page(at+"upload", super, 200, []string{"checked", `enctype="multipart/form-data"`}, nil)
	s.Saved(s.Send(at+"upload", super, s.Form(at+"upload", super).Attach("file", "@big one.zip", big)))
	if !slices.Contains(backupKeys(s), "@big one.zip") {
		t.Errorf("uploaded: %v", backupKeys(s))
	}
	s.Refused(s.Send(at+"upload", super, s.Form(at+"upload", super).Attach("file", "first.zip", b)), "already exists")
	s.Refused(s.Send(at+"upload", super, s.Form(at+"upload", super).Attach("file", "text.zip", []byte("text"))), `id="file-error"`)
	s.Refused(s.Send(at+"upload", super, s.Form(at+"upload", super)), "Cannot be blank")

	// delete it
	del := at + "delete?name=" + url.QueryEscape("@big one.zip")
	s.Page(at, super, 200, []string{`href="/_/backups/delete?name=%40big%20one.zip"`}, nil)
	s.Page(del, super, 200, []string{"<strong>@big one.zip</strong>", "be undone"}, nil)
	s.Saved(s.Do("POST", del, url.Values{}, super))
	if slices.Contains(backupKeys(s), "@big one.zip") {
		t.Error("it's still there")
	}
	check(s, want{del, super, 404, nil, nil}, want{at + "restore?name=nope.zip", super, 404, nil, nil}, want{at + "download?name=nope.zip", super, 404, nil, nil})

	for _, p := range []string{"", "new", "upload", "settings", "delete?name=first.zip", "restore?name=first.zip", "download?name=first.zip"} {
		for _, method := range []string{"GET", "POST"} {
			if res := s.Do(method, at+p, url.Values{"confirm": {"first.zip"}}, user); res.StatusCode != 404 {
				t.Errorf("%s %s for a user: %d", method, p, res.StatusCode)
			}
		}
	}
	if !slices.Contains(backupKeys(s), "first.zip") {
		t.Error("a user deleted it")
	}
}

// A backup that takes a while goes on after the page has answered, and the logs say when it fails.
func TestSlowBackup(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	s.App.Settings().Logs.MaxDays = 1
	super := s.SignedIn(devusers.SuperuserEmail)
	finish, finished := make(chan struct{}), make(chan struct{})
	s.App.OnBackupCreate().BindFunc(func(e *core.BackupEvent) error {
		defer close(finished)
		<-finish
		return errors.New("the disk is full")
	})
	res := s.Do("POST", "/_/backups/new", url.Values{"name": {"slow.zip"}}, super)
	s.Saved(res)
	s.Page("/_/backups/", superdashtest.After(super, res), 200, []string{"The backup has started.", "data-busy"}, []string{"New backup"})
	s.Refused(s.Do("POST", "/_/backups/new", url.Values{"name": {"other.zip"}}, super), "Another backup or restore is running")
	close(finish)
	<-finished
	for range 50 {
		if !s.App.Store().Has(core.StoreKeyActiveBackup) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	s.Page("/_/backups/", super, 200, []string{"New backup"}, []string{"data-busy"})
	for range 100 { // logs are written every few seconds
		if n, err := s.App.CountLogs(dbx.NewExp("message LIKE '%slow.zip failed%the disk is full%'")); err != nil || n > 0 {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Error("the logs don't say that it failed")
}

func TestFailedBackup(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	s.App.OnBackupCreate().BindFunc(func(*core.BackupEvent) error { return http.ErrHandlerTimeout })
	s.Refused(s.Do("POST", "/_/backups/new", url.Values{"name": {"x.zip"}}, s.SignedIn(devusers.SuperuserEmail)), http.ErrHandlerTimeout.Error())
}

func TestRestore(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	if err := s.App.CreateBackup("old.zip"); err != nil {
		t.Fatal(err)
	}
	restored := make(chan string, 2)
	s.App.OnBackupRestore().BindFunc(func(e *core.BackupEvent) error { restored <- e.Name; return nil }) // doesn't go on to restart the test
	const at = "/_/backups/restore?name=old.zip"
	s.Page(at, super, 200, []string{"only backups you trust", "UNIX", "superusers, is replaced", "The app restarts.", "Migrations", "<code>data.db</code>", `data-copy="old.zip"`}, []string{"data-busy"})
	page := s.Refused(s.Do("POST", at, s.Form(at, super).With("confirm", "old"), super), "Type old.zip to restore it.")
	if !strings.Contains(page, `required value="old"`) {
		t.Errorf("what was typed is gone:\n%s", page)
	}
	res := s.Do("POST", at, s.Form(at, super).With("confirm", "old.zip"), super)
	if page := s.Body(res); res.StatusCode != 200 || !strings.Contains(page, "data-busy") || strings.Contains(page, `name="confirm"`) {
		t.Errorf("restore: %d\n%s", res.StatusCode, page)
	}
	select {
	case name := <-restored:
		if name != "old.zip" {
			t.Errorf("restored %q", name)
		}
	case <-time.After(20 * time.Second):
		t.Error("nothing was restored")
	}
}

func TestBackupSettings(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	const at = "/_/backups/settings"
	s.Page(at, super, 200, []string{`data-cron="0 0 * * *"`, `data-cron="0 0 * * 0"`, `data-cron="0 0 * * 1,3"`, `data-cron="0 0 1 * *"`, "@hourly", `name="backups.cronMaxKeep" `, "path-style"},
		[]string{"Test connection"})
	page := s.Refused(s.Do("POST", at, s.Form(at, super).With("backups.cron", "every <day>"), super), `id="backups.cron-error"`)
	if !strings.Contains(page, `value="every &lt;day&gt;"`) {
		t.Errorf("what was typed is gone:\n%s", page)
	}
	s.Refused(s.Do("POST", at, s.Form(at, super).With("backups.cron", "0 0 * * 0", "backups.cronMaxKeep", ""), super), `id="backups.cronMaxKeep-error"`)
	s.Refused(s.Do("POST", at, s.Form(at, super).With("backups.s3.enabled", "on", "backups.s3.secret", "hush"), super), `id="backups.s3.bucket-error"`)

	var puts int
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "PUT" {
			puts++
		}
		w.Header().Set("Content-Type", "application/xml")
		_, _ = io.WriteString(w, `<ListBucketResult></ListBucketResult>`)
	}))
	defer storage.Close()
	s.Saved(s.Do("POST", at, s.Form(at, super).With("backups.cron", "0 0 * * 0", "backups.cronMaxKeep", "7", "backups.s3.enabled", "on", "backups.s3.endpoint", storage.URL,
		"backups.s3.bucket", "b", "backups.s3.region", "r", "backups.s3.accessKey", "k", "backups.s3.secret", "hush", "backups.s3.forcePathStyle", "on"), super))
	now := s.App.Settings().Backups
	if now.Cron != "0 0 * * 0" || now.CronMaxKeep != 7 || !now.S3.Enabled || now.S3.Secret != "hush" || !now.S3.ForcePathStyle || now.S3.Bucket != "b" {
		t.Errorf("saved %+v", now)
	}
	s.Page(at, super, 200, []string{"Test connection", "Set. Type to replace it."}, []string{"hush"})
	test := url.Values{"action": {"test"}}
	if page := s.Body(s.Do("POST", at, test, super)); !strings.Contains(page, "It works.") || puts == 0 {
		t.Errorf("a storage that works, %d puts:\n%s", puts, page)
	}
	storage.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusForbidden) })
	if page := s.Body(s.Do("POST", at, test, super)); !strings.Contains(page, "Failed to test the S3 filesystem") || strings.Contains(page, "hush") {
		t.Errorf("a storage that refuses:\n%s", page)
	}
	s.Page("/_/backups/", super, 200, []string{`role="alert"`, "Failed to retrieve backup items", `href="/_/backups/settings"`}, []string{"No backups yet."})
	s.Saved(s.Do("POST", at, s.Form(at, super).With("backups.cron", ""), super))
	if now := s.App.Settings().Backups; now.Cron != "" || now.S3.Secret != "hush" {
		t.Errorf("turned off: %+v", now)
	}
}

// The list says when the next automatic backup is, and which ones were made by themselves.
func TestAutomaticBackups(t *testing.T) {
	t.Parallel()
	s := superdashtest.New(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	s.App.Settings().Backups.Cron = "30 2 * * *"
	next := time.Now().UTC().Truncate(24 * time.Hour).Add(2*time.Hour + 30*time.Minute)
	if !next.After(time.Now()) {
		next = next.Add(24 * time.Hour)
	}
	s.Page("/_/backups/", super, 200, []string{"Next automatic backup: " + next.Format("2006-01-02 15:04") + " UTC (every day at 02:30 UTC)", "None are kept yet."}, []string{"are off"})
	if err := s.App.CreateBackup("@auto_pb_backup_x.zip"); err != nil {
		t.Fatal(err)
	}
	s.Page("/_/backups/", super, 200, []string{"The last one was made on 20", ">Automatic</span>"}, []string{"None are kept yet."})
}

// A large upload goes through temporary files, on its way in and again when the page passes it on to the API. A real
// server removes the first ones; the second are ctx.pb()'s to remove.
func TestUploadLeavesNoFiles(t *testing.T) {
	s := superdashtest.New(t, nil)
	super := s.SignedIn(devusers.SuperuserEmail)
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	var big bytes.Buffer
	w := zip.NewWriter(&big)
	f, err := w.CreateHeader(&zip.FileHeader{Name: "data.db", Method: zip.Store})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.Write(make([]byte, 45<<20))
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	const at = "/_/backups/upload"
	s.Saved(s.Send(at, super, s.Form(at, super).Attach("file", "big.zip", big.Bytes())))
	left, err := filepath.Glob(filepath.Join(dir, "multipart-*"))
	if err != nil || len(left) != 1 { // the incoming request's own: this test has no server
		t.Errorf("left behind: %v %v", left, err)
	}
}
