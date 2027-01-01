//go:build vita

// Generated from psp2/sblaimgr.h.
package sblaimgr

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

//go:linkname _sceKernelGetOpenPsId _sceKernelGetOpenPsId
func _sceKernelGetOpenPsId(openPsID *common.OpenPsId) int32

func KernelGetOpenPsIdRaw(openPsID *common.OpenPsId) int32 { return _sceKernelGetOpenPsId(openPsID) }
