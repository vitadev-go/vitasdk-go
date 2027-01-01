//go:build vita

// Generated from psp2/kernel/threadmgr/vfp.h.
package threadmgr

import (
	_ "unsafe"
)

//go:linkname sceKernelChangeThreadVfpException sceKernelChangeThreadVfpException
func sceKernelChangeThreadVfpException(clear uint32, set uint32) int32

func ChangeThreadVfpException(clear uint32, set uint32) int32 {
	return sceKernelChangeThreadVfpException(clear, set)
}
