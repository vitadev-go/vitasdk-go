//go:build vita

// Generated from psp2/kernel/threadmgr/mutex.h.
package threadmgr

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

//go:linkname sceKernelCreateMutex sceKernelCreateMutex
func sceKernelCreateMutex(name *byte, attr uint32, initCount int32, option *MutexOptParam) common.UID

func CreateMutex(name *byte, attr uint32, initCount int32, option *MutexOptParam) common.UID {
	return sceKernelCreateMutex(name, attr, initCount, option)
}

//go:linkname sceKernelDeleteMutex sceKernelDeleteMutex
func sceKernelDeleteMutex(mutexid common.UID) int32

func DeleteMutex(mutexid common.UID) int32 { return sceKernelDeleteMutex(mutexid) }

//go:linkname sceKernelOpenMutex sceKernelOpenMutex
func sceKernelOpenMutex(name *byte) int32

func OpenMutex(name *byte) int32 { return sceKernelOpenMutex(name) }

//go:linkname sceKernelCloseMutex sceKernelCloseMutex
func sceKernelCloseMutex(mutexid common.UID) int32

func CloseMutex(mutexid common.UID) int32 { return sceKernelCloseMutex(mutexid) }

//go:linkname sceKernelLockMutex sceKernelLockMutex
func sceKernelLockMutex(mutexid common.UID, lockCount int32, timeout *uint32) int32

func LockMutex(mutexid common.UID, lockCount int32, timeout *uint32) int32 {
	return sceKernelLockMutex(mutexid, lockCount, timeout)
}

//go:linkname sceKernelLockMutexCB sceKernelLockMutexCB
func sceKernelLockMutexCB(mutexid common.UID, lockCount int32, timeout *uint32) int32

func LockMutexCB(mutexid common.UID, lockCount int32, timeout *uint32) int32 {
	return sceKernelLockMutexCB(mutexid, lockCount, timeout)
}

//go:linkname sceKernelTryLockMutex sceKernelTryLockMutex
func sceKernelTryLockMutex(mutexid common.UID, lockCount int32) int32

func TryLockMutex(mutexid common.UID, lockCount int32) int32 {
	return sceKernelTryLockMutex(mutexid, lockCount)
}

//go:linkname sceKernelUnlockMutex sceKernelUnlockMutex
func sceKernelUnlockMutex(mutexid common.UID, unlockCount int32) int32

func UnlockMutex(mutexid common.UID, unlockCount int32) int32 {
	return sceKernelUnlockMutex(mutexid, unlockCount)
}

//go:linkname sceKernelCancelMutex sceKernelCancelMutex
func sceKernelCancelMutex(mutexid common.UID, newCount int32, numWaitThreads *int32) int32

func CancelMutex(mutexid common.UID, newCount int32, numWaitThreads *int32) int32 {
	return sceKernelCancelMutex(mutexid, newCount, numWaitThreads)
}

//go:linkname sceKernelGetMutexInfo sceKernelGetMutexInfo
func sceKernelGetMutexInfo(mutexid common.UID, info *MutexInfo) int32

func GetMutexInfo(mutexid common.UID, info *MutexInfo) int32 {
	return sceKernelGetMutexInfo(mutexid, info)
}
