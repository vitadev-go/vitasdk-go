//go:build vita

// Generated from psp2/kernel/sysmem.h, psp2common/kernel/sysmem.h.
package sysmem

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	MemoryTypeNormalNC MemoryType = 0x80
	MemoryTypeNormal   MemoryType = 0xd0
)

const (
	AllocMemblockAttrHasVbase            AllocMemBlockAttr = 1
	AllocMemblockAttrHasPbase            AllocMemBlockAttr = 2
	AllocMemblockAttrHasAlignment        AllocMemBlockAttr = 4
	AllocMemblockAttrHasExtraLow         AllocMemBlockAttr = 8
	AllocMemblockAttrHasExtraHigh        AllocMemBlockAttr = 0x10
	AllocMemblockAttrHasOpenRestrictions AllocMemBlockAttr = 0x20
	AllocMemblockAttrHasBase             AllocMemBlockAttr = 0x40
	AllocMemblockAttrHasPID              AllocMemBlockAttr = 0x80
	AllocMemblockAttrHasBasename         AllocMemBlockAttr = 0x200
	AllocMemblockAttrHasPpav             AllocMemBlockAttr = 0x1000
	AllocMemblockAttrHasRoundup          AllocMemBlockAttr = 0x2000
	AllocMemblockAttrEnableOpen          AllocMemBlockAttr = 0x4000
	AllocMemblockAttrHasDomain           AllocMemBlockAttr = 0x10000
	AllocMemblockAttrDontMap             AllocMemBlockAttr = 0x40000
	AllocMemblockAttrPhycont             AllocMemBlockAttr = 0x200000
	AllocMemblockAttrSkipZeroFill        AllocMemBlockAttr = 0x400000
	AllocMemblockAttrShareVbase          AllocMemBlockAttr = 0x800000
	AllocMemblockAttrSharePhypage        AllocMemBlockAttr = 0x1000000
	AllocMemblockAttrAllowPartialOp      AllocMemBlockAttr = 0x4000000
	AllocMemblockAttrHas0x20             AllocMemBlockAttr = 0x20
	AllocMemblockAttrHas0x4000           AllocMemBlockAttr = 0x4000
	AllocMemblockAttrHasPAddr            AllocMemBlockAttr = 2
	AllocMemblockAttrHasMirrorBlockid    AllocMemBlockAttr = 0x40
	AllocMemblockAttrHasPAddrList        AllocMemBlockAttr = 0x1000
	AllocMemblockAttrUnk                 AllocMemBlockAttr = 0x400000
)

const (
	ModelVita   Model = 0x10000
	ModelVitatv Model = 0x20000
)

const (
	MemoryAccessX MemoryAccessType = 1
	MemoryAccessW MemoryAccessType = 2
	MemoryAccessR MemoryAccessType = 4
)

const (
	SubbudgetIDMain SubbudgetId = 0
	SubbudgetIDCdlg SubbudgetId = 1
)

// MemBlockType matches SceKernelMemBlockType from psp2common/kernel/sysmem.h.
type MemBlockType = uint32

// MemoryType matches SceKernelMemoryType from psp2common/kernel/sysmem.h.
type MemoryType uint8

// MemBlockInfo matches SceKernelMemBlockInfo from psp2common/kernel/sysmem.h.
type MemBlockInfo struct {
	Size       common.Size
	MappedBase unsafe.Pointer
	MappedSize common.Size
	MemoryType int32
	Access     uint32
	Type       MemBlockType
}

// AllocMemBlockAttr matches SceKernelAllocMemBlockAttr from psp2common/kernel/sysmem.h.
type AllocMemBlockAttr uint32

// Model matches SceKernelModel from psp2common/kernel/sysmem.h.
type Model uint32

// AllocMemBlockOpt matches SceKernelAllocMemBlockOpt from psp2/kernel/sysmem.h.
type AllocMemBlockOpt struct {
	Size             common.Size
	Attr             uint32
	Alignment        common.Size
	UidBaseBlock     uint32
	StrBaseBlockName *byte
	Flags            int32
	Reserved         [10]int32
}

// FreeMemorySizeInfo matches SceKernelFreeMemorySizeInfo from psp2/kernel/sysmem.h.
type FreeMemorySizeInfo struct {
	Size        int32
	SizeUser    int32
	SizeCDRAM   int32
	SizePhycont int32
}

// MemoryAccessType matches SceKernelMemoryAccessType from psp2/kernel/sysmem.h.
type MemoryAccessType uint8

// SubbudgetInfo matches SceKernelSubbudgetInfo from psp2/kernel/sysmem.h.
type SubbudgetInfo struct {
	Size      common.Size
	TotalSize common.Size
	FreeSize  common.Size
}

// SubbudgetId matches SceKernelSubbudgetId from psp2/kernel/sysmem.h.
type SubbudgetId uint8

//go:linkname sceKernelFindMemBlockByAddr sceKernelFindMemBlockByAddr
func sceKernelFindMemBlockByAddr(addr unsafe.Pointer, size common.Size) common.UID

func FindMemBlockByAddr(addr unsafe.Pointer, size common.Size) common.UID {
	return sceKernelFindMemBlockByAddr(addr, size)
}

//go:linkname sceKernelGetMemBlockInfoByAddr sceKernelGetMemBlockInfoByAddr
func sceKernelGetMemBlockInfoByAddr(base unsafe.Pointer, info *MemBlockInfo) int32

func GetMemBlockInfoByAddr(base unsafe.Pointer, info *MemBlockInfo) int32 {
	return sceKernelGetMemBlockInfoByAddr(base, info)
}

//go:linkname sceKernelGetMemBlockInfoByRange sceKernelGetMemBlockInfoByRange
func sceKernelGetMemBlockInfoByRange(base unsafe.Pointer, size common.Size, info *MemBlockInfo) int32

func GetMemBlockInfoByRange(base unsafe.Pointer, size common.Size, info *MemBlockInfo) int32 {
	return sceKernelGetMemBlockInfoByRange(base, size, info)
}

//go:linkname sceKernelAllocMemBlockForVM sceKernelAllocMemBlockForVM
func sceKernelAllocMemBlockForVM(name *byte, size common.Size) common.UID

func AllocMemBlockForVM(name *byte, size common.Size) common.UID {
	return sceKernelAllocMemBlockForVM(name, size)
}

//go:linkname sceKernelSyncVMDomain sceKernelSyncVMDomain
func sceKernelSyncVMDomain(uid common.UID, data unsafe.Pointer, size common.Size) int32

func SyncVMDomain(uid common.UID, data unsafe.Pointer, size common.Size) int32 {
	return sceKernelSyncVMDomain(uid, data, size)
}

//go:linkname sceKernelOpenVMDomain sceKernelOpenVMDomain
func sceKernelOpenVMDomain() int32

func OpenVMDomain() int32 { return sceKernelOpenVMDomain() }

//go:linkname sceKernelCloseVMDomain sceKernelCloseVMDomain
func sceKernelCloseVMDomain() int32

func CloseVMDomain() int32 { return sceKernelCloseVMDomain() }

//go:linkname sceKernelOpenMemBlock sceKernelOpenMemBlock
func sceKernelOpenMemBlock(name *byte, flags int32) int32

func OpenMemBlock(name *byte, flags int32) int32 { return sceKernelOpenMemBlock(name, flags) }

//go:linkname sceKernelCloseMemBlock sceKernelCloseMemBlock
func sceKernelCloseMemBlock(uid common.UID) int32

func CloseMemBlock(uid common.UID) int32 { return sceKernelCloseMemBlock(uid) }

//go:linkname sceKernelGetModelForCDialog sceKernelGetModelForCDialog
func sceKernelGetModelForCDialog() int32

func GetModelForCDialog() int32 { return sceKernelGetModelForCDialog() }

//go:linkname sceKernelGetModel sceKernelGetModel
func sceKernelGetModel() int32

func GetModel() int32 { return sceKernelGetModel() }

//go:linkname sceKernelGetFreeMemorySize sceKernelGetFreeMemorySize
func sceKernelGetFreeMemorySize(info *FreeMemorySizeInfo) int32

func GetFreeMemorySize(info *FreeMemorySizeInfo) int32 { return sceKernelGetFreeMemorySize(info) }

//go:linkname sceKernelIsPSVitaTV sceKernelIsPSVitaTV
func sceKernelIsPSVitaTV() int32

func IsPSVitaTV() int32 { return sceKernelIsPSVitaTV() }

//go:linkname sceKernelAllocUnmapMemBlock sceKernelAllocUnmapMemBlock
func sceKernelAllocUnmapMemBlock(name *byte, size common.Size) common.UID

func AllocUnmapMemBlock(name *byte, size common.Size) common.UID {
	return sceKernelAllocUnmapMemBlock(name, size)
}

//go:linkname sceKernelCheckModelCapability sceKernelCheckModelCapability
func sceKernelCheckModelCapability(capabilityIndex int32) int32

func CheckModelCapability(capabilityIndex int32) int32 {
	return sceKernelCheckModelCapability(capabilityIndex)
}

//go:linkname sceKernelFreeMemBlockForVM sceKernelFreeMemBlockForVM
func sceKernelFreeMemBlockForVM(uid common.UID) int32

func FreeMemBlockForVM(uid common.UID) int32 { return sceKernelFreeMemBlockForVM(uid) }

//go:linkname sceKernelGetSubbudgetInfo sceKernelGetSubbudgetInfo
func sceKernelGetSubbudgetInfo(subbudget SubbudgetId, info *SubbudgetInfo) int32

func GetSubbudgetInfo(subbudget SubbudgetId, info *SubbudgetInfo) int32 {
	return sceKernelGetSubbudgetInfo(subbudget, info)
}
