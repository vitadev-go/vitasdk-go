//go:build vita

// Generated from psp2/kernel/threadmgr/lw_cond.h.
package threadmgr

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

//go:linkname sceKernelCreateLwCond sceKernelCreateLwCond
func sceKernelCreateLwCond(pWork *LwCondWork, pName *byte, attr uint32, pLwMutex *LwMutexWork, pOptParam *LwCondOptParam) int32

func CreateLwCond(pWork *LwCondWork, pName *byte, attr uint32, pLwMutex *LwMutexWork, pOptParam *LwCondOptParam) int32 {
	return sceKernelCreateLwCond(pWork, pName, attr, pLwMutex, pOptParam)
}

//go:linkname sceKernelDeleteLwCond sceKernelDeleteLwCond
func sceKernelDeleteLwCond(pWork *LwCondWork) int32

func DeleteLwCond(pWork *LwCondWork) int32 { return sceKernelDeleteLwCond(pWork) }

//go:linkname sceKernelSignalLwCond sceKernelSignalLwCond
func sceKernelSignalLwCond(pWork *LwCondWork) int32

func SignalLwCond(pWork *LwCondWork) int32 { return sceKernelSignalLwCond(pWork) }

//go:linkname sceKernelSignalLwCondAll sceKernelSignalLwCondAll
func sceKernelSignalLwCondAll(pWork *LwCondWork) int32

func SignalLwCondAll(pWork *LwCondWork) int32 { return sceKernelSignalLwCondAll(pWork) }

//go:linkname sceKernelSignalLwCondTo sceKernelSignalLwCondTo
func sceKernelSignalLwCondTo(pWork *LwCondWork, threadId common.UID) int32

func SignalLwCondTo(pWork *LwCondWork, threadId common.UID) int32 {
	return sceKernelSignalLwCondTo(pWork, threadId)
}

//go:linkname sceKernelWaitLwCond sceKernelWaitLwCond
func sceKernelWaitLwCond(pWork *LwCondWork, pTimeout *uint32) int32

func WaitLwCond(pWork *LwCondWork, pTimeout *uint32) int32 {
	return sceKernelWaitLwCond(pWork, pTimeout)
}
