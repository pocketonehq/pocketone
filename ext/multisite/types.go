package multisite

import (
	gatev1 "pocketone.dev/ext/contracts/gate/v1"
	wrapv1 "pocketone.dev/ext/contracts/http/wrap/v1"
	sourcev1 "pocketone.dev/ext/contracts/instance/source/v1"
	runtimev1 "pocketone.dev/ext/contracts/runtime/v1"
	tlsv1 "pocketone.dev/ext/contracts/tls/v1"
	"pocketone.dev/ext/contracts/types/instance/v1"
)

// The instance record and the host's extension points are contracts (ext/contracts); these are their names here.
type (
	// Instance is one app a host serves: instance.source/v1's record.
	Instance   = instancetypesv1.Instance
	Access     = instancetypesv1.Access
	Superuser  = instancetypesv1.Superuser
	Blocked    = instancetypesv1.Blocked
	ChangeKind = instancetypesv1.ChangeKind
	Change     = instancetypesv1.Change
	Limits     = instancetypesv1.Limits
	ByteSize   = instancetypesv1.ByteSize

	// InstanceSource provides the instances: instance.source/v1.
	InstanceSource = sourcev1.Source

	// Gate admits requests: gate/v1.
	Gate             = gatev1.Gate
	ClientIPResolver = gatev1.ClientIPResolver

	// TLSProvider supplies the main listener's TLS: tls/v1.
	TLSProvider = tlsv1.Provider

	// Wrapper wraps the host's handler: http.wrap/v1.
	Wrapper = wrapv1.Wrapper

	// Runtime runs instances: runtime/v1, and its optional hooks.
	Runtime        = runtimev1.Runtime
	Prechecker     = runtimev1.Prechecker
	Syncer         = runtimev1.Syncer
	RuntimeStarter = runtimev1.Starter
	Shutdowner     = runtimev1.Shutdowner
	Statser        = runtimev1.Statser
)

// Kinds of instance changes.
const (
	Upsert = instancetypesv1.Upsert
	Delete = instancetypesv1.Delete
)

// ParseByteSize reads a size like "512MB".
var ParseByteSize = instancetypesv1.ParseByteSize
