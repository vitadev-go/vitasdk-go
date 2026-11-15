//go:build vita

// Package modulemgr provides Go bindings for the Vita module manager APIs.
package modulemgr

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

type UID = common.UID

type State uint32

const (
	StateReady   State = 0x00000002
	StateStarted State = 0x00000006
	StateEnded   State = 0x00000009
)

const (
	StartSuccess    int32 = 0
	StartNoResident int32 = 1
	StartFailed     int32 = 2
	StopSuccess     int32 = 0
	StopFailed      int32 = 1
)

const (
	PreloadInhibitLibc      uint32 = 0x00010000
	PreloadInhibitLibDbg    uint32 = 0x00020000
	PreloadInhibitLibShell  uint32 = 0x00080000
	PreloadInhibitLibCdlg   uint32 = 0x00100000
	PreloadInhibitLibFios2  uint32 = 0x00200000
	PreloadInhibitAppUtil   uint32 = 0x00400000
	PreloadInhibitLibSceft2 uint32 = 0x00800000
	PreloadInhibitLibPvf    uint32 = 0x01000000
	PreloadInhibitLibPerf   uint32 = 0x02000000
)

// SegmentInfo matches SceKernelSegmentInfo from psp2common/kernel/modulemgr.h.
type SegmentInfo struct {
	Size     common.Size
	Perms    uint32
	VAddr    unsafe.Pointer
	MemSize  uint32
	FileSize uint32
	Reserved uint32
}

// ModuleInfo matches SceKernelModuleInfo from psp2common/kernel/modulemgr.h.
type ModuleInfo struct {
	Size        common.Size
	ModID       UID
	ModAttr     uint16
	ModVer      [2]uint8
	ModuleName  [28]byte
	Unknown28   uint32
	StartEntry  unsafe.Pointer
	StopEntry   unsafe.Pointer
	ExitEntry   unsafe.Pointer
	ExidxTop    unsafe.Pointer
	ExidxBottom unsafe.Pointer
	ExtabTop    unsafe.Pointer
	ExtabBottom unsafe.Pointer
	TLSInit     unsafe.Pointer
	TLSInitSize common.Size
	TLSAreaSize common.Size
	Path        [256]byte
	Segments    [4]SegmentInfo
	State       State
}

// LMOption matches SceKernelLMOption from psp2common/kernel/modulemgr.h.
type LMOption struct {
	Size uint32
}

// ULMOption matches SceKernelULMOption from psp2common/kernel/modulemgr.h.
type ULMOption struct {
	Size uint32
}

// SystemSwVersion matches SceKernelSystemSwVersion from psp2common/kernel/modulemgr.h.
type SystemSwVersion struct {
	Size          uint32
	VersionString [28]byte
	Version       uint32
	Unknown24     uint32
}

type FwInfo = SystemSwVersion

//go:linkname sceKernelGetModuleInfo sceKernelGetModuleInfo
//go:noescape
func sceKernelGetModuleInfo(uid UID, info *ModuleInfo) int32

//go:linkname sceKernelGetModuleList sceKernelGetModuleList
//go:noescape
func sceKernelGetModuleList(moduleType uint8, uids *UID, num *uint32) int32

//go:linkname sceKernelLoadModule sceKernelLoadModule
func sceKernelLoadModule(path *byte, flags int32, option *LMOption) UID

//go:linkname sceKernelUnloadModule sceKernelUnloadModule
func sceKernelUnloadModule(modID int32, flags int32, option *ULMOption) int32

//go:linkname sceKernelStartModule sceKernelStartModule
func sceKernelStartModule(modID int32, args uint32, argp unsafe.Pointer, flags int32, option unsafe.Pointer, status *int32) int32

//go:linkname sceKernelStopModule sceKernelStopModule
func sceKernelStopModule(modID int32, args uint32, argp unsafe.Pointer, flags int32, option unsafe.Pointer, status *int32) int32

//go:linkname sceKernelLoadStartModule sceKernelLoadStartModule
func sceKernelLoadStartModule(path *byte, args uint32, argp unsafe.Pointer, flags int32, option *LMOption, status *int32) UID

//go:linkname sceKernelStopUnloadModule sceKernelStopUnloadModule
func sceKernelStopUnloadModule(modID int32, args uint32, argp unsafe.Pointer, flags int32, option *ULMOption, status *int32) int32

//go:linkname sceKernelGetSystemSwVersion sceKernelGetSystemSwVersion
//go:noescape
func sceKernelGetSystemSwVersion(version *SystemSwVersion) int32

//go:linkname _sceKernelLoadModule _sceKernelLoadModule
func _sceKernelLoadModule(path *byte, flags uint32, option unsafe.Pointer) UID

//go:linkname _sceKernelLoadStartModule _sceKernelLoadStartModule
func _sceKernelLoadStartModule(path *byte, args uint32, argp unsafe.Pointer, flags uint32) UID

//go:linkname _sceKernelUnloadModule _sceKernelUnloadModule
func _sceKernelUnloadModule(uid UID, flags uint32, option unsafe.Pointer) int32

//go:linkname _sceKernelStopModule _sceKernelStopModule
func _sceKernelStopModule(uid UID, args uint32, argp unsafe.Pointer, flags uint32) int32

//go:linkname _sceKernelStopUnloadModule _sceKernelStopUnloadModule
func _sceKernelStopUnloadModule(uid UID, args uint32, argp unsafe.Pointer, flags uint32) int32

//go:linkname _sceKernelOpenModule _sceKernelOpenModule
func _sceKernelOpenModule(path *byte, args uint32, argp unsafe.Pointer, flags uint32) UID

//go:linkname _sceKernelCloseModule _sceKernelCloseModule
func _sceKernelCloseModule(modID UID, args uint32, argp unsafe.Pointer, flags uint32) int32

//go:linkname sceKernelGetLibraryInfoByNID sceKernelGetLibraryInfoByNID
func sceKernelGetLibraryInfoByNID(modID UID, libNID uint32, info unsafe.Pointer) int32

//go:linkname sceKernelIsCalledFromSysModule sceKernelIsCalledFromSysModule
func sceKernelIsCalledFromSysModule(lr unsafe.Pointer) int32

//go:linkname sceKernelGetModuleIdByAddr sceKernelGetModuleIdByAddr
func sceKernelGetModuleIdByAddr(addr unsafe.Pointer) UID

//go:linkname sceKernelGetAllowedSdkVersionOnSystem sceKernelGetAllowedSdkVersionOnSystem
func sceKernelGetAllowedSdkVersionOnSystem() uint32

func GetModuleInfo(uid UID, info *ModuleInfo) int32 {
	return sceKernelGetModuleInfo(uid, info)
}

func GetModuleList(moduleType uint8, uids *UID, num *uint32) int32 {
	return sceKernelGetModuleList(moduleType, uids, num)
}

func LoadModule(path *byte, flags int32, option *LMOption) UID {
	return sceKernelLoadModule(path, flags, option)
}

func UnloadModule(modID UID, flags int32, option *ULMOption) int32 {
	return sceKernelUnloadModule(modID, flags, option)
}

func StartModule(modID UID, args uint32, argp unsafe.Pointer, flags int32, option unsafe.Pointer, status *int32) int32 {
	return sceKernelStartModule(modID, args, argp, flags, option, status)
}

func StopModule(modID UID, args uint32, argp unsafe.Pointer, flags int32, option unsafe.Pointer, status *int32) int32 {
	return sceKernelStopModule(modID, args, argp, flags, option, status)
}

func LoadStartModule(path *byte, args uint32, argp unsafe.Pointer, flags int32, option *LMOption, status *int32) UID {
	return sceKernelLoadStartModule(path, args, argp, flags, option, status)
}

func StopUnloadModule(modID UID, args uint32, argp unsafe.Pointer, flags int32, option *ULMOption, status *int32) int32 {
	return sceKernelStopUnloadModule(modID, args, argp, flags, option, status)
}

func GetSystemSwVersion(version *SystemSwVersion) int32 {
	return sceKernelGetSystemSwVersion(version)
}

func LoadModuleRaw(path *byte, flags uint32, option unsafe.Pointer) UID {
	return _sceKernelLoadModule(path, flags, option)
}

func LoadStartModuleRaw(path *byte, args uint32, argp unsafe.Pointer, flags uint32) UID {
	return _sceKernelLoadStartModule(path, args, argp, flags)
}

func UnloadModuleRaw(uid UID, flags uint32, option unsafe.Pointer) int32 {
	return _sceKernelUnloadModule(uid, flags, option)
}

func StopModuleRaw(uid UID, args uint32, argp unsafe.Pointer, flags uint32) int32 {
	return _sceKernelStopModule(uid, args, argp, flags)
}

func StopUnloadModuleRaw(uid UID, args uint32, argp unsafe.Pointer, flags uint32) int32 {
	return _sceKernelStopUnloadModule(uid, args, argp, flags)
}

func OpenModule(path *byte, args uint32, argp unsafe.Pointer, flags uint32) UID {
	return _sceKernelOpenModule(path, args, argp, flags)
}

func CloseModule(modID UID, args uint32, argp unsafe.Pointer, flags uint32) int32 {
	return _sceKernelCloseModule(modID, args, argp, flags)
}

func GetLibraryInfoByNID(modID UID, libNID uint32, info unsafe.Pointer) int32 {
	return sceKernelGetLibraryInfoByNID(modID, libNID, info)
}

func IsCalledFromSysModule(lr unsafe.Pointer) int32 {
	return sceKernelIsCalledFromSysModule(lr)
}

func GetModuleIDByAddr(addr unsafe.Pointer) UID {
	return sceKernelGetModuleIdByAddr(addr)
}

func GetAllowedSDKVersionOnSystem() uint32 {
	return sceKernelGetAllowedSdkVersionOnSystem()
}
