//go:build unix && !solaris && !aix

package jsvm

import "syscall"

// reserveMemory sets addresses aside. The system gives them memory page by page, zeroed, when first used.
func reserveMemory(n int) ([]byte, error) {
	return syscall.Mmap(-1, 0, n, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
}

func commitMemory([]byte) error { return nil }

func releaseMemory(b []byte) { _ = syscall.Munmap(b) }
