//go:build !windows && (!unix || solaris || aix)

package jsvm

func reserveMemory(n int) ([]byte, error) { return make([]byte, n), nil }

func commitMemory([]byte) error { return nil }

func releaseMemory([]byte) {}
