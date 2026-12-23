package litestream

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"time"
)

// ownerLockName is the lock file in pb_data/litestream that the process using the data folder holds, from the
// app's bootstrap until it terminates (or the process ends: a restart that replaces the process drops it).
// The file holds that process's id (not on Windows).
const ownerLockName = "owner.lock"

// ownerWait is how long a start waits for its own lock from before a restart (see claimOwner).
const ownerWait = 5 * time.Second

var owners = struct {
	sync.Mutex
	m map[string]func() // data dir -> release, for locks this process holds
}{m: map[string]func(){}}

// claimOwner takes the data folder's owner lock for this process; false when another process holds it (a server
// running while a CLI command opens the same app). A process that holds it already owns it again.
//
// app.Restart replaces the process in place, and the lock from before can outlive that for a moment (seen on macOS, up
// to 0.1 s, when threads were writing to disk). The process id stays the same across it, so a held lock with this
// process's own id in the file is that one: wait for it to go.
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
	path, pid := filepath.Join(dir, ownerLockName), strconv.Itoa(os.Getpid())
	release, err := lockFile(path)
	for start := time.Now(); err == errLocked && time.Since(start) < ownerWait; release, err = lockFile(path) {
		if holder, _ := os.ReadFile(path); string(holder) != pid {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if err == errLocked {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	owners.m[dataDir] = release
	if runtime.GOOS == "windows" { // no restart in place there, and the lock keeps the file from being written
		return true, nil
	}
	return true, os.WriteFile(path, []byte(pid), 0o644)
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
		// can't tell (no lock support here), or owner without its id in the file: apply, the start is the time for it
		owner = true
	}
	if !owner {
		return false, false, nil
	}
	swapped, aerr := applyPending(dataDir)
	return swapped, true, errors.Join(err, aerr)
}
