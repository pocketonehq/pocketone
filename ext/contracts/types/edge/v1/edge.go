// Package edgetypesv1 holds the edge record: one server of a fleet, as a control plane lists it. It isn't a contract:
// instance.watch/v1 streams these records and instance.resolve/v1 lists them.
package edgetypesv1

import "time"

// Edge is one edge of the fleet, as the stream sends it. A Remote of "edge:<ID>" or "edge:@<Name>" names it.
type Edge struct {
	ID          string    `json:"id"`   // the control plane's record id
	Name        string    `json:"name"` // the edge id, such as lax-1
	InternalURL string    `json:"internal_url,omitempty"`
	Region      string    `json:"region,omitempty"`
	Status      string    `json:"status,omitempty"`
	LastSeen    time.Time `json:"last_seen,omitzero"`
}
