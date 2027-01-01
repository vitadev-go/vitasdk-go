//go:build vita

// Generated from psp2/kernel/threadmgr/rwlock.h.
package threadmgr

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// RWLockOptParam matches SceKernelRWLockOptParam from psp2/kernel/threadmgr/rwlock.h.
type RWLockOptParam struct {
	Size common.Size
}

// RWLockInfo matches SceKernelRWLockInfo from psp2/kernel/threadmgr/rwlock.h.
type RWLockInfo struct {
	Size                common.Size
	RwLockId            common.UID
	Name                [32]byte
	Attr                uint32
	LockCount           int32
	WriteOwnerId        common.UID
	NumReadWaitThreads  uint32
	NumWriteWaitThreads uint32
}

//go:linkname sceKernelCreateRWLock sceKernelCreateRWLock
func sceKernelCreateRWLock(name *byte, attr uint32, optParam *RWLockOptParam) common.UID

func CreateRWLock(name *byte, attr uint32, optParam *RWLockOptParam) common.UID {
	return sceKernelCreateRWLock(name, attr, optParam)
}

//go:linkname sceKernelDeleteRWLock sceKernelDeleteRWLock
func sceKernelDeleteRWLock(rwlockID common.UID) int32

func DeleteRWLock(rwlockID common.UID) int32 { return sceKernelDeleteRWLock(rwlockID) }

//go:linkname sceKernelOpenRWLock sceKernelOpenRWLock
func sceKernelOpenRWLock(name *byte) common.UID

func OpenRWLock(name *byte) common.UID { return sceKernelOpenRWLock(name) }

//go:linkname sceKernelCloseRWLock sceKernelCloseRWLock
func sceKernelCloseRWLock(rwlockID common.UID) int32

func CloseRWLock(rwlockID common.UID) int32 { return sceKernelCloseRWLock(rwlockID) }

//go:linkname sceKernelLockReadRWLock sceKernelLockReadRWLock
func sceKernelLockReadRWLock(rwlockID common.UID, timeout *uint32) int32

func LockReadRWLock(rwlockID common.UID, timeout *uint32) int32 {
	return sceKernelLockReadRWLock(rwlockID, timeout)
}

//go:linkname sceKernelLockWriteRWLock sceKernelLockWriteRWLock
func sceKernelLockWriteRWLock(rwlockID common.UID, timeout *uint32) int32

func LockWriteRWLock(rwlockID common.UID, timeout *uint32) int32 {
	return sceKernelLockWriteRWLock(rwlockID, timeout)
}

//go:linkname sceKernelLockReadRWLockCB sceKernelLockReadRWLockCB
func sceKernelLockReadRWLockCB(rwlockID common.UID, timeout *uint32) int32

func LockReadRWLockCB(rwlockID common.UID, timeout *uint32) int32 {
	return sceKernelLockReadRWLockCB(rwlockID, timeout)
}

//go:linkname sceKernelLockWriteRWLockCB sceKernelLockWriteRWLockCB
func sceKernelLockWriteRWLockCB(rwlockID common.UID, timeout *uint32) int32

func LockWriteRWLockCB(rwlockID common.UID, timeout *uint32) int32 {
	return sceKernelLockWriteRWLockCB(rwlockID, timeout)
}

//go:linkname sceKernelTryLockReadRWLock sceKernelTryLockReadRWLock
func sceKernelTryLockReadRWLock(rwlockID common.UID) int32

func TryLockReadRWLock(rwlockID common.UID) int32 { return sceKernelTryLockReadRWLock(rwlockID) }

//go:linkname sceKernelTryLockWriteRWLock sceKernelTryLockWriteRWLock
func sceKernelTryLockWriteRWLock(rwlockID common.UID) int32

func TryLockWriteRWLock(rwlockID common.UID) int32 { return sceKernelTryLockWriteRWLock(rwlockID) }

//go:linkname sceKernelUnlockReadRWLock sceKernelUnlockReadRWLock
func sceKernelUnlockReadRWLock(rwlockID common.UID) int32

func UnlockReadRWLock(rwlockID common.UID) int32 { return sceKernelUnlockReadRWLock(rwlockID) }

//go:linkname sceKernelUnlockWriteRWLock sceKernelUnlockWriteRWLock
func sceKernelUnlockWriteRWLock(rwlockID common.UID) int32

func UnlockWriteRWLock(rwlockID common.UID) int32 { return sceKernelUnlockWriteRWLock(rwlockID) }

//go:linkname sceKernelGetRWLockInfo sceKernelGetRWLockInfo
func sceKernelGetRWLockInfo(rwlockID common.UID, info *RWLockInfo) int32

func GetRWLockInfo(rwlockID common.UID, info *RWLockInfo) int32 {
	return sceKernelGetRWLockInfo(rwlockID, info)
}
