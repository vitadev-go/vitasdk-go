//go:build vita

// Generated from psp2/fios2kernel.h.
package fios2kernel

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// OverlayDH matches SceFiosKernelOverlayDH from psp2/fios2kernel.h.
type OverlayDH = int32

// OverlayID matches SceFiosKernelOverlayID from psp2/fios2kernel.h.
type OverlayID = int32

// Overlay is an opaque type matching struct SceFiosKernelOverlay from psp2/fios2kernel.h.
type Overlay struct{}

// NativeStat is an opaque type matching struct SceFiosNativeStat from psp2/fios2kernel.h.
type NativeStat struct{}

// NativeDirEntry is an opaque type matching struct SceFiosNativeDirEntry from psp2/fios2kernel.h.
type NativeDirEntry struct{}

// DHOpenSyncSyscallArgs matches SceFiosDHOpenSyncSyscallArgs from psp2/fios2kernel.h.
type DHOpenSyncSyscallArgs struct {
	ToOrder uint8
	Padding [2]int32
}

// GetListSyscallArgs matches SceFiosGetListSyscallArgs from psp2/fios2kernel.h.
type GetListSyscallArgs struct {
	OutIDs   *OverlayID
	Data0x04 int32
	Data0x08 int32
	Data0x0c common.Size
	Data0x10 int32
	Data0x14 int32
}

// GetRecommendedSchedulerSyscallArgs matches SceFiosGetRecommendedSchedulerSyscallArgs from psp2/fios2kernel.h.
type GetRecommendedSchedulerSyscallArgs struct {
	Reserved [2]uint32
}

// ResolveSyncSyscallArgs matches SceFiosResolveSyncSyscallArgs from psp2/fios2kernel.h.
type ResolveSyncSyscallArgs struct {
	OutPath  *byte
	Data0x04 int32
	Data0x08 int32
	Data0x0c int32
	Data0x10 int32
	Data0x14 int32
}

// ResolveWithRangeSyncSyscallArgs matches SceFiosResolveWithRangeSyncSyscallArgs from psp2/fios2kernel.h.
type ResolveWithRangeSyncSyscallArgs struct {
	OutPath  *byte
	Data0x04 int32
	Data0x08 uint8
	Data0x09 uint8
	Data0x0c int32
	Data0x10 int32
	Data0x14 int32
}

//go:linkname _sceFiosKernelOverlayAdd _sceFiosKernelOverlayAdd
func _sceFiosKernelOverlayAdd(overlay *Overlay, outID *OverlayID) int32

func OverlayAddRaw(overlay *Overlay, outID *OverlayID) int32 {
	return _sceFiosKernelOverlayAdd(overlay, outID)
}

//go:linkname _sceFiosKernelOverlayAddForProcess _sceFiosKernelOverlayAddForProcess
func _sceFiosKernelOverlayAddForProcess(targetProcess common.UID, overlay *Overlay, outID *OverlayID) int32

func OverlayAddForProcessRaw(targetProcess common.UID, overlay *Overlay, outID *OverlayID) int32 {
	return _sceFiosKernelOverlayAddForProcess(targetProcess, overlay, outID)
}

//go:linkname _sceFiosKernelOverlayDHChstatSync _sceFiosKernelOverlayDHChstatSync
func _sceFiosKernelOverlayDHChstatSync(dh OverlayDH, newStat *NativeStat, cbit uint32) int32

func OverlayDHChstatSyncRaw(dh OverlayDH, newStat *NativeStat, cbit uint32) int32 {
	return _sceFiosKernelOverlayDHChstatSync(dh, newStat, cbit)
}

//go:linkname _sceFiosKernelOverlayDHCloseSync _sceFiosKernelOverlayDHCloseSync
func _sceFiosKernelOverlayDHCloseSync(dh OverlayDH) int32

func OverlayDHCloseSyncRaw(dh OverlayDH) int32 { return _sceFiosKernelOverlayDHCloseSync(dh) }

//go:linkname _sceFiosKernelOverlayDHOpenSync _sceFiosKernelOverlayDHOpenSync
func _sceFiosKernelOverlayDHOpenSync(outDh *OverlayDH, path *byte, fromOrder uint8, args *DHOpenSyncSyscallArgs) int32

func OverlayDHOpenSyncRaw(outDh *OverlayDH, path *byte, fromOrder uint8, args *DHOpenSyncSyscallArgs) int32 {
	return _sceFiosKernelOverlayDHOpenSync(outDh, path, fromOrder, args)
}

//go:linkname _sceFiosKernelOverlayDHReadSync _sceFiosKernelOverlayDHReadSync
func _sceFiosKernelOverlayDHReadSync(dh OverlayDH, outEntry *NativeDirEntry) int32

func OverlayDHReadSyncRaw(dh OverlayDH, outEntry *NativeDirEntry) int32 {
	return _sceFiosKernelOverlayDHReadSync(dh, outEntry)
}

//go:linkname _sceFiosKernelOverlayDHStatSync _sceFiosKernelOverlayDHStatSync
func _sceFiosKernelOverlayDHStatSync(dh OverlayDH, outStat *NativeStat) int32

func OverlayDHStatSyncRaw(dh OverlayDH, outStat *NativeStat) int32 {
	return _sceFiosKernelOverlayDHStatSync(dh, outStat)
}

//go:linkname _sceFiosKernelOverlayDHSyncSync _sceFiosKernelOverlayDHSyncSync
func _sceFiosKernelOverlayDHSyncSync(dh OverlayDH, flag int32) int32

func OverlayDHSyncSyncRaw(dh OverlayDH, flag int32) int32 {
	return _sceFiosKernelOverlayDHSyncSync(dh, flag)
}

//go:linkname _sceFiosKernelOverlayGetInfo _sceFiosKernelOverlayGetInfo
func _sceFiosKernelOverlayGetInfo(id OverlayID, outOverlay *Overlay) int32

func OverlayGetInfoRaw(id OverlayID, outOverlay *Overlay) int32 {
	return _sceFiosKernelOverlayGetInfo(id, outOverlay)
}

//go:linkname _sceFiosKernelOverlayGetInfoForProcess _sceFiosKernelOverlayGetInfoForProcess
func _sceFiosKernelOverlayGetInfoForProcess(targetProcess common.UID, id OverlayID, outOverlay *Overlay) int32

func OverlayGetInfoForProcessRaw(targetProcess common.UID, id OverlayID, outOverlay *Overlay) int32 {
	return _sceFiosKernelOverlayGetInfoForProcess(targetProcess, id, outOverlay)
}

//go:linkname _sceFiosKernelOverlayGetList _sceFiosKernelOverlayGetList
func _sceFiosKernelOverlayGetList(pid common.UID, minOrder uint8, maxOrder uint8, args *GetListSyscallArgs) int32

func OverlayGetListRaw(pid common.UID, minOrder uint8, maxOrder uint8, args *GetListSyscallArgs) int32 {
	return _sceFiosKernelOverlayGetList(pid, minOrder, maxOrder, args)
}

//go:linkname _sceFiosKernelOverlayGetRecommendedScheduler _sceFiosKernelOverlayGetRecommendedScheduler
func _sceFiosKernelOverlayGetRecommendedScheduler(schedulerCount int32, partiallyResolvedPath *byte, args *uint64) int32

func OverlayGetRecommendedSchedulerRaw(schedulerCount int32, partiallyResolvedPath *byte, args *uint64) int32 {
	return _sceFiosKernelOverlayGetRecommendedScheduler(schedulerCount, partiallyResolvedPath, args)
}

//go:linkname _sceFiosKernelOverlayModify _sceFiosKernelOverlayModify
func _sceFiosKernelOverlayModify(id OverlayID, newValue *Overlay) int32

func OverlayModifyRaw(id OverlayID, newValue *Overlay) int32 {
	return _sceFiosKernelOverlayModify(id, newValue)
}

//go:linkname _sceFiosKernelOverlayModifyForProcess _sceFiosKernelOverlayModifyForProcess
func _sceFiosKernelOverlayModifyForProcess(targetProcess common.UID, id OverlayID, newValue *Overlay) int32

func OverlayModifyForProcessRaw(targetProcess common.UID, id OverlayID, newValue *Overlay) int32 {
	return _sceFiosKernelOverlayModifyForProcess(targetProcess, id, newValue)
}

//go:linkname _sceFiosKernelOverlayRemove _sceFiosKernelOverlayRemove
func _sceFiosKernelOverlayRemove(id OverlayID) int32

func OverlayRemoveRaw(id OverlayID) int32 { return _sceFiosKernelOverlayRemove(id) }

//go:linkname _sceFiosKernelOverlayRemoveForProcess _sceFiosKernelOverlayRemoveForProcess
func _sceFiosKernelOverlayRemoveForProcess(targetProcess common.UID, id OverlayID) int32

func OverlayRemoveForProcessRaw(targetProcess common.UID, id OverlayID) int32 {
	return _sceFiosKernelOverlayRemoveForProcess(targetProcess, id)
}

//go:linkname _sceFiosKernelOverlayResolveSync _sceFiosKernelOverlayResolveSync
func _sceFiosKernelOverlayResolveSync(pid common.UID, resolveForWrite int32, inPath *byte, args *ResolveSyncSyscallArgs) int32

func OverlayResolveSyncRaw(pid common.UID, resolveForWrite int32, inPath *byte, args *ResolveSyncSyscallArgs) int32 {
	return _sceFiosKernelOverlayResolveSync(pid, resolveForWrite, inPath, args)
}

//go:linkname _sceFiosKernelOverlayResolveWithRangeSync _sceFiosKernelOverlayResolveWithRangeSync
func _sceFiosKernelOverlayResolveWithRangeSync(pid common.UID, resolveForWrite int32, inPath *byte, args *ResolveWithRangeSyncSyscallArgs) int32

func OverlayResolveWithRangeSyncRaw(pid common.UID, resolveForWrite int32, inPath *byte, args *ResolveWithRangeSyncSyscallArgs) int32 {
	return _sceFiosKernelOverlayResolveWithRangeSync(pid, resolveForWrite, inPath, args)
}

//go:linkname _sceFiosKernelOverlayThreadIsDisabled _sceFiosKernelOverlayThreadIsDisabled
func _sceFiosKernelOverlayThreadIsDisabled() int32

func OverlayThreadIsDisabledRaw() int32 { return _sceFiosKernelOverlayThreadIsDisabled() }

//go:linkname _sceFiosKernelOverlayThreadSetDisabled _sceFiosKernelOverlayThreadSetDisabled
func _sceFiosKernelOverlayThreadSetDisabled(disabled int32) int32

func OverlayThreadSetDisabledRaw(disabled int32) int32 {
	return _sceFiosKernelOverlayThreadSetDisabled(disabled)
}
