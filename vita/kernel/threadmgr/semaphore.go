//go:build vita

// Generated from psp2/kernel/threadmgr/semaphore.h.
package threadmgr

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

//go:linkname sceKernelCreateSema sceKernelCreateSema
func sceKernelCreateSema(name *byte, attr uint32, initVal int32, maxVal int32, option *SemaOptParam) common.UID

func CreateSema(name *byte, attr uint32, initVal int32, maxVal int32, option *SemaOptParam) common.UID {
	return sceKernelCreateSema(name, attr, initVal, maxVal, option)
}

//go:linkname sceKernelDeleteSema sceKernelDeleteSema
func sceKernelDeleteSema(semaid common.UID) int32

func DeleteSema(semaid common.UID) int32 { return sceKernelDeleteSema(semaid) }

//go:linkname sceKernelSignalSema sceKernelSignalSema
func sceKernelSignalSema(semaid common.UID, signal int32) int32

func SignalSema(semaid common.UID, signal int32) int32 { return sceKernelSignalSema(semaid, signal) }

//go:linkname sceKernelWaitSema sceKernelWaitSema
func sceKernelWaitSema(semaid common.UID, signal int32, timeout *uint32) int32

func WaitSema(semaid common.UID, signal int32, timeout *uint32) int32 {
	return sceKernelWaitSema(semaid, signal, timeout)
}

//go:linkname sceKernelWaitSemaCB sceKernelWaitSemaCB
func sceKernelWaitSemaCB(semaid common.UID, signal int32, timeout *uint32) int32

func WaitSemaCB(semaid common.UID, signal int32, timeout *uint32) int32 {
	return sceKernelWaitSemaCB(semaid, signal, timeout)
}

//go:linkname sceKernelPollSema sceKernelPollSema
func sceKernelPollSema(semaid common.UID, signal int32) int32

func PollSema(semaid common.UID, signal int32) int32 { return sceKernelPollSema(semaid, signal) }

//go:linkname sceKernelCancelSema sceKernelCancelSema
func sceKernelCancelSema(semaid common.UID, setCount int32, numWaitThreads *int32) int32

func CancelSema(semaid common.UID, setCount int32, numWaitThreads *int32) int32 {
	return sceKernelCancelSema(semaid, setCount, numWaitThreads)
}

//go:linkname sceKernelGetSemaInfo sceKernelGetSemaInfo
func sceKernelGetSemaInfo(semaid common.UID, info *SemaInfo) int32

func GetSemaInfo(semaid common.UID, info *SemaInfo) int32 { return sceKernelGetSemaInfo(semaid, info) }

//go:linkname sceKernelOpenSema sceKernelOpenSema
func sceKernelOpenSema(name *byte) common.UID

func OpenSema(name *byte) common.UID { return sceKernelOpenSema(name) }

//go:linkname sceKernelCloseSema sceKernelCloseSema
func sceKernelCloseSema(semaid common.UID) int32

func CloseSema(semaid common.UID) int32 { return sceKernelCloseSema(semaid) }
