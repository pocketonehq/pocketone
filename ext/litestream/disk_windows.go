//go:build windows

package litestream

// freeBytes is not implemented on Windows; the restore disk check is skipped there.
func freeBytes(dir string) (int64, bool) { return 0, false }
