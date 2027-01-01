//go:build vita

// Generated from psp2/kernel/modulemgr.h, psp2common/kernel/modulemgr.h.
package modulemgr

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	PreloadInhibitNone        PreloadInhibit = 0
	PreloadInhibitLibdbg      PreloadInhibit = 0x20000
	PreloadInhibitLibshellsvc PreloadInhibit = 0x80000
	PreloadInhibitLibcdlg     PreloadInhibit = 0x100000
	PreloadInhibitLibfios2    PreloadInhibit = 0x200000
	PreloadInhibitApputil     PreloadInhibit = 0x400000
	PreloadInhibitLibsceft2   PreloadInhibit = 0x800000
	PreloadInhibitLibpvf      PreloadInhibit = 0x1000000
	PreloadInhibitLibperf     PreloadInhibit = 0x2000000
)

const (
	StartResident  int32 = 0
	StopCancel     int32 = 1
	ModuleAttrNone int32 = 0
)

// PreloadInhibit matches SceKernelPreloadInhibit from psp2common/kernel/modulemgr.h.
type PreloadInhibit uint32

// StartModuleOpt matches SceKernelStartModuleOpt from psp2common/kernel/modulemgr.h.
type StartModuleOpt struct {
	Size     common.Size
	Reserved [3]uint32
}

// StopModuleOpt matches SceKernelStopModuleOpt from psp2common/kernel/modulemgr.h.
type StopModuleOpt struct {
	Size     common.Size
	Reserved [3]uint32
}

// FwInfoType matches SceKernelFwInfo from psp2common/kernel/modulemgr.h.
type FwInfoType = SystemSwVersion

// ModuleLibraryInfo matches SceKernelModuleLibraryInfo from psp2common/kernel/modulemgr.h.
type ModuleLibraryInfo struct {
	Size             common.Size
	LibraryID        common.UID
	Libnid           uint32
	Version          uint16
	Flags            uint16
	EntryNumFunction uint16
	EntryNumVariable uint16
	Unk0x14          uint16
	Unk0x16          uint16
	LibraryName      [256]byte
	Anon0            [1]uint32
	Anon1            [1]uint32
}

// LoadModuleOption is an opaque type matching struct SceKernelLoadModuleOption from psp2/kernel/modulemgr.h.
type LoadModuleOption struct{}

// UnloadModuleOption is an opaque type matching struct SceKernelUnloadModuleOption from psp2/kernel/modulemgr.h.
type UnloadModuleOption struct{}

// LibraryInfo is an opaque type matching struct SceKernelLibraryInfo from psp2/kernel/modulemgr.h.
type LibraryInfo struct{}

// ModuleStartParam matches SceKernelModuleStartParam from psp2/kernel/modulemgr.h.
type ModuleStartParam struct {
	Flags    uint32
	Opt      *StartModuleOpt
	Result   *int32
	Reserved uint32
}

//go:linkname _sceKernelStartModule _sceKernelStartModule
func _sceKernelStartModule(modid common.UID, args common.Size, argp unsafe.Pointer, param *ModuleStartParam) int32

func StartModuleRaw(modid common.UID, args common.Size, argp unsafe.Pointer, param *ModuleStartParam) int32 {
	return _sceKernelStartModule(modid, args, argp, param)
}
