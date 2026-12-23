// Package litestreamv1 is the litestream/v1 contract: the history Litestream records of an app's database, and putting
// the database back as it was at any moment in it. The dashboard, the CLI, agents and hooks reach it here.
//
// A wire contract at /api/_c/litestream/v1.
package litestreamv1

//go:generate go run pocketone.dev/ext/contracts/cmd/contractgen

import (
	"context"
	"time"

	"pocketone.dev/ext/extkit"
)

// Litestream is an app's recorded database history.
//
//contract:id litestream/v1
//contract:js hooks
//contract:title Database history
//contract:allows Restore the database to an earlier moment, which undoes later changes and restarts the app, and see how far back it can go
//contract:allows:read See how far back the database can be restored, and where its history is kept
type Litestream interface {
	// Status says how far back the database can be restored, where its history is kept and how big it is, and how the
	// last restore went.
	//
	//op: GET /
	Status(ctx context.Context, a extkit.Auth) (Status, error)

	// Restore puts the database back as it was at the given moment, which has to be inside the recorded history. The
	// app restarts to apply it. The database it replaces is kept until the next restore, and the history carries on, so
	// restoring to just before a restore puts back what it replaced. Uploaded files aren't touched.
	//
	//op: POST restore
	Restore(ctx context.Context, a extkit.Auth, in RestoreInput) (RestoreResult, error)
}

// Where the history is kept.
const (
	DestinationS3      = "s3"      // the app's own bucket
	DestinationStorage = "storage" // the server's storage
	DestinationLocal   = "local"   // the server's disk, in pb_data
)

// Status is the state of an app's history.
type Status struct {
	Window      *Window   `json:"window,omitempty"` // none until the first change is recorded
	Retention   string    `json:"retention"`        // how far back the history goes, e.g. "72h0m0s"
	Destination string    `json:"destination"`      // DestinationS3, DestinationStorage or DestinationLocal
	Label       string    `json:"label,omitempty"`  // the bucket or folder, for display
	Size        int64     `json:"size"`             // bytes of history
	Restoring   bool      `json:"restoring"`
	Last        *Restored `json:"last,omitempty"` // the last restore, if any
}

// Window is a span of time any moment of which can be restored.
type Window struct {
	Earliest time.Time `json:"earliest"`
	Latest   time.Time `json:"latest"`
}

// Restored is a finished restore.
type Restored struct {
	At    time.Time `json:"at"`              // the moment the database was put back to
	Done  time.Time `json:"done"`            // when; restoring to just before this puts back what it replaced
	Error string    `json:"error,omitempty"` // why it failed; the database wasn't changed
}

// RestoreInput is the moment to restore to.
type RestoreInput struct {
	At time.Time `json:"at"`
}

// RestoreResult says a restore was accepted.
type RestoreResult struct {
	Restoring bool   `json:"restoring"`
	Message   string `json:"message"`
}

// ErrNoHistory: the recorded history doesn't reach back to the moment asked for.
var ErrNoHistory = &extkit.Error{Code: "no_history", Message: "the recorded history doesn't reach back to that moment", Status: 422}

// ErrBusy: a restore is already running.
var ErrBusy = &extkit.Error{Code: "busy", Message: "a restore is already running", Status: 409}
