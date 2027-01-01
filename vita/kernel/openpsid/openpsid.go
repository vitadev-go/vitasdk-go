//go:build vita

// Generated from psp2/kernel/openpsid.h.
package openpsid

import (
	_ "unsafe"
)

// OpenPsId matches SceKernelOpenPsId from psp2/kernel/openpsid.h.
type OpenPsId struct {
	ID [16]byte
}

//go:linkname sceKernelGetOpenPsId sceKernelGetOpenPsId
func sceKernelGetOpenPsId(id *OpenPsId) int32

func GetOpenPsId(id *OpenPsId) int32 { return sceKernelGetOpenPsId(id) }
