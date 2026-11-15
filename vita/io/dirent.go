//go:build vita

package io

import (
	"unsafe"
)

// Dirent matches SceIoDirent from psp2common/kernel/iofilemgr.h.
type Dirent struct {
	Stat    Stat
	Name    [256]byte
	Private unsafe.Pointer
	Dummy   int32
}

//go:linkname rawDopen _sceIoDopen
//go:noescape
func rawDopen(path *byte, options *DopenOpt) UID

//go:linkname sceIoDread _sceIoDread
//go:noescape
func sceIoDread(fd UID, dirent *Dirent) int32

//go:linkname sceIoDclose sceIoDclose
func sceIoDclose(fd UID) int32

func Dopen(path *byte) UID {
	options := DopenOpt{}
	return rawDopen(path, &options)
}
func Dread(fd UID, dirent *Dirent) int32 { return sceIoDread(fd, dirent) }
func Dclose(fd UID) int32                { return sceIoDclose(fd) }
