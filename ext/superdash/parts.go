package superdash

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/router"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/security"

	"pocketone.dev/ext/extkit"
)

// A backup is uploaded in parts, because a request has limits: Cloudflare takes 100 MB on its Free and Pro plans, and the
// server gives a request 5 minutes. pages/upload.js sends them:
//
//	POST   {"name", "size"}   starts an upload: {"id", "part"}, part being the size to send at a time
//	PUT    ?id=&offset=       the next part: {"received"}. A 409 says where to go on from instead
//	GET    ?id=               {"received", "done", "message"}: after the last part the app saves the backup, which can take
//	                          longer than a request may
//	DELETE ?id=               gives it up
//
// What has arrived is kept in PocketBase's folder for temporary files, which it empties at each start and leaves out of
// backups.
const partsPath = HomePath + "backups/upload/parts"

const (
	partSize  = 32 << 20
	partsKept = 30 * time.Minute // since the last part
)

type uploads struct {
	mu   sync.Mutex // for the fields of every upload too
	byID map[string]*upload
}

type upload struct {
	owner, name, file string
	size, received    int64
	busy              bool // a part is being written, or the backup saved
	done              bool
	problem           string
	expires           *time.Timer
}

func (d *dash) partsRoutes(r *router.Router[*core.RequestEvent]) {
	for method, handler := range map[string]func(*core.RequestEvent) error{
		http.MethodPost: d.startUpload, http.MethodPut: d.takePart, http.MethodGet: d.uploadState, http.MethodDelete: d.dropUpload,
	} {
		r.Route(method, partsPath, handler).Bind(apis.BodyLimit(0), apis.RequireSuperuserAuth())
		// the setup page's: nobody is signed in there, and the setup link's token is in the Authorization header
		r.Route(method, setupPartsPath, handler).Bind(apis.BodyLimit(0), apis.RequireSuperuserAuth()).BindFunc(sameOrigin)
	}
}

func (d *dash) startUpload(e *core.RequestEvent) error {
	var asked struct {
		Name string `json:"name"`
		Size int64  `json:"size"`
	}
	if err := json.NewDecoder(io.LimitReader(e.Request.Body, 64<<10)).Decode(&asked); err != nil {
		return e.BadRequestError("", err)
	}
	if slices.Contains([]string{"", ".", ".."}, asked.Name) || asked.Name != filepath.Base(asked.Name) || asked.Size <= 0 {
		return e.BadRequestError("Choose a backup, a .zip file.", nil)
	}
	// PocketBase checks the name too, but only once it has the whole file
	fsys, err := e.App.NewBackupsFilesystem()
	if err != nil {
		return e.InternalServerError("The app can't open its storage for backups.", err)
	}
	defer fsys.Close()
	taken, err := fsys.Exists(asked.Name)
	if err != nil {
		return e.InternalServerError("The app can't read its storage for backups.", err)
	}
	if taken {
		return e.BadRequestError("There is a backup with this name.", nil)
	}

	dir := filepath.Join(e.App.DataDir(), core.LocalTempDirName)
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return e.InternalServerError("", err)
	}
	f, err := os.CreateTemp(dir, "superdash_upload_")
	if err != nil {
		return e.InternalServerError("", err)
	}
	if err := f.Close(); err != nil {
		return e.InternalServerError("", err)
	}
	id := security.RandomString(20)
	u := &upload{owner: e.Auth.Id, name: asked.Name, file: f.Name(), size: asked.Size}
	d.uploads.mu.Lock()
	defer d.uploads.mu.Unlock()
	if d.uploads.byID == nil {
		d.uploads.byID = map[string]*upload{}
	}
	d.uploads.byID[id] = u
	u.expires = time.AfterFunc(partsKept, func() { d.uploads.drop(id) })
	return e.JSON(http.StatusOK, map[string]any{"id": id, "part": partSize})
}

// drop forgets an upload and removes what has arrived of it. One that's busy keeps its file and gets more time.
func (us *uploads) drop(id string) {
	us.mu.Lock()
	defer us.mu.Unlock()
	u := us.byID[id]
	if u == nil {
		return
	}
	if u.busy {
		u.expires.Reset(partsKept)
		return
	}
	u.expires.Stop()
	delete(us.byID, id)
	_ = os.Remove(u.file) // gone already once the backup is saved
}

// find is the upload a request is about, with its id. The caller holds the lock.
func (us *uploads) find(e *core.RequestEvent) (string, *upload, error) {
	id := e.Request.URL.Query().Get("id")
	if u := us.byID[id]; u != nil && u.owner == e.Auth.Id {
		return id, u, nil
	}
	return "", nil, e.NotFoundError("The app no longer has the first part of this file. It may have restarted. Upload the file again.", nil)
}

func (d *dash) takePart(e *core.RequestEvent) error {
	offset, err := strconv.ParseInt(e.Request.URL.Query().Get("offset"), 10, 64)
	if err != nil {
		return e.BadRequestError("", err)
	}
	us := &d.uploads
	us.mu.Lock()
	_, u, err := us.find(e)
	if err != nil {
		us.mu.Unlock()
		return err
	}
	if received := u.received; u.busy || received == u.size || offset != received {
		us.mu.Unlock()
		return e.JSON(http.StatusConflict, map[string]any{"received": received})
	}
	u.busy = true
	u.expires.Reset(partsKept)
	us.mu.Unlock()

	want := min(partSize, u.size-offset)
	err = writePart(u.file, offset, want, e.Request.Body)

	us.mu.Lock()
	defer us.mu.Unlock()
	u.busy = false
	switch {
	case errors.Is(err, errPart):
		return e.BadRequestError("A part of the file didn't arrive whole.", err)
	case err != nil:
		return e.InternalServerError("The app couldn't store a part of the file. Its disk may be full.", err)
	}
	u.received += want
	if u.received == u.size {
		u.busy = true
		d.saveUpload(e, u)
	}
	return e.JSON(http.StatusOK, map[string]any{"received": u.received})
}

var errPart = errors.New("not the part that was expected")

// writePart writes the want bytes of a part at offset. A part that breaks off is sent again and overwrites this one.
func writePart(file string, offset, want int64, body io.Reader) error {
	f, err := os.OpenFile(file, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	in := &partReader{r: io.LimitReader(body, want+1)}
	n, err := io.Copy(io.NewOffsetWriter(f, offset), in)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if in.err != nil || (err == nil && n != want) {
		return fmt.Errorf("%w: %d of %d bytes: %w", errPart, n, want, in.err)
	}
	return err
}

// partReader keeps the error of reading, to tell it from one of writing.
type partReader struct {
	r   io.Reader
	err error
}

func (p *partReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	if err != nil && err != io.EOF {
		p.err = err
	}
	return n, err
}

// saveUpload hands the whole file to PocketBase's own upload, which checks and stores it, after this request.
func (d *dash) saveUpload(e *core.RequestEvent, u *upload) {
	// the request ends before this does
	as := &core.RequestEvent{App: e.App}
	as.Request = e.Request.Clone(context.Background())
	token := e.Request.Header.Get("Authorization") // the setup page's; loadSession takes it out of a dashboard page's
	if c, err := e.Request.Cookie(sessionCookie); err == nil && token == "" {
		token = c.Value
	}
	extkit.Go(e.App, "superdash: saving an uploaded backup", func(ctx context.Context) {
		problem := "The app couldn't save the backup."
		defer func() { // also after a panic
			_ = os.Remove(u.file)
			d.uploads.mu.Lock()
			defer d.uploads.mu.Unlock()
			u.busy, u.done, u.problem = false, problem == "", problem
			u.expires.Reset(partsKept)
		}()
		as.Request = as.Request.WithContext(ctx)
		f, err := os.Open(u.file)
		if err != nil {
			e.App.Logger().Error("superdash: an uploaded backup", "error", err)
			return
		}
		defer f.Close()
		res, err := d.uploadBackup(as, token, u.name, f)
		switch {
		case err != nil:
			e.App.Logger().Error("superdash: an uploaded backup", "error", err)
		case res.ok():
			problem = ""
		default:
			_, msg := linkProblem(res)
			problem = cmp.Or(res.wrong("file"), res.Message, msg)
		}
	})
}

func (d *dash) uploadState(e *core.RequestEvent) error {
	d.uploads.mu.Lock()
	defer d.uploads.mu.Unlock()
	_, u, err := d.uploads.find(e)
	if err != nil {
		return err
	}
	e.Response.Header().Set("Cache-Control", "no-store")
	return e.JSON(http.StatusOK, map[string]any{"received": u.received, "done": u.done, "message": u.problem})
}

func (d *dash) dropUpload(e *core.RequestEvent) error {
	d.uploads.mu.Lock()
	id, _, err := d.uploads.find(e)
	d.uploads.mu.Unlock()
	if err != nil {
		return err
	}
	d.uploads.drop(id)
	return e.NoContent(http.StatusNoContent)
}

// uploadBackup sends a file to PocketBase's upload of backups as it's read: it can be larger than memory.
func (d *dash) uploadBackup(e *core.RequestEvent, token, name string, file io.Reader) (answer, error) {
	pr, pw := io.Pipe()
	w := multipart.NewWriter(pw)
	copied := make(chan struct{})
	go func() {
		defer extkit.Recover(e.App, "superdash: a backup's upload")
		defer close(copied)
		defer pw.CloseWithError(io.ErrUnexpectedEOF) // after a panic the reader gets this; otherwise the pipe is closed already
		part, err := w.CreateFormFile("file", name)
		if err == nil {
			_, err = io.Copy(part, file)
		}
		if err == nil {
			err = w.Close()
		}
		pw.CloseWithError(err)
	}()
	res, err := d.api.send(e, request{method: http.MethodPost, path: "/api/backups/upload", token: token, contentType: w.FormDataContentType(), body: pr})
	pr.Close() // ends the copy when PocketBase refused before the end
	<-copied   // it reads file, which is the caller's
	return res, err
}
