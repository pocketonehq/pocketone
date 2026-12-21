// Package sourcev1 is the instance.source/v1 contract: where a multisite host's instance records
// (pocketone.dev/ext/contracts/types/instance/v1) come from. The default source is the host's instances file
// (ext/multisite); a control plane's mirror (ext/mothership) provides it instead.
package sourcev1

//go:generate go run pocketone.dev/ext/contracts/cmd/contractgen

import (
	"context"

	"pocketone.dev/ext/contracts/types/instance/v1"
)

// Source provides the instances a host serves.
//
//contract:id instance.source/v1
type Source interface {
	// Snapshot returns the full current list of instances.
	Snapshot(ctx context.Context) ([]instancetypesv1.Instance, error)

	// Watch streams changes after the snapshot until ctx is done. Sources that never change may return a nil channel.
	Watch(ctx context.Context) (<-chan instancetypesv1.Change, error)
}
