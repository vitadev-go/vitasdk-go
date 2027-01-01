//go:build vita

// Generated from psp2/vshbridge.h.
package vshbridge

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	VSHMountSd0  VshMountId = 0x100
	VSHMountOs0  VshMountId = 0x200
	VSHMountVs0  VshMountId = 0x300
	VSHMountVd0  VshMountId = 0x400
	VSHMountTm0  VshMountId = 0x500
	VSHMountUr0  VshMountId = 0x600
	VSHMountUd0  VshMountId = 0x700
	VSHMountUx0  VshMountId = 0x800
	VSHMountGro0 VshMountId = 0x900
	VSHMountGrw0 VshMountId = 0xa00
	VSHMountSa0  VshMountId = 0xb00
	VSHMountPd0  VshMountId = 0xc00
	VSHMountImc0 VshMountId = 0xd00
	VSHMountXmc0 VshMountId = 0xe00
	VSHMountUma0 VshMountId = 0xf00
	VSHMountLma0 VshMountId = 0x10000
	VSHMountLmb0 VshMountId = 0x20000
	VSHMountMfa0 VshMountId = 0x50000
	VSHMountMfb0 VshMountId = 0x60000
)

// VshMountId matches SceVshMountId from psp2/vshbridge.h.
type VshMountId uint32

// VshNpDrmEbootSigOpt matches SceVshNpDrmEbootSigOpt from psp2/vshbridge.h.
type VshNpDrmEbootSigOpt struct {
	Reserved [2]uint32
}

// VshAppMgrCheckPfsMountedOpt matches SceVshAppMgrCheckPfsMountedOpt from psp2/vshbridge.h.
type VshAppMgrCheckPfsMountedOpt struct {
	Reserved [2]uint32
}

// VshAppMgrBgdlQueueStatusEntry matches SceVshAppMgrBgdlQueueStatusEntry from psp2/vshbridge.h.
type VshAppMgrBgdlQueueStatusEntry struct {
	DownloadStatus uint32
	UnknownBoolean int32
	Identifier     [48]byte
}

// VshAppMgrBgdlQueueStatus matches SceVshAppMgrBgdlQueueStatus from psp2/vshbridge.h.
type VshAppMgrBgdlQueueStatus struct {
	Entries [32]VshAppMgrBgdlQueueStatusEntry
}

// VshSblAuthMgrVerifySpsfoOpt matches SceVshSblAuthMgrVerifySpsfoOpt from psp2/vshbridge.h.
type VshSblAuthMgrVerifySpsfoOpt struct {
	Reserved [2]uint32
}

// VshNpDrmGetLegacyDocKeyOpt matches SceVshNpDrmGetLegacyDocKeyOpt from psp2/vshbridge.h.
type VshNpDrmGetLegacyDocKeyOpt struct {
	DocumentKey      *uint8
	DocumentDataSize common.Size
	Reserved         [2]uint32
}

// VshSblSsCreatePassPhraseOpt matches SceVshSblSsCreatePassPhraseOpt from psp2/vshbridge.h.
type VshSblSsCreatePassPhraseOpt struct {
	PassPhraseSize common.Size
	Reserved       uint32
}

//go:linkname vshIoUmount vshIoUmount
func vshIoUmount(id VshMountId, force int32, unk2 int32, unk3 int32) int32

func IoUmount(id VshMountId, force int32, unk2 int32, unk3 int32) int32 {
	return vshIoUmount(id, force, unk2, unk3)
}

//go:linkname vshIdStorageIsDirty vshIdStorageIsDirty
func vshIdStorageIsDirty() int32

func IdStorageIsDirty() int32 { return vshIdStorageIsDirty() }

//go:linkname vshIdStorageIsFormatted vshIdStorageIsFormatted
func vshIdStorageIsFormatted() int32

func IdStorageIsFormatted() int32 { return vshIdStorageIsFormatted() }

//go:linkname vshIdStorageIsReadOnly vshIdStorageIsReadOnly
func vshIdStorageIsReadOnly() int32

func IdStorageIsReadOnly() int32 { return vshIdStorageIsReadOnly() }

//go:linkname vshIdStorageReadLeaf vshIdStorageReadLeaf
func vshIdStorageReadLeaf(leafnum common.Size, buf unsafe.Pointer) int32

func IdStorageReadLeaf(leafnum common.Size, buf unsafe.Pointer) int32 {
	return vshIdStorageReadLeaf(leafnum, buf)
}

//go:linkname vshIdStorageWriteLeaf vshIdStorageWriteLeaf
func vshIdStorageWriteLeaf(leafnum common.Size, buf unsafe.Pointer) int32

func IdStorageWriteLeaf(leafnum common.Size, buf unsafe.Pointer) int32 {
	return vshIdStorageWriteLeaf(leafnum, buf)
}

//go:linkname vshSblAimgrIsCEX vshSblAimgrIsCEX
func vshSblAimgrIsCEX() int32

func SblAimgrIsCEX() int32 { return vshSblAimgrIsCEX() }

//go:linkname vshSblAimgrIsDEX vshSblAimgrIsDEX
func vshSblAimgrIsDEX() int32

func SblAimgrIsDEX() int32 { return vshSblAimgrIsDEX() }

//go:linkname vshSblAimgrIsVITA vshSblAimgrIsVITA
func vshSblAimgrIsVITA() int32

func SblAimgrIsVITA() int32 { return vshSblAimgrIsVITA() }

//go:linkname vshSblAimgrIsGenuineVITA vshSblAimgrIsGenuineVITA
func vshSblAimgrIsGenuineVITA() int32

func SblAimgrIsGenuineVITA() int32 { return vshSblAimgrIsGenuineVITA() }

//go:linkname vshSblAimgrIsDolce vshSblAimgrIsDolce
func vshSblAimgrIsDolce() int32

func SblAimgrIsDolce() int32 { return vshSblAimgrIsDolce() }

//go:linkname vshSblAimgrIsGenuineDolce vshSblAimgrIsGenuineDolce
func vshSblAimgrIsGenuineDolce() int32

func SblAimgrIsGenuineDolce() int32 { return vshSblAimgrIsGenuineDolce() }

//go:linkname vshSblAimgrIsTest vshSblAimgrIsTest
func vshSblAimgrIsTest() int32

func SblAimgrIsTest() int32 { return vshSblAimgrIsTest() }

//go:linkname vshSblAimgrIsTool vshSblAimgrIsTool
func vshSblAimgrIsTool() int32

func SblAimgrIsTool() int32 { return vshSblAimgrIsTool() }

//go:linkname vshSblSsIsDevelopmentMode vshSblSsIsDevelopmentMode
func vshSblSsIsDevelopmentMode() int32

func SblSsIsDevelopmentMode() int32 { return vshSblSsIsDevelopmentMode() }

//go:linkname vshSysconHasWWAN vshSysconHasWWAN
func vshSysconHasWWAN() int32

func SysconHasWWAN() int32 { return vshSysconHasWWAN() }

//go:linkname vshSysconIsDownLoaderMode vshSysconIsDownLoaderMode
func vshSysconIsDownLoaderMode() int32

func SysconIsDownLoaderMode() int32 { return vshSysconIsDownLoaderMode() }

//go:linkname vshSysconIsIduMode vshSysconIsIduMode
func vshSysconIsIduMode() int32

func SysconIsIduMode() int32 { return vshSysconIsIduMode() }

//go:linkname vshSysconIsMCEmuCapable vshSysconIsMCEmuCapable
func vshSysconIsMCEmuCapable() int32

func SysconIsMCEmuCapable() int32 { return vshSysconIsMCEmuCapable() }

//go:linkname vshSysconIsShowMode vshSysconIsShowMode
func vshSysconIsShowMode() int32

func SysconIsShowMode() int32 { return vshSysconIsShowMode() }

//go:linkname vshSysconIduModeSet vshSysconIduModeSet
func vshSysconIduModeSet() int32

func SysconIduModeSet() int32 { return vshSysconIduModeSet() }

//go:linkname vshSysconIduModeClear vshSysconIduModeClear
func vshSysconIduModeClear() int32

func SysconIduModeClear() int32 { return vshSysconIduModeClear() }

//go:linkname vshSysconShowModeSet vshSysconShowModeSet
func vshSysconShowModeSet() int32

func SysconShowModeSet() int32 { return vshSysconShowModeSet() }

//go:linkname vshSysconShowModeClear vshSysconShowModeClear
func vshSysconShowModeClear() int32

func SysconShowModeClear() int32 { return vshSysconShowModeClear() }

//go:linkname vshMemoryCardGetCardInsertState vshMemoryCardGetCardInsertState
func vshMemoryCardGetCardInsertState() int32

func MemoryCardGetCardInsertState() int32 { return vshMemoryCardGetCardInsertState() }

//go:linkname vshRemovableMemoryGetCardInsertState vshRemovableMemoryGetCardInsertState
func vshRemovableMemoryGetCardInsertState() int32

func RemovableMemoryGetCardInsertState() int32 { return vshRemovableMemoryGetCardInsertState() }

//go:linkname vshMsifGetMsInfo vshMsifGetMsInfo
func vshMsifGetMsInfo(info *common.MsInfo) int32

func MsifGetMsInfo(info *common.MsInfo) int32 { return vshMsifGetMsInfo(info) }

//go:linkname vshIoCreateMountEvent vshIoCreateMountEvent
func vshIoCreateMountEvent(mountID VshMountId, eventBits uint32) common.UID

func IoCreateMountEvent(mountID VshMountId, eventBits uint32) common.UID {
	return vshIoCreateMountEvent(mountID, eventBits)
}

//go:linkname vshKernelSendSysEvent vshKernelSendSysEvent
func vshKernelSendSysEvent(eventID uint32) int32

func KernelSendSysEvent(eventID uint32) int32 { return vshKernelSendSysEvent(eventID) }

//go:linkname vshSblUtMgrHasComTestFlag vshSblUtMgrHasComTestFlag
func vshSblUtMgrHasComTestFlag() int32

func SblUtMgrHasComTestFlag() int32 { return vshSblUtMgrHasComTestFlag() }

//go:linkname vshSblUtMgrHasNpTestFlag vshSblUtMgrHasNpTestFlag
func vshSblUtMgrHasNpTestFlag() int32

func SblUtMgrHasNpTestFlag() int32 { return vshSblUtMgrHasNpTestFlag() }

//go:linkname vshSblUtMgrHasStoreFlag vshSblUtMgrHasStoreFlag
func vshSblUtMgrHasStoreFlag() int32

func SblUtMgrHasStoreFlag() int32 { return vshSblUtMgrHasStoreFlag() }
