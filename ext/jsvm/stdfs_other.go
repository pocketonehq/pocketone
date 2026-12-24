//go:build !darwin && !linux

package jsvm

import "io/fs"

func sysStat(fs.FileInfo, []float64) {}
