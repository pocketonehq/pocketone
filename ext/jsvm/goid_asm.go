//go:build amd64 || arm64

package jsvm

import "unsafe"

// getg is the runtime's record of this goroutine (in goid_*.s).
func getg() unsafe.Pointer
