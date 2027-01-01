//go:build vita

// Generated from psp2/update.h.
package update

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	SblUSSpackageTypeOs0                 SblUsSpackageType = 1
	SblUSSpackageTypeUnknown3            SblUsSpackageType = 3
	SblUSSpackageTypeUnknown4            SblUsSpackageType = 4
	SblUSSpackageTypeSyscon9a54          SblUsSpackageType = 8
	SblUSSpackageTypeSlb2                SblUsSpackageType = 9
	SblUSSpackageTypeVs0                 SblUsSpackageType = 10
	SblUSSpackageTypeCpFirmware          SblUsSpackageType = 11
	SblUSSpackageTypeMotionFirmware0     SblUsSpackageType = 12
	SblUSSpackageTypeBbmcFirmware        SblUsSpackageType = 13
	SblUSSpackageTypeMotionFirmware1     SblUsSpackageType = 15
	SblUSSpackageTypeTouchFirmware       SblUsSpackageType = 0x10
	SblUSSpackageTypeTouchConfiguration  SblUsSpackageType = 0x11
	SblUSSpackageTypeBicFirmware         SblUsSpackageType = 0x12
	SblUSSpackageTypeBicDataFlash        SblUsSpackageType = 0x13
	SblUSSpackageTypeSyscon3665          SblUsSpackageType = 0x14
	SblUSSpackageTypeOs0Patch            SblUsSpackageType = 0x15
	SblUSSpackageTypeVs0Patch            SblUsSpackageType = 0x16
	SblUSSpackageTypeSa0                 SblUsSpackageType = 0x17
	SblUSSpackageTypePd0                 SblUsSpackageType = 0x18
	SblUSSpackageTypeSysconC5e7          SblUsSpackageType = 0x19
	SblUSSpackageTypePreinstallData      SblUsSpackageType = 0x1b
	SblUSSpackageTypePreinstallDataPatch SblUsSpackageType = 0x1c
)

const (
	SblUSSpackageRequestUpdate  SblUsSpackageRequestType = 1
	SblUSSpackageRequestInspect SblUsSpackageRequestType = 2
	SblUSSpackageRequestExtract SblUsSpackageRequestType = 3
)

const (
	SblUSSpackageStateAccepted   SblUsSpackageRequestState = 1
	SblUSSpackageStateValidating SblUsSpackageRequestState = 2
	SblUSSpackageStateApplying   SblUsSpackageRequestState = 3
	SblUSSpackageStateFinalizing SblUsSpackageRequestState = 4
	SblUSSpackageStateCompleted  SblUsSpackageRequestState = 5
)

const (
	SblUSSpackageFlagsSkipSystemVersionCheck SblUsSpackageFlags = 5
	SblUSSpackageFlagsCheckSystemVersion     SblUsSpackageFlags = 9
)

const (
	SblUSPowerControlReboot         SblUsPowerControlMode = 0
	SblUSPowerControlShutdown       SblUsPowerControlMode = 1
	SblUSPowerControlLock           SblUsPowerControlMode = 2
	SblUSPowerControlUnlock         SblUsPowerControlMode = 3
	SblUSPowerControlLEDOn          SblUsPowerControlMode = 4
	SblUSPowerControlLEDOff         SblUsPowerControlMode = 5
	SblUSPowerControlLEDInit        SblUsPowerControlMode = 6
	SblUSPowerControlTick           SblUsPowerControlMode = 7
	SblUSPowerControlCheckCpEnabled SblUsPowerControlMode = 8
)

const (
	ModeSwuGui int32 = 0x10
	ModeSwuCui int32 = 0x30
)

// Mode matches SceUpdateMode from psp2/update.h.
type Mode = byte

// SblUsSpackageType matches SceSblUsSpackageType from psp2/update.h.
type SblUsSpackageType uint8

// SblUsSpackageRequestType matches SceSblUsSpackageRequestType from psp2/update.h.
type SblUsSpackageRequestType uint8

// SblUsSpackageRequestState matches SceSblUsSpackageRequestState from psp2/update.h.
type SblUsSpackageRequestState uint8

// SblUsSpackageFlags matches SceSblUsSpackageFlags from psp2/update.h.
type SblUsSpackageFlags uint8

// SblUsPowerControlMode matches SceSblUsPowerControlMode from psp2/update.h.
type SblUsPowerControlMode uint8

// KernelSpackageArgs matches SceKernelSpackageArgs from psp2/update.h.
type KernelSpackageArgs struct {
	Size           common.Size
	PackageType    uint32
	Buffer         unsafe.Pointer
	BufferSize     common.Size
	Flags          uint32
	Reserved       [2]uint32
	SequenceNumber *uint32
	RequestResult  *int32
	RequestState   *uint32
	WrittenRate    *uint32
}

// SblUsSpkgInfo matches SceSblUsSpkgInfo from psp2/update.h.
type SblUsSpkgInfo struct {
	Size     common.Size
	Version  uint32
	Status   [4]uint8
	Reserved int32
}

// SblUsApplicableVersionInfo matches SceSblUsApplicableVersionInfo from psp2/update.h.
type SblUsApplicableVersionInfo struct {
	Version  uint32
	Handled  uint32
	Reserved [2]uint32
}

//go:linkname sceSblUsGetUpdateMode sceSblUsGetUpdateMode
func sceSblUsGetUpdateMode(mode *Mode) int32

func SblUsGetUpdateMode(mode *Mode) int32 { return sceSblUsGetUpdateMode(mode) }

//go:linkname sceSblUsSetUpdateMode sceSblUsSetUpdateMode
func sceSblUsSetUpdateMode(mode Mode) int32

func SblUsSetUpdateMode(mode Mode) int32 { return sceSblUsSetUpdateMode(mode) }

//go:linkname sceSblUsVerifyPup sceSblUsVerifyPup
func sceSblUsVerifyPup(path *byte) int32

func SblUsVerifyPup(path *byte) int32 { return sceSblUsVerifyPup(path) }

//go:linkname sceSblUsAllocateBuffer sceSblUsAllocateBuffer
func sceSblUsAllocateBuffer(size common.Size, userBuffer *unsafe.Pointer) int32

func SblUsAllocateBuffer(size common.Size, userBuffer *unsafe.Pointer) int32 {
	return sceSblUsAllocateBuffer(size, userBuffer)
}

//go:linkname sceSblUsCheckSystemIntegrity sceSblUsCheckSystemIntegrity
func sceSblUsCheckSystemIntegrity() int32

func SblUsCheckSystemIntegrity() int32 { return sceSblUsCheckSystemIntegrity() }

//go:linkname sceSblUsExtractSpackage sceSblUsExtractSpackage
func sceSblUsExtractSpackage(packageType int32, args *KernelSpackageArgs, requestID *int32) int32

func SblUsExtractSpackage(packageType int32, args *KernelSpackageArgs, requestID *int32) int32 {
	return sceSblUsExtractSpackage(packageType, args, requestID)
}

//go:linkname sceSblUsGetApplicableVersion sceSblUsGetApplicableVersion
func sceSblUsGetApplicableVersion(packageType int32, versionInfo *SblUsApplicableVersionInfo) int32

func SblUsGetApplicableVersion(packageType int32, versionInfo *SblUsApplicableVersionInfo) int32 {
	return sceSblUsGetApplicableVersion(packageType, versionInfo)
}

//go:linkname sceSblUsGetExtractSpackage sceSblUsGetExtractSpackage
func sceSblUsGetExtractSpackage(requestType int32, requestID int32, args *KernelSpackageArgs) int32

func SblUsGetExtractSpackage(requestType int32, requestID int32, args *KernelSpackageArgs) int32 {
	return sceSblUsGetExtractSpackage(requestType, requestID, args)
}

//go:linkname sceSblUsGetSpkgInfo sceSblUsGetSpkgInfo
func sceSblUsGetSpkgInfo(packageType int32, info *SblUsSpkgInfo) int32

func SblUsGetSpkgInfo(packageType int32, info *SblUsSpkgInfo) int32 {
	return sceSblUsGetSpkgInfo(packageType, info)
}

//go:linkname sceSblUsGetStatus sceSblUsGetStatus
func sceSblUsGetStatus(requestType int32, requestID int32, args *KernelSpackageArgs) int32

func SblUsGetStatus(requestType int32, requestID int32, args *KernelSpackageArgs) int32 {
	return sceSblUsGetStatus(requestType, requestID, args)
}

//go:linkname sceSblUsInformUpdateFinished sceSblUsInformUpdateFinished
func sceSblUsInformUpdateFinished(task uint32, message *byte, messageLength common.Size) int32

func SblUsInformUpdateFinished(task uint32, message *byte, messageLength common.Size) int32 {
	return sceSblUsInformUpdateFinished(task, message, messageLength)
}

//go:linkname sceSblUsInformUpdateOngoing sceSblUsInformUpdateOngoing
func sceSblUsInformUpdateOngoing(task uint32, percentage uint32) int32

func SblUsInformUpdateOngoing(task uint32, percentage uint32) int32 {
	return sceSblUsInformUpdateOngoing(task, percentage)
}

//go:linkname sceSblUsInformUpdateStarted sceSblUsInformUpdateStarted
func sceSblUsInformUpdateStarted(task uint32, value uint32, message *byte, messageLength common.Size) int32

func SblUsInformUpdateStarted(task uint32, value uint32, message *byte, messageLength common.Size) int32 {
	return sceSblUsInformUpdateStarted(task, value, message, messageLength)
}

//go:linkname sceSblUsInspectSpackage sceSblUsInspectSpackage
func sceSblUsInspectSpackage(packageType int32, args *KernelSpackageArgs, requestID *int32) int32

func SblUsInspectSpackage(packageType int32, args *KernelSpackageArgs, requestID *int32) int32 {
	return sceSblUsInspectSpackage(packageType, args, requestID)
}

//go:linkname sceSblUsPowerControl sceSblUsPowerControl
func sceSblUsPowerControl(mode int32, flags uint32) int32

func SblUsPowerControl(mode int32, flags uint32) int32 { return sceSblUsPowerControl(mode, flags) }

//go:linkname sceSblUsReleaseBuffer sceSblUsReleaseBuffer
func sceSblUsReleaseBuffer(userBuffer unsafe.Pointer) int32

func SblUsReleaseBuffer(userBuffer unsafe.Pointer) int32 { return sceSblUsReleaseBuffer(userBuffer) }

//go:linkname sceSblUsSetSwInfoBin sceSblUsSetSwInfoBin
func sceSblUsSetSwInfoBin(name *byte, nameLength common.Size, value unsafe.Pointer, valueLength common.Size) int32

func SblUsSetSwInfoBin(name *byte, nameLength common.Size, value unsafe.Pointer, valueLength common.Size) int32 {
	return sceSblUsSetSwInfoBin(name, nameLength, value, valueLength)
}

//go:linkname sceSblUsSetSwInfoInt sceSblUsSetSwInfoInt
func sceSblUsSetSwInfoInt(name *byte, nameLength common.Size, value uint32) int32

func SblUsSetSwInfoInt(name *byte, nameLength common.Size, value uint32) int32 {
	return sceSblUsSetSwInfoInt(name, nameLength, value)
}

//go:linkname sceSblUsSetSwInfoStr sceSblUsSetSwInfoStr
func sceSblUsSetSwInfoStr(name *byte, nameLength common.Size, value *byte, valueLength common.Size) int32

func SblUsSetSwInfoStr(name *byte, nameLength common.Size, value *byte, valueLength common.Size) int32 {
	return sceSblUsSetSwInfoStr(name, nameLength, value, valueLength)
}

//go:linkname sceSblUsUpdateSpackage sceSblUsUpdateSpackage
func sceSblUsUpdateSpackage(packageType int32, args *KernelSpackageArgs, requestID *int32) int32

func SblUsUpdateSpackage(packageType int32, args *KernelSpackageArgs, requestID *int32) int32 {
	return sceSblUsUpdateSpackage(packageType, args, requestID)
}

//go:linkname sceSblUsVerifyPupAdditionalSign sceSblUsVerifyPupAdditionalSign
func sceSblUsVerifyPupAdditionalSign(path *byte) int32

func SblUsVerifyPupAdditionalSign(path *byte) int32 { return sceSblUsVerifyPupAdditionalSign(path) }

//go:linkname sceSblUsVerifyPupHeader sceSblUsVerifyPupHeader
func sceSblUsVerifyPupHeader(path *byte) int32

func SblUsVerifyPupHeader(path *byte) int32 { return sceSblUsVerifyPupHeader(path) }

//go:linkname sceSblUsVerifyPupSegment sceSblUsVerifyPupSegment
func sceSblUsVerifyPupSegment(path *byte, segmentIndex uint64) int32

func SblUsVerifyPupSegment(path *byte, segmentIndex uint64) int32 {
	return sceSblUsVerifyPupSegment(path, segmentIndex)
}

//go:linkname sceSblUsVerifyPupSegmentById sceSblUsVerifyPupSegmentById
func sceSblUsVerifyPupSegmentById(path *byte, segmentID uint64) int32

func SblUsVerifyPupSegmentById(path *byte, segmentID uint64) int32 {
	return sceSblUsVerifyPupSegmentById(path, segmentID)
}

//go:linkname sceSblUsVerifyPupWatermark sceSblUsVerifyPupWatermark
func sceSblUsVerifyPupWatermark(path *byte) int32

func SblUsVerifyPupWatermark(path *byte) int32 { return sceSblUsVerifyPupWatermark(path) }
