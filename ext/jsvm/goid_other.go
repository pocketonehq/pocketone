//go:build !amd64 && !arm64

package jsvm

import "unsafe"

func getg() unsafe.Pointer { return nil }
