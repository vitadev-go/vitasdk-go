//go:build vita

// Generated from psp2/kernel/threadmgr/cond.h.
package threadmgr

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

//go:linkname sceKernelCreateCond sceKernelCreateCond
func sceKernelCreateCond(name *byte, attr uint32, mutexId common.UID, option *CondOptParam) common.UID

func CreateCond(name *byte, attr uint32, mutexId common.UID, option *CondOptParam) common.UID {
	return sceKernelCreateCond(name, attr, mutexId, option)
}

//go:linkname sceKernelDeleteCond sceKernelDeleteCond
func sceKernelDeleteCond(condId common.UID) int32

func DeleteCond(condId common.UID) int32 { return sceKernelDeleteCond(condId) }

//go:linkname sceKernelOpenCond sceKernelOpenCond
func sceKernelOpenCond(name *byte) int32

func OpenCond(name *byte) int32 { return sceKernelOpenCond(name) }

//go:linkname sceKernelCloseCond sceKernelCloseCond
func sceKernelCloseCond(condId common.UID) int32

func CloseCond(condId common.UID) int32 { return sceKernelCloseCond(condId) }

//go:linkname sceKernelWaitCond sceKernelWaitCond
func sceKernelWaitCond(condId common.UID, timeout *uint32) int32

func WaitCond(condId common.UID, timeout *uint32) int32 { return sceKernelWaitCond(condId, timeout) }

//go:linkname sceKernelWaitCondCB sceKernelWaitCondCB
func sceKernelWaitCondCB(condId common.UID, timeout *uint32) int32

func WaitCondCB(condId common.UID, timeout *uint32) int32 {
	return sceKernelWaitCondCB(condId, timeout)
}

//go:linkname sceKernelSignalCond sceKernelSignalCond
func sceKernelSignalCond(condId common.UID) int32

func SignalCond(condId common.UID) int32 { return sceKernelSignalCond(condId) }

//go:linkname sceKernelSignalCondAll sceKernelSignalCondAll
func sceKernelSignalCondAll(condId common.UID) int32

func SignalCondAll(condId common.UID) int32 { return sceKernelSignalCondAll(condId) }

//go:linkname sceKernelSignalCondTo sceKernelSignalCondTo
func sceKernelSignalCondTo(condId common.UID, threadId common.UID) int32

func SignalCondTo(condId common.UID, threadId common.UID) int32 {
	return sceKernelSignalCondTo(condId, threadId)
}
