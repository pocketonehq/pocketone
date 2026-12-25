package superdash

import "pocketone.dev/ext/extkit"

// pocketBaseVersion is the PocketBase release this module is built on. Nothing in a build says it: pocketbase.Version is
// PocketOne's. Bump it when merging a PocketBase release (version_test.go checks it against ui/.env's PB_VERSION).
const pocketBaseVersion = "0.43.3"

// pocketOneVersion is the build's, "" when the binary doesn't set it.
func pocketOneVersion() string {
	if extkit.Version == "dev" {
		return ""
	}
	return extkit.Version
}
