package litestream

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
)

// ownerLockName is the lock file in pb_data/litestream that the process using the data folder holds, from the
// app's bootstrap until it terminates (or the process ends: a restart that replaces the process drops it).
const ownerLockName = "owner.lock"

var owners = struct {
	sync.Mutex
	m map[string]func() // data dir -> release, for locks this process holds
}{m: map[string]func(){}}

// claimOwner takes the data folder's owner lock for this process; false when another process holds it (a server
// running while a CLI command opens the same app). A process that holds it already owns it again.
func claimOwner(dataDir string) (bool, error) {
	owners.Lock()
	defer owners.Unlock()
	if _, ok := owners.m[dataDir]; ok {
		return true, nil
	}
	dir := filepath.Join(dataDir, DirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false, err
	}
	release, err := lockFile(filepath.Join(dir, ownerLockName))
	if err == errLocked {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	owners.m[dataDir] = release
	return true, nil
}

// releaseOwner gives up this process's owner lock on the data folder.
func releaseOwner(dataDir string) {
	owners.Lock()
	defer owners.Unlock()
	if release, ok := owners.m[dataDir]; ok {
		release()
		delete(owners.m, dataDir)
	}
}

// applyIfOwner applies a staged restore when this process owns the data folder. Another process that opens the app
// meanwhile (a CLI command) leaves it to the owner: swapping data.db under a server that has it open would lose
// what the server writes next.
func applyIfOwner(dataDir string) (swapped, owner bool, err error) {
	owner, err = claimOwner(dataDir)
	if err != nil {
		// can't tell (no lock support here): apply as before, the start is the documented time for it
		owner = true
	}
	if !owner {
		return false, false, nil
	}
	swapped, aerr := applyPending(dataDir)
	return swapped, true, errors.Join(err, aerr)
}
