package vacuum

import (
	"context"
	"net/http"
	"path/filepath"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"pocketone.dev/ext/extkit"
)

// runWait is how long a run started from the dashboard page is waited for before it's left to finish by itself.
const runWait = 5 * time.Second

// database is one database's size on the disk, with its WAL, and the free space inside it.
type database struct {
	File string `json:"file"`
	Size int64  `json:"size"`
	Free int64  `json:"free"`
}

type pageState struct {
	Databases []database `json:"databases"`
	Running   bool       `json:"running"`
}

// bindPage serves the dashboard page's own API: the databases' sizes, and compacting them now.
func (v *appVacuum) bindPage(se *core.ServeEvent) {
	g := extkit.ExtRoutes(se, Name)
	g.GET("", extkit.ExtJSON(func(*core.RequestEvent) (any, error) {
		out := pageState{Running: v.running()}
		for _, d := range []struct {
			file string
			db   dbx.Builder
		}{{"data.db", v.app.DB()}, {"auxiliary.db", v.app.AuxDB()}} {
			total, err := size(filepath.Join(v.app.DataDir(), d.file))
			if err != nil {
				return nil, err
			}
			_, free, err := space(d.db)
			if err != nil {
				return nil, err
			}
			out.Databases = append(out.Databases, database{File: d.file, Size: total, Free: free})
		}
		return out, nil
	}))
	g.POST("/run", extkit.ExtJSON(func(*core.RequestEvent) (any, error) {
		if !v.begin() {
			return nil, &extkit.Error{Code: "busy", Message: "The databases are being compacted already.", Status: http.StatusConflict}
		}
		done := make(chan struct{})
		extkit.Go(v.app, "vacuum now", func(context.Context) {
			defer close(done)
			v.runOnce()
		})
		select {
		case <-done:
		case <-time.After(runWait):
		}
		return map[string]bool{"running": v.running()}, nil
	}))
}

func (v *appVacuum) running() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.busy
}
