//go:build vita

// Generated from psp2/apputil.h.
package apputil

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	SavedataDataRemoveModeDefault SaveDataDataRemoveMode = 0
	SavedataDataRemoveModeNoSlot  SaveDataDataRemoveMode = 1
)

const (
	SavedataDataSaveModeFile      SaveDataDataSaveMode = 0
	SavedataDataSaveModeDirectory SaveDataDataSaveMode = 2
)

const (
	ErrorParameter                ErrorCode = 0x80100600
	ErrorNotInitialized           ErrorCode = 0x80100601
	ErrorNoMemory                 ErrorCode = 0x80100602
	ErrorBusy                     ErrorCode = 0x80100603
	ErrorNotMounted               ErrorCode = 0x80100604
	ErrorNoPermission             ErrorCode = 0x80100605
	ErrorPasscodeMismatch         ErrorCode = 0x80100606
	ErrorAppeventParseInvalidData ErrorCode = 0x80100620
	ErrorSavedataSlotExists       ErrorCode = 0x80100640
	ErrorSavedataSlotNotFound     ErrorCode = 0x80100641
	ErrorSavedataNoSpaceQuota     ErrorCode = 0x80100642
	ErrorSavedataNoSpaceFs        ErrorCode = 0x80100643
	ErrorDRMNoEntitlement         ErrorCode = 0x80100660
	ErrorPhotoDeviceNotFound      ErrorCode = 0x80100680
	ErrorMusicDeviceNotFound      ErrorCode = 0x80100685
	ErrorMountLimitOver           ErrorCode = 0x80100686
	ErrorStacksizeTooShort        ErrorCode = 0x801006a0
)

// SaveDataDataRemoveMode matches SceAppUtilSaveDataDataRemoveMode from psp2/apputil.h.
type SaveDataDataRemoveMode uint8

// SaveDataDataSaveMode matches SceAppUtilSaveDataDataSaveMode from psp2/apputil.h.
type SaveDataDataSaveMode uint8

// ErrorCode matches SceAppUtilErrorCode from psp2/apputil.h.
type ErrorCode uint32

// BootAttribute matches SceAppUtilBootAttribute from psp2/apputil.h.
type BootAttribute = uint32

// AppEventType matches SceAppUtilAppEventType from psp2/apputil.h.
type AppEventType = uint32

// SaveDataSlotId matches SceAppUtilSaveDataSlotId from psp2/apputil.h.
type SaveDataSlotId = uint32

// SaveDataSlotStatus matches SceAppUtilSaveDataSlotStatus from psp2/apputil.h.
type SaveDataSlotStatus = uint32

// AppParamId matches SceAppUtilAppParamId from psp2/apputil.h.
type AppParamId = uint32

// BgdlStatusType matches SceAppUtilBgdlStatusType from psp2/apputil.h.
type BgdlStatusType = uint32

// BgdlStatus matches SceAppUtilBgdlStatus from psp2/apputil.h.
type BgdlStatus struct {
	Type               BgdlStatusType
	AddcontNumReady    uint32
	AddcontNumNotReady uint32
	LicenseReady       uint32
	Reserved           [28]int8
}

// InitParam matches SceAppUtilInitParam from psp2/apputil.h.
type InitParam struct {
	WorkBufSize common.Size
	Reserved    [60]uint8
}

// BootParam matches SceAppUtilBootParam from psp2/apputil.h.
type BootParam struct {
	Attr       BootAttribute
	AppVersion uint32
	Reserved   [32]uint8
}

// SaveDataMountPoint matches SceAppUtilSaveDataMountPoint from psp2/apputil.h.
type SaveDataMountPoint struct {
	Data [16]uint8
}

// AppEventParam matches SceAppUtilAppEventParam from psp2/apputil.h.
type AppEventParam struct {
	Type AppEventType
	Dat  [1024]uint8
}

// MountPoint matches SceAppUtilMountPoint from psp2/apputil.h.
type MountPoint struct {
	Data [16]int8
}

// SaveDataSlotEmptyParam matches SceAppUtilSaveDataSlotEmptyParam from psp2/apputil.h.
type SaveDataSlotEmptyParam struct {
	Title       *uint16
	IconPath    *byte
	IconBuf     unsafe.Pointer
	IconBufSize common.Size
	Reserved    [32]uint8
}

// SaveDataSlot matches SceAppUtilSaveDataSlot from psp2/apputil.h.
type SaveDataSlot struct {
	ID         SaveDataSlotId
	Status     SaveDataSlotStatus
	UserParam  int32
	EmptyParam *SaveDataSlotEmptyParam
}

// SaveDataSlotParam matches SceAppUtilSaveDataSlotParam from psp2/apputil.h.
type SaveDataSlotParam struct {
	Status       SaveDataSlotStatus
	Title        [32]uint16
	SubTitle     [64]uint16
	Detail       [256]uint16
	IconPath     [64]byte
	UserParam    int32
	SizeKB       common.Size
	ModifiedTime common.DateTime
	Reserved     [48]uint8
}

// SaveDataSaveItem matches SceAppUtilSaveDataSaveItem from psp2/apputil.h.
type SaveDataSaveItem struct {
	DataPath *byte
	Buf      unsafe.Pointer
	Pad      uint32
	Offset   common.Offset
	Mode     int32
	Reserved [36]uint8
}

// SaveDataFile matches SceAppUtilSaveDataFile from psp2/apputil.h.
type SaveDataFile struct {
	FilePath  *byte
	Buf       unsafe.Pointer
	BufSize   common.Size
	Offset    common.Offset
	Mode      uint32
	ProgDelta uint32
	Reserved  [32]uint8
}

// SaveDataFileSlot matches SceAppUtilSaveDataFileSlot from psp2/apputil.h.
type SaveDataFileSlot struct {
	ID        uint32
	SlotParam *SaveDataSlotParam
	Reserved  [32]uint8
}

// SaveDataRemoveItem matches SceAppUtilSaveDataRemoveItem from psp2/apputil.h.
type SaveDataRemoveItem struct {
	DataPath *byte
	Mode     int32
	Reserved [36]uint8
}

// StoreBrowseParam matches SceAppUtilStoreBrowseParam from psp2/apputil.h.
type StoreBrowseParam struct {
	Type uint32
	ID   *byte
}

// WebBrowserParam matches SceAppUtilWebBrowserParam from psp2/apputil.h.
type WebBrowserParam struct {
	Str        *byte
	Strlen     common.Size
	LaunchMode uint32
	Reserved   uint32
}

//go:linkname sceAppUtilInit sceAppUtilInit
func sceAppUtilInit(initParam *InitParam, bootParam *BootParam) int32

func Init(initParam *InitParam, bootParam *BootParam) int32 {
	return sceAppUtilInit(initParam, bootParam)
}

//go:linkname sceAppUtilShutdown sceAppUtilShutdown
func sceAppUtilShutdown() int32

func Shutdown() int32 { return sceAppUtilShutdown() }

//go:linkname sceAppUtilReceiveAppEvent sceAppUtilReceiveAppEvent
func sceAppUtilReceiveAppEvent(eventParam *AppEventParam) int32

func ReceiveAppEvent(eventParam *AppEventParam) int32 { return sceAppUtilReceiveAppEvent(eventParam) }

//go:linkname sceAppUtilAppEventParseLiveArea sceAppUtilAppEventParseLiveArea
func sceAppUtilAppEventParseLiveArea(eventParam *AppEventParam, buffer *byte) int32

func AppEventParseLiveArea(eventParam *AppEventParam, buffer *byte) int32 {
	return sceAppUtilAppEventParseLiveArea(eventParam, buffer)
}

//go:linkname sceAppUtilSaveDataSlotCreate sceAppUtilSaveDataSlotCreate
func sceAppUtilSaveDataSlotCreate(slotId uint32, param *SaveDataSlotParam, mountPoint *SaveDataMountPoint) int32

func SaveDataSlotCreate(slotId uint32, param *SaveDataSlotParam, mountPoint *SaveDataMountPoint) int32 {
	return sceAppUtilSaveDataSlotCreate(slotId, param, mountPoint)
}

//go:linkname sceAppUtilSaveDataSlotDelete sceAppUtilSaveDataSlotDelete
func sceAppUtilSaveDataSlotDelete(slotId uint32, mountPoint *SaveDataMountPoint) int32

func SaveDataSlotDelete(slotId uint32, mountPoint *SaveDataMountPoint) int32 {
	return sceAppUtilSaveDataSlotDelete(slotId, mountPoint)
}

//go:linkname sceAppUtilSaveDataSlotSetParam sceAppUtilSaveDataSlotSetParam
func sceAppUtilSaveDataSlotSetParam(slotId uint32, param *SaveDataSlotParam, mountPoint *SaveDataMountPoint) int32

func SaveDataSlotSetParam(slotId uint32, param *SaveDataSlotParam, mountPoint *SaveDataMountPoint) int32 {
	return sceAppUtilSaveDataSlotSetParam(slotId, param, mountPoint)
}

//go:linkname sceAppUtilSaveDataSlotGetParam sceAppUtilSaveDataSlotGetParam
func sceAppUtilSaveDataSlotGetParam(slotId uint32, param *SaveDataSlotParam, mountPoint *SaveDataMountPoint) int32

func SaveDataSlotGetParam(slotId uint32, param *SaveDataSlotParam, mountPoint *SaveDataMountPoint) int32 {
	return sceAppUtilSaveDataSlotGetParam(slotId, param, mountPoint)
}

//go:linkname sceAppUtilSaveDataDataSave sceAppUtilSaveDataDataSave
func sceAppUtilSaveDataDataSave(slot *SaveDataFileSlot, files *SaveDataFile, fileNum uint32, mountPoint *SaveDataMountPoint, requiredSizeKB *common.Size) int32

func SaveDataDataSave(slot *SaveDataFileSlot, files *SaveDataFile, fileNum uint32, mountPoint *SaveDataMountPoint, requiredSizeKB *common.Size) int32 {
	return sceAppUtilSaveDataDataSave(slot, files, fileNum, mountPoint, requiredSizeKB)
}

//go:linkname sceAppUtilSaveDataDataRemove sceAppUtilSaveDataDataRemove
func sceAppUtilSaveDataDataRemove(slot *SaveDataFileSlot, files *SaveDataRemoveItem, fileNum uint32, mountPoint *SaveDataMountPoint) int32

func SaveDataDataRemove(slot *SaveDataFileSlot, files *SaveDataRemoveItem, fileNum uint32, mountPoint *SaveDataMountPoint) int32 {
	return sceAppUtilSaveDataDataRemove(slot, files, fileNum, mountPoint)
}

//go:linkname sceAppUtilMusicMount sceAppUtilMusicMount
func sceAppUtilMusicMount() int32

func MusicMount() int32 { return sceAppUtilMusicMount() }

//go:linkname sceAppUtilMusicUmount sceAppUtilMusicUmount
func sceAppUtilMusicUmount() int32

func MusicUmount() int32 { return sceAppUtilMusicUmount() }

//go:linkname sceAppUtilPhotoMount sceAppUtilPhotoMount
func sceAppUtilPhotoMount() int32

func PhotoMount() int32 { return sceAppUtilPhotoMount() }

//go:linkname sceAppUtilPhotoUmount sceAppUtilPhotoUmount
func sceAppUtilPhotoUmount() int32

func PhotoUmount() int32 { return sceAppUtilPhotoUmount() }

//go:linkname sceAppUtilCacheMount sceAppUtilCacheMount
func sceAppUtilCacheMount() int32

func CacheMount() int32 { return sceAppUtilCacheMount() }

//go:linkname sceAppUtilCacheUmount sceAppUtilCacheUmount
func sceAppUtilCacheUmount() int32

func CacheUmount() int32 { return sceAppUtilCacheUmount() }

//go:linkname sceAppUtilSystemParamGetInt sceAppUtilSystemParamGetInt
func sceAppUtilSystemParamGetInt(paramId uint32, value *int32) int32

func SystemParamGetInt(paramId uint32, value *int32) int32 {
	return sceAppUtilSystemParamGetInt(paramId, value)
}

//go:linkname sceAppUtilSystemParamGetString sceAppUtilSystemParamGetString
func sceAppUtilSystemParamGetString(paramId uint32, buf *int8, bufSize common.Size) int32

func SystemParamGetString(paramId uint32, buf *int8, bufSize common.Size) int32 {
	return sceAppUtilSystemParamGetString(paramId, buf, bufSize)
}

//go:linkname sceAppUtilAppParamGetInt sceAppUtilAppParamGetInt
func sceAppUtilAppParamGetInt(paramId AppParamId, value *int32) int32

func AppParamGetInt(paramId AppParamId, value *int32) int32 {
	return sceAppUtilAppParamGetInt(paramId, value)
}

//go:linkname sceAppUtilSaveSafeMemory sceAppUtilSaveSafeMemory
func sceAppUtilSaveSafeMemory(buf unsafe.Pointer, bufSize common.Size, offset common.Offset) int32

func SaveSafeMemory(buf unsafe.Pointer, bufSize common.Size, offset common.Offset) int32 {
	return sceAppUtilSaveSafeMemory(buf, bufSize, offset)
}

//go:linkname sceAppUtilLoadSafeMemory sceAppUtilLoadSafeMemory
func sceAppUtilLoadSafeMemory(buf unsafe.Pointer, bufSize common.Size, offset common.Offset) int32

func LoadSafeMemory(buf unsafe.Pointer, bufSize common.Size, offset common.Offset) int32 {
	return sceAppUtilLoadSafeMemory(buf, bufSize, offset)
}

//go:linkname sceAppUtilStoreBrowse sceAppUtilStoreBrowse
func sceAppUtilStoreBrowse(param *StoreBrowseParam) int32

func StoreBrowse(param *StoreBrowseParam) int32 { return sceAppUtilStoreBrowse(param) }

//go:linkname sceAppUtilBgdlGetStatus sceAppUtilBgdlGetStatus
func sceAppUtilBgdlGetStatus(stat *BgdlStatus) int32

func BgdlGetStatus(stat *BgdlStatus) int32 { return sceAppUtilBgdlGetStatus(stat) }

//go:linkname sceAppUtilLaunchWebBrowser sceAppUtilLaunchWebBrowser
func sceAppUtilLaunchWebBrowser(param *WebBrowserParam) int32

func LaunchWebBrowser(param *WebBrowserParam) int32 { return sceAppUtilLaunchWebBrowser(param) }
