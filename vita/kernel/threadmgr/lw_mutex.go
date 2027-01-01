//go:build vita

// Generated from psp2/kernel/threadmgr/lw_mutex.h.
package threadmgr

import (
	_ "unsafe"
)

//go:linkname sceKernelCreateLwMutex sceKernelCreateLwMutex
func sceKernelCreateLwMutex(pWork *LwMutexWork, pName *byte, attr uint32, initCount int32, pOptParam *LwMutexOptParam) int32

func CreateLwMutex(pWork *LwMutexWork, pName *byte, attr uint32, initCount int32, pOptParam *LwMutexOptParam) int32 {
	return sceKernelCreateLwMutex(pWork, pName, attr, initCount, pOptParam)
}

//go:linkname sceKernelDeleteLwMutex sceKernelDeleteLwMutex
func sceKernelDeleteLwMutex(pWork *LwMutexWork) int32

func DeleteLwMutex(pWork *LwMutexWork) int32 { return sceKernelDeleteLwMutex(pWork) }

//go:linkname sceKernelLockLwMutex sceKernelLockLwMutex
func sceKernelLockLwMutex(pWork *LwMutexWork, lockCount int32, pTimeout *uint32) int32

func LockLwMutex(pWork *LwMutexWork, lockCount int32, pTimeout *uint32) int32 {
	return sceKernelLockLwMutex(pWork, lockCount, pTimeout)
}

//go:linkname sceKernelTryLockLwMutex sceKernelTryLockLwMutex
func sceKernelTryLockLwMutex(pWork *LwMutexWork, lockCount int32) int32

func TryLockLwMutex(pWork *LwMutexWork, lockCount int32) int32 {
	return sceKernelTryLockLwMutex(pWork, lockCount)
}

//go:linkname sceKernelUnlockLwMutex sceKernelUnlockLwMutex
func sceKernelUnlockLwMutex(pWork *LwMutexWork, unlockCount int32) int32

func UnlockLwMutex(pWork *LwMutexWork, unlockCount int32) int32 {
	return sceKernelUnlockLwMutex(pWork, unlockCount)
}
