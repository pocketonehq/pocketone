package jsvm

import (
	"io/fs"
	"syscall"
)

// sysStat fills in what only the platform's stat knows (statOf's order).
func sysStat(i fs.FileInfo, out []float64) {
	s, ok := i.Sys().(*syscall.Stat_t)
	if !ok {
		return
	}
	ms := func(t syscall.Timespec) float64 { return float64(t.Nano()) / 1e6 }
	out[3], out[4], out[5] = ms(s.Atim), ms(s.Ctim), ms(s.Mtim) // Linux stat has no creation time
	out[6], out[7], out[8], out[9], out[10] = float64(s.Ino), float64(s.Dev), float64(s.Nlink), float64(s.Uid), float64(s.Gid)
}
