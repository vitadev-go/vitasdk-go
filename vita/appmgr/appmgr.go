//go:build vita

// Generated from psp2/appmgr.h.
package appmgr

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/apputil"
	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	ErrorInvalidParamSFO ErrorCode = 0x80800015
	ErrorBusy            ErrorCode = 0x80802000
	ErrorInternal        ErrorCode = 0x80802001
	ErrorParam           ErrorCode = 0x80802002
	ErrorNotFound        ErrorCode = 0x80802012
	ErrorState           ErrorCode = 0x80802013
	ErrorNullPointer     ErrorCode = 0x80802016
	ErrorInvalid         ErrorCode = 0x8080201a
	ErrorTooLongArgv     ErrorCode = 0x8080201d
	ErrorInvalidSelfPath ErrorCode = 0x8080201e
	ErrorNoexec          ErrorCode = 0x8080201f
	ErrorBGMPortBusy     ErrorCode = 0x80803000
)

const (
	SystemeventOnActivate         SystemEventType = 0x10000001
	SystemeventOnDeactivate       SystemEventType = 0x10000002
	SystemeventOnResume           SystemEventType = 0x10000003
	SystemeventOnStorePurchase    SystemEventType = 0x10000004
	SystemeventOnNPMessageArrived SystemEventType = 0x10000005
	SystemeventOnStoreRedemption  SystemEventType = 0x10000006
	SystemeventRequestQuit        SystemEventType = 0x20000001
)

const (
	AppEventOnActivate                    EventType = 0x10000001
	AppEventOnDeactivate                  EventType = 0x10000002
	AppEventOnResume                      EventType = 0x10000003
	AppEventLiveboardMode0                EventType = 0x10000101
	AppEventLiveboardMode1                EventType = 0x10000102
	AppEventRequestQuit                   EventType = 0x20000001
	AppEventParamNotify                   EventType = 0x20000004
	AppEventRecommendedOrientationChanged EventType = 0x20000010
)

const (
	InfobarVisibilityInvisible InfoBarVisibility = 0
	InfobarVisibilityVisible   InfoBarVisibility = 1
)

const (
	InfobarColorBlack InfoBarColor = 0
	InfobarColorWhite InfoBarColor = 1
)

const (
	InfobarTransparencyOpaque      InfoBarTransparency = 0
	InfobarTransparencyTranslucent InfoBarTransparency = 1
)

const (
	ApplicationModeA ApplicationMode = 2
	ApplicationModeB ApplicationMode = 3
	ApplicationModeC ApplicationMode = 4
)

const (
	ScreenOrientationLandscape         ScreenOrientation = 1
	ScreenOrientationLandscapeReversed ScreenOrientation = 2
	ScreenOrientationPortrait          ScreenOrientation = 3
	ScreenOrientationPortraitReversed  ScreenOrientation = 4
)

const (
	ApplicationTypeMiniApplication   ApplicationType = 0
	ApplicationTypeGame              ApplicationType = 1
	ApplicationTypeSystemApplication ApplicationType = 2
)

const (
	AppParamContentID         AppParamId = 6
	AppParamNPCommunicationID AppParamId = 7
	AppParamCategory          AppParamId = 8
	AppParamTitle             AppParamId = 9
	AppParamShortTitle        AppParamId = 10
	AppParamTitleID           AppParamId = 12
	AppParamAppPath           AppParamId = 14
	AppParamContentIDOverride AppParamId = 0x64
	AppParamTitleOverride     AppParamId = 0x65
)

const (
	LaunchFlagLiveareaOff      LaunchFlag = 0x10000
	LaunchFlagDebugCallback    LaunchFlag = 0x20000
	LaunchFlagExitTo           LaunchFlag = 0x40000
	LaunchFlagAllowEmptyTarget LaunchFlag = 0x100000
)

const (
	ProcessLaunchTypeNormal     ProcessLaunchType = 0
	ProcessLaunchTypePath4      ProcessLaunchType = 1
	ProcessLaunchTypeKernelPath ProcessLaunchType = 2
)

const (
	SaveDataStorageOther    SaveDataStorageType = 1
	SaveDataStorageSystem   SaveDataStorageType = 2
	SaveDataStorageGameCard SaveDataStorageType = 3
	SaveDataStorageUser     SaveDataStorageType = 4
)

const (
	UserDirPartitionUr0 UserDirPartition = 1
	UserDirPartitionUx0 UserDirPartition = 2
)

// ErrorCode matches SceAppMgrErrorCode from psp2/appmgr.h.
type ErrorCode uint32

// SystemEventType matches SceAppMgrSystemEventType from psp2/appmgr.h.
type SystemEventType uint32

// EventType matches SceAppMgrEventType from psp2/appmgr.h.
type EventType uint32

// InfoBarVisibility matches SceAppMgrInfoBarVisibility from psp2/appmgr.h.
type InfoBarVisibility uint8

// InfoBarColor matches SceAppMgrInfoBarColor from psp2/appmgr.h.
type InfoBarColor uint8

// InfoBarTransparency matches SceAppMgrInfoBarTransparency from psp2/appmgr.h.
type InfoBarTransparency uint8

// ApplicationMode matches SceAppMgrApplicationMode from psp2/appmgr.h.
type ApplicationMode uint8

// SystemEvent matches SceAppMgrSystemEvent from psp2/appmgr.h.
type SystemEvent struct {
	SystemEvent int32
	Reserved    [60]uint8
}

// SaveDataData matches SceAppMgrSaveDataData from psp2/appmgr.h.
type SaveDataData struct {
	Size           int32
	SlotId         uint32
	SlotParam      *apputil.SaveDataSlotParam
	Reserved       [32]uint8
	Files          *apputil.SaveDataFile
	FileNum        int32
	MountPoint     apputil.SaveDataMountPoint
	RequiredSizeKB *uint32
	Unk0x48        int32
}

// SaveDataDataDelete matches SceAppMgrSaveDataDataDelete from psp2/appmgr.h.
type SaveDataDataDelete struct {
	Size       int32
	SlotId     uint32
	SlotParam  *apputil.SaveDataSlotParam
	Reserved   [32]uint8
	Files      *apputil.SaveDataFile
	FileNum    int32
	MountPoint apputil.SaveDataMountPoint
}

// SaveDataSlot matches SceAppMgrSaveDataSlot from psp2/appmgr.h.
type SaveDataSlot struct {
	Size       int32
	SlotId     uint32
	SlotParam  apputil.SaveDataSlotParam
	Reserved   [116]uint8
	MountPoint apputil.SaveDataMountPoint
	Reserved2  [64]uint8
}

// SaveDataSlotDelete matches SceAppMgrSaveDataSlotDelete from psp2/appmgr.h.
type SaveDataSlotDelete struct {
	Size       int32
	SlotId     uint32
	MountPoint apputil.SaveDataMountPoint
}

// AppState matches SceAppMgrAppState from psp2/appmgr.h.
type AppState struct {
	SystemEventNum     uint32
	AppEventNum        uint32
	IsSystemUiOverlaid int32
	Reserved           [116]uint8
}

// BudgetInfo matches SceAppMgrBudgetInfo from psp2/appmgr.h.
type BudgetInfo struct {
	Size            int32
	AppMode         int32
	Unk0            int32
	TotalUserRWMem  uint32
	FreeUserRW      uint32
	ExtraMemAllowed int32
	Unk1            int32
	TotalExtraMem   uint32
	FreeExtraMem    uint32
	Unk2            [2]int32
	TotalPhycontMem uint32
	FreePhycontMem  uint32
	Unk3            [10]int32
	TotalCDRAMMem   uint32
	FreeCDRAMMem    uint32
	Reserved        [9]int32
}

// ExecOptParam is an opaque type matching struct SceAppMgrExecOptParam from psp2/appmgr.h.
type ExecOptParam struct{}

// LaunchAppOptParam is an opaque type matching struct SceAppMgrLaunchAppOptParam from psp2/appmgr.h.
type LaunchAppOptParam struct{}

// LoadExecOptParam matches SceAppMgrLoadExecOptParam from psp2/appmgr.h.
type LoadExecOptParam struct {
	Reserved [64]int32
}

// CoredumpState matches SceAppMgrCoredumpState from psp2/appmgr.h.
type CoredumpState struct {
	PID                 common.UID
	ProcessState        int32
	Progress            int32
	IsCoredumpCompleted int32
	Data0x10            int32
	PathLen             common.Size
	Path                [1024]byte
	Data0x418           int32
	Data0x41c           int32
	Data0x420           int32
	Data0x424           int32
}

// DrmOpenParam is an opaque type matching struct SceAppMgrDrmOpenParam from psp2/appmgr.h.
type DrmOpenParam struct{}

// AppInfo matches SceAppMgrAppInfo from psp2/appmgr.h.
type AppInfo struct {
	IsRunning int32
	Reserved  [124]uint8
}

// ScreenOrientation matches SceAppMgrScreenOrientation from psp2/appmgr.h.
type ScreenOrientation uint8

// AppMgrState matches SceAppMgrAppMgrState from psp2/appmgr.h.
type AppMgrState struct {
	PrioritizeSystemChat         uint32
	SystemImposeState            uint32
	Reserved08                   int32
	AudioRoutingState            uint32
	RecommendedScreenOrientation uint32
	SystemImposeState2           uint32
	Reserved                     [104]uint8
}

// AppParam matches SceAppMgrAppParam from psp2/appmgr.h.
type AppParam struct {
	Data [1024]byte
}

// ApplicationType matches SceAppMgrApplicationType from psp2/appmgr.h.
type ApplicationType uint8

// AppParamId matches SceAppMgrAppParamId from psp2/appmgr.h.
type AppParamId uint8

// LaunchFlag matches SceAppMgrLaunchFlag from psp2/appmgr.h.
type LaunchFlag uint32

// ProcessLaunchType matches SceAppMgrProcessLaunchType from psp2/appmgr.h.
type ProcessLaunchType uint8

// AppStatus matches SceAppMgrAppStatus from psp2/appmgr.h.
type AppStatus struct {
	ParentProcessID                          common.PID
	LaunchFlags                              uint32
	AppProtectionModeOnMemoryShortage        uint32
	AppName                                  [32]byte
	HasLaunchParam                           uint32
	AppID                                    common.UID
	ProcessID                                common.PID
	IsActive                                 int32
	IsRunning                                int32
	NetworkDisconnectionWarningDialogEnabled int32
	ParentAppID                              common.UID
	InfoBarVisibility                        uint8
	InfoBarColor                             uint8
	InfoBarTransparency                      uint8
	Reserved4b                               uint8
	Reserved4c                               uint32
	BGMProxyAppName                          [32]byte
	ProcessLaunchType                        uint8
	ApplicationType                          uint8
	Reserved72                               [2]uint8
	AppFlags                                 uint32
	RecommendedScreenOrientation             uint32
	RecommendedScreenOrientationActivated    int32
}

// BootParam matches SceAppMgrBootParam from psp2/appmgr.h.
type BootParam struct {
	Size       common.Size
	Reserved04 [2]uint32
	Reserved0c [8]uint32
}

// Event matches SceAppMgrEvent from psp2/appmgr.h.
type Event struct {
	Event int32
	AppID common.UID
	Param [56]byte
}

// LaunchAppByUri2Param matches SceAppMgrLaunchAppByUri2Param from psp2/appmgr.h.
type LaunchAppByUri2Param struct {
	Size                common.Size
	Flags               uint32
	Reserved08          uint32
	AppLaunchCallbackID common.UID
	GetParamCallbackID  common.UID
	ParentAppID         int32
	LaunchMode          uint32
	Reserved1c          uint32
	Reserved            [32]uint8
}

// NetworkDisconnectionWarningDialogStateOptParam matches SceAppMgrNetworkDisconnectionWarningDialogStateOptParam from psp2/appmgr.h.
type NetworkDisconnectionWarningDialogStateOptParam struct {
	Reserved [128]uint8
}

// CheckRifGDOpt matches SceAppMgrCheckRifGDOpt from psp2/appmgr.h.
type CheckRifGDOpt struct {
	Reserved [2]uint32
}

// CheckRifGDResult matches SceAppMgrCheckRifGDResult from psp2/appmgr.h.
type CheckRifGDResult struct {
	ContentID             [48]byte
	LicenseVersion        uint32
	DRMType               uint32
	Flags                 uint32
	SkuFlags              uint32
	AccountID             uint64
	RIFData98             uint64
	LicenseStartTime      int64
	LicenseExpirationTime int64
	Key                   [16]uint8
}

// GameDataMountOpt matches SceAppMgrGameDataMountOpt from psp2/appmgr.h.
type GameDataMountOpt struct {
	MountPoint *byte
	Reserved   [5]uint32
}

// GetAppInfoOpt matches SceAppMgrGetAppInfoOpt from psp2/appmgr.h.
type GetAppInfoOpt struct {
	Reserved [2]uint32
}

// GetAppParamOpt matches SceAppMgrGetAppParamOpt from psp2/appmgr.h.
type GetAppParamOpt struct {
	AppParamSize common.Size
	Reserved     uint32
}

// GetBootParamOpt matches SceAppMgrGetBootParamOpt from psp2/appmgr.h.
type GetBootParamOpt struct {
	BootParamSize common.Size
	Reserved      uint32
}

// GetIdByNameOpt matches SceAppMgrGetIdByNameOpt from psp2/appmgr.h.
type GetIdByNameOpt struct {
	AppNameSize common.Size
	Reserved    uint32
}

// GetNameByIdOpt matches SceAppMgrGetNameByIdOpt from psp2/appmgr.h.
type GetNameByIdOpt struct {
	AppNameSize common.Size
	Reserved    uint32
}

// GetSaveDataInfoForSpecialExportOpt matches SceAppMgrGetSaveDataInfoForSpecialExportOpt from psp2/appmgr.h.
type GetSaveDataInfoForSpecialExportOpt struct {
	Reserved [2]uint32
}

// SaveDataStorageType matches SceAppMgrSaveDataStorageType from psp2/appmgr.h.
type SaveDataStorageType uint8

// UserDirPartition matches SceAppMgrUserDirPartition from psp2/appmgr.h.
type UserDirPartition uint8

// GetSaveDataInfoResult matches SceAppMgrGetSaveDataInfoResult from psp2/appmgr.h.
type GetSaveDataInfoResult struct {
	StorageType     uint32
	IsMounted       int32
	HasBrokenData   int32
	AccountID       [2]uint32
	SaveDataParam44 uint32
	AllocatedSizeKb uint32
}

// GetSaveDataInfoOpt matches SceAppMgrGetSaveDataInfoOpt from psp2/appmgr.h.
type GetSaveDataInfoOpt struct {
	Result   *GetSaveDataInfoResult
	Reserved [3]uint32
}

// GetStatusByIdOpt matches SceAppMgrGetStatusByIdOpt from psp2/appmgr.h.
type GetStatusByIdOpt struct {
	AppStatusSize common.Size
	Reserved1     uint32
}

// GetUserDirPathOpt matches SceAppMgrGetUserDirPathOpt from psp2/appmgr.h.
type GetUserDirPathOpt struct {
	PathMaxLength common.Size
	Reserved      uint32
}

// GenericMountContext matches SceAppMgrGenericMountContext from psp2/appmgr.h.
type GenericMountContext struct {
	TitleID    TitleId
	PassCode   [32]byte
	MountDrive [16]byte
}

// AppDataMountByIdOpt matches SceAppMgrAppDataMountByIdOpt from psp2/appmgr.h.
type AppDataMountByIdOpt struct {
	Reserved [2]uint32
}

// AppParamGetStringOpt matches SceAppMgrAppParamGetStringOpt from psp2/appmgr.h.
type AppParamGetStringOpt struct {
	StringSize common.Size
	Reserved   [3]uint32
}

// GetStatusByNameOpt matches SceAppMgrGetStatusByNameOpt from psp2/appmgr.h.
type GetStatusByNameOpt struct {
	AppNameSize   common.Size
	AppStatusSize common.Size
	Reserved      [2]uint32
}

// LoadSaveDataSystemFileOpt matches SceAppMgrLoadSaveDataSystemFileOpt from psp2/appmgr.h.
type LoadSaveDataSystemFileOpt struct {
	Reserved [2]uint32
}

// LoopBackMountOpt matches SceAppMgrLoopBackMountOpt from psp2/appmgr.h.
type LoopBackMountOpt struct {
	Reserved [2]uint32
}

// PhotoMountOpt matches SceAppMgrPhotoMountOpt from psp2/appmgr.h.
type PhotoMountOpt struct {
	ParamSize common.Size
	Reserved  uint32
}

// ThemeDataMountOpt matches SceAppMgrThemeDataMountOpt from psp2/appmgr.h.
type ThemeDataMountOpt struct {
	MountPoint *byte
	Reserved   [5]uint32
}

// TrophyMountByIdOpt matches SceAppMgrTrophyMountByIdOpt from psp2/appmgr.h.
type TrophyMountByIdOpt struct {
	Reserved [2]uint32
}

// UpdateSaveDataParamOpt matches SceAppMgrUpdateSaveDataParamOpt from psp2/appmgr.h.
type UpdateSaveDataParamOpt struct {
	Reserved [2]uint32
}

// WorkDirMountByIdOpt matches SceAppMgrWorkDirMountByIdOpt from psp2/appmgr.h.
type WorkDirMountByIdOpt struct {
	Reserved [2]uint32
}

// ConvertVs0UserDrivePathOpt matches SceAppMgrConvertVs0UserDrivePathOpt from psp2/appmgr.h.
type ConvertVs0UserDrivePathOpt struct {
	Reserved [4]uint32
}

// DeclareShellProcess2Opt matches SceAppMgrDeclareShellProcess2Opt from psp2/appmgr.h.
type DeclareShellProcess2Opt struct {
	Reserved [2]uint32
}

// GetRawPathOpt matches SceAppMgrGetRawPathOpt from psp2/appmgr.h.
type GetRawPathOpt struct {
	Reserved [4]uint32
}

// LaunchAppByUri2Opt matches SceAppMgrLaunchAppByUri2Opt from psp2/appmgr.h.
type LaunchAppByUri2Opt struct {
	Reserved [2]uint32
}

// LaunchVideoStreamingAppOpt matches SceAppMgrLaunchVideoStreamingAppOpt from psp2/appmgr.h.
type LaunchVideoStreamingAppOpt = LaunchAppByUri2Param

// LoadExecOpt matches SceAppMgrLoadExecOpt from psp2/appmgr.h.
type LoadExecOpt struct {
	Reserved [2]uint32
}

//go:linkname sceAppMgrSaveDataDataSave sceAppMgrSaveDataDataSave
func sceAppMgrSaveDataDataSave(data *SaveDataData) int32

func SaveDataDataSave(data *SaveDataData) int32 { return sceAppMgrSaveDataDataSave(data) }

//go:linkname sceAppMgrSaveDataDataRemove sceAppMgrSaveDataDataRemove
func sceAppMgrSaveDataDataRemove(data *SaveDataDataDelete) int32

func SaveDataDataRemove(data *SaveDataDataDelete) int32 { return sceAppMgrSaveDataDataRemove(data) }

//go:linkname sceAppMgrSaveDataSlotCreate sceAppMgrSaveDataSlotCreate
func sceAppMgrSaveDataSlotCreate(data *SaveDataSlot) int32

func SaveDataSlotCreate(data *SaveDataSlot) int32 { return sceAppMgrSaveDataSlotCreate(data) }

//go:linkname sceAppMgrSaveDataSlotGetParam sceAppMgrSaveDataSlotGetParam
func sceAppMgrSaveDataSlotGetParam(data *SaveDataSlot) int32

func SaveDataSlotGetParam(data *SaveDataSlot) int32 { return sceAppMgrSaveDataSlotGetParam(data) }

//go:linkname sceAppMgrSaveDataSlotSetParam sceAppMgrSaveDataSlotSetParam
func sceAppMgrSaveDataSlotSetParam(data *SaveDataSlot) int32

func SaveDataSlotSetParam(data *SaveDataSlot) int32 { return sceAppMgrSaveDataSlotSetParam(data) }

//go:linkname sceAppMgrSaveDataSlotDelete sceAppMgrSaveDataSlotDelete
func sceAppMgrSaveDataSlotDelete(data *SaveDataSlotDelete) int32

func SaveDataSlotDeleteFn(data *SaveDataSlotDelete) int32 { return sceAppMgrSaveDataSlotDelete(data) }

//go:linkname sceAppMgrGetIdByName sceAppMgrGetIdByName
func sceAppMgrGetIdByName(pid *common.UID, name *byte) int32

func GetIdByName(pid *common.UID, name *byte) int32 { return sceAppMgrGetIdByName(pid, name) }

//go:linkname sceAppMgrGetNameById sceAppMgrGetNameById
func sceAppMgrGetNameById(pid common.UID, name *byte) int32

func GetNameById(pid common.UID, name *byte) int32 { return sceAppMgrGetNameById(pid, name) }

//go:linkname sceAppMgrDestroyOtherApp sceAppMgrDestroyOtherApp
func sceAppMgrDestroyOtherApp() int32

func DestroyOtherApp() int32 { return sceAppMgrDestroyOtherApp() }

//go:linkname sceAppMgrDestroyAppByName sceAppMgrDestroyAppByName
func sceAppMgrDestroyAppByName(name *byte) int32

func DestroyAppByName(name *byte) int32 { return sceAppMgrDestroyAppByName(name) }

//go:linkname sceAppMgrDestroyAppByAppId sceAppMgrDestroyAppByAppId
func sceAppMgrDestroyAppByAppId(appId int32) int32

func DestroyAppByAppId(appId int32) int32 { return sceAppMgrDestroyAppByAppId(appId) }

//go:linkname sceAppMgrGetProcessIdByAppIdForShell sceAppMgrGetProcessIdByAppIdForShell
func sceAppMgrGetProcessIdByAppIdForShell(appId int32) common.UID

func GetProcessIdByAppIdForShell(appId int32) common.UID {
	return sceAppMgrGetProcessIdByAppIdForShell(appId)
}

//go:linkname sceAppMgrGetRunningAppIdListForShell sceAppMgrGetRunningAppIdListForShell
func sceAppMgrGetRunningAppIdListForShell(appIds *int32, count int32) int32

func GetRunningAppIdListForShell(appIds *int32, count int32) int32 {
	return sceAppMgrGetRunningAppIdListForShell(appIds, count)
}

//go:linkname _sceAppMgrGetAppState _sceAppMgrGetAppState
func _sceAppMgrGetAppState(appState *AppState, len common.Size, version uint32) int32

func GetAppStateRaw(appState *AppState, len common.Size, version uint32) int32 {
	return _sceAppMgrGetAppState(appState, len, version)
}

//go:linkname sceAppMgrReceiveSystemEvent sceAppMgrReceiveSystemEvent
func sceAppMgrReceiveSystemEvent(systemEvent *SystemEvent) int32

func ReceiveSystemEvent(systemEvent *SystemEvent) int32 {
	return sceAppMgrReceiveSystemEvent(systemEvent)
}

//go:linkname sceAppMgrGetAppParam sceAppMgrGetAppParam
func sceAppMgrGetAppParam(param *byte) int32

func GetAppParam(param *byte) int32 { return sceAppMgrGetAppParam(param) }

//go:linkname sceAppMgrAcquireBgmPort sceAppMgrAcquireBgmPort
func sceAppMgrAcquireBgmPort() int32

func AcquireBgmPort() int32 { return sceAppMgrAcquireBgmPort() }

//go:linkname sceAppMgrReleaseBgmPort sceAppMgrReleaseBgmPort
func sceAppMgrReleaseBgmPort() int32

func ReleaseBgmPort() int32 { return sceAppMgrReleaseBgmPort() }

//go:linkname sceAppMgrSetInfobarState sceAppMgrSetInfobarState
func sceAppMgrSetInfobarState(visibility InfoBarVisibility, color InfoBarColor, transparency InfoBarTransparency) int32

func SetInfobarState(visibility InfoBarVisibility, color InfoBarColor, transparency InfoBarTransparency) int32 {
	return sceAppMgrSetInfobarState(visibility, color, transparency)
}

//go:linkname sceAppMgrLoadExec sceAppMgrLoadExec
func sceAppMgrLoadExec(appPath *byte, argv **byte, optParam *ExecOptParam) int32

func LoadExec(appPath *byte, argv **byte, optParam *ExecOptParam) int32 {
	return sceAppMgrLoadExec(appPath, argv, optParam)
}

//go:linkname sceAppMgrLaunchAppByUri sceAppMgrLaunchAppByUri
func sceAppMgrLaunchAppByUri(flags int32, uri *byte) int32

func LaunchAppByUri(flags int32, uri *byte) int32 { return sceAppMgrLaunchAppByUri(flags, uri) }

//go:linkname sceAppMgrLaunchAppByName2 sceAppMgrLaunchAppByName2
func sceAppMgrLaunchAppByName2(name *byte, param *byte, optParam *LaunchAppOptParam) int32

func LaunchAppByName2(name *byte, param *byte, optParam *LaunchAppOptParam) int32 {
	return sceAppMgrLaunchAppByName2(name, param, optParam)
}

//go:linkname sceAppMgrLaunchAppByName sceAppMgrLaunchAppByName
func sceAppMgrLaunchAppByName(flags int32, name *byte, param *byte) int32

func LaunchAppByName(flags int32, name *byte, param *byte) int32 {
	return sceAppMgrLaunchAppByName(flags, name, param)
}

//go:linkname sceAppMgrLaunchAppByName2ForShell sceAppMgrLaunchAppByName2ForShell
func sceAppMgrLaunchAppByName2ForShell(name *byte, param *byte, optParam *LaunchAppOptParam) common.UID

func LaunchAppByName2ForShell(name *byte, param *byte, optParam *LaunchAppOptParam) common.UID {
	return sceAppMgrLaunchAppByName2ForShell(name, param, optParam)
}

//go:linkname sceAppMgrGameDataMount sceAppMgrGameDataMount
func sceAppMgrGameDataMount(appPath *byte, patchPath *byte, rifPath *byte, mountPoint *byte) int32

func GameDataMount(appPath *byte, patchPath *byte, rifPath *byte, mountPoint *byte) int32 {
	return sceAppMgrGameDataMount(appPath, patchPath, rifPath, mountPoint)
}

//go:linkname sceAppMgrAppDataMount sceAppMgrAppDataMount
func sceAppMgrAppDataMount(id int32, mountPoint *byte) int32

func AppDataMount(id int32, mountPoint *byte) int32 { return sceAppMgrAppDataMount(id, mountPoint) }

//go:linkname sceAppMgrAppDataMountById sceAppMgrAppDataMountById
func sceAppMgrAppDataMountById(id int32, titleid *byte, mountPoint *byte) int32

func AppDataMountById(id int32, titleid *byte, mountPoint *byte) int32 {
	return sceAppMgrAppDataMountById(id, titleid, mountPoint)
}

//go:linkname sceAppMgrAppParamGetString sceAppMgrAppParamGetString
func sceAppMgrAppParamGetString(pid int32, param int32, string *byte, length common.Size) int32

func AppParamGetString(pid int32, param int32, string *byte, length common.Size) int32 {
	return sceAppMgrAppParamGetString(pid, param, string, length)
}

//go:linkname sceAppMgrGetDevInfo sceAppMgrGetDevInfo
func sceAppMgrGetDevInfo(dev *byte, maxSize *uint64, freeSize *uint64) int32

func GetDevInfo(dev *byte, maxSize *uint64, freeSize *uint64) int32 {
	return sceAppMgrGetDevInfo(dev, maxSize, freeSize)
}

//go:linkname sceAppMgrMmsMount sceAppMgrMmsMount
func sceAppMgrMmsMount(id int32, mountPoint *byte) int32

func MmsMount(id int32, mountPoint *byte) int32 { return sceAppMgrMmsMount(id, mountPoint) }

//go:linkname sceAppMgrPspSaveDataRootMount sceAppMgrPspSaveDataRootMount
func sceAppMgrPspSaveDataRootMount(mountPoint *byte) int32

func PspSaveDataRootMount(mountPoint *byte) int32 { return sceAppMgrPspSaveDataRootMount(mountPoint) }

//go:linkname sceAppMgrWorkDirMount sceAppMgrWorkDirMount
func sceAppMgrWorkDirMount(id int32, mountPoint *byte) int32

func WorkDirMount(id int32, mountPoint *byte) int32 { return sceAppMgrWorkDirMount(id, mountPoint) }

//go:linkname sceAppMgrWorkDirMountById sceAppMgrWorkDirMountById
func sceAppMgrWorkDirMountById(id int32, titleid *byte, mountPoint *byte) int32

func WorkDirMountById(id int32, titleid *byte, mountPoint *byte) int32 {
	return sceAppMgrWorkDirMountById(id, titleid, mountPoint)
}

//go:linkname sceAppMgrUmount sceAppMgrUmount
func sceAppMgrUmount(mountPoint *byte) int32

func Umount(mountPoint *byte) int32 { return sceAppMgrUmount(mountPoint) }

//go:linkname sceAppMgrConvertVs0UserDrivePath sceAppMgrConvertVs0UserDrivePath
func sceAppMgrConvertVs0UserDrivePath(path *byte, mountPoint *byte, unk int32) int32

func ConvertVs0UserDrivePath(path *byte, mountPoint *byte, unk int32) int32 {
	return sceAppMgrConvertVs0UserDrivePath(path, mountPoint, unk)
}

//go:linkname sceAppMgrGetRawPath sceAppMgrGetRawPath
func sceAppMgrGetRawPath(path *byte, resolvedPath *byte, resolvedPathSize int32) int32

func GetRawPath(path *byte, resolvedPath *byte, resolvedPathSize int32) int32 {
	return sceAppMgrGetRawPath(path, resolvedPath, resolvedPathSize)
}

//go:linkname sceAppMgrGetRawPathOfApp0ByAppIdForShell sceAppMgrGetRawPathOfApp0ByAppIdForShell
func sceAppMgrGetRawPathOfApp0ByAppIdForShell(appId int32, resolvedPath *byte) int32

func GetRawPathOfApp0ByAppIdForShell(appId int32, resolvedPath *byte) int32 {
	return sceAppMgrGetRawPathOfApp0ByAppIdForShell(appId, resolvedPath)
}

//go:linkname sceAppMgrGetBudgetInfo sceAppMgrGetBudgetInfo
func sceAppMgrGetBudgetInfo(info *BudgetInfo) int32

func GetBudgetInfo(info *BudgetInfo) int32 { return sceAppMgrGetBudgetInfo(info) }

//go:linkname sceAppMgrGetCoredumpStateForShell sceAppMgrGetCoredumpStateForShell
func sceAppMgrGetCoredumpStateForShell(state *CoredumpState) int32

func GetCoredumpStateForShell(state *CoredumpState) int32 {
	return sceAppMgrGetCoredumpStateForShell(state)
}

//go:linkname sceAppMgrDrmOpen sceAppMgrDrmOpen
func sceAppMgrDrmOpen(param *DrmOpenParam) int32

func DrmOpen(param *DrmOpenParam) int32 { return sceAppMgrDrmOpen(param) }

//go:linkname sceAppMgrGetAppInfo sceAppMgrGetAppInfo
func sceAppMgrGetAppInfo(appName *byte, appInfo *AppState) int32

func GetAppInfo(appName *byte, appInfo *AppState) int32 { return sceAppMgrGetAppInfo(appName, appInfo) }

//go:linkname __sceAppMgrGetAppState __sceAppMgrGetAppState
func __sceAppMgrGetAppState(appState *AppState, sizeofSceAppMgrAppState uint32, buildVersion uint32) int32

func GetAppStateRawFn(appState *AppState, sizeofSceAppMgrAppState uint32, buildVersion uint32) int32 {
	return __sceAppMgrGetAppState(appState, sizeofSceAppMgrAppState, buildVersion)
}

//go:linkname _sceAppMgrAddContAddMount _sceAppMgrAddContAddMount
func _sceAppMgrAddContAddMount(mountContext *GenericMountContext, forceMountUX int32) int32

func AddContAddMountRaw(mountContext *GenericMountContext, forceMountUX int32) int32 {
	return _sceAppMgrAddContAddMount(mountContext, forceMountUX)
}

//go:linkname _sceAppMgrAddContMount _sceAppMgrAddContMount
func _sceAppMgrAddContMount(processID common.PID, mountContext *GenericMountContext) int32

func AddContMountRaw(processID common.PID, mountContext *GenericMountContext) int32 {
	return _sceAppMgrAddContMount(processID, mountContext)
}

//go:linkname _sceAppMgrAppDataMount _sceAppMgrAppDataMount
func _sceAppMgrAppDataMount(mountID int32, mountPoint *byte) int32

func AppDataMountRaw(mountID int32, mountPoint *byte) int32 {
	return _sceAppMgrAppDataMount(mountID, mountPoint)
}

//go:linkname _sceAppMgrAppDataMountById _sceAppMgrAppDataMountById
func _sceAppMgrAppDataMountById(mountID int32, titleID *byte, mountPoint *byte, opt *AppDataMountByIdOpt) int32

func AppDataMountByIdRaw(mountID int32, titleID *byte, mountPoint *byte, opt *AppDataMountByIdOpt) int32 {
	return _sceAppMgrAppDataMountById(mountID, titleID, mountPoint, opt)
}

//go:linkname _sceAppMgrAppParamGetString _sceAppMgrAppParamGetString
func _sceAppMgrAppParamGetString(processID common.PID, paramID AppParamId, string *byte, opt *AppParamGetStringOpt) int32

func AppParamGetStringRaw(processID common.PID, paramID AppParamId, string *byte, opt *AppParamGetStringOpt) int32 {
	return _sceAppMgrAppParamGetString(processID, paramID, string, opt)
}

//go:linkname _sceAppMgrCheckRifGD _sceAppMgrCheckRifGD
func _sceAppMgrCheckRifGD(path *byte, result *CheckRifGDResult, opt *CheckRifGDOpt) int32

func CheckRifGDRaw(path *byte, result *CheckRifGDResult, opt *CheckRifGDOpt) int32 {
	return _sceAppMgrCheckRifGD(path, result, opt)
}

//go:linkname _sceAppMgrContentInstallPeriodStart _sceAppMgrContentInstallPeriodStart
func _sceAppMgrContentInstallPeriodStart() int32

func ContentInstallPeriodStartRaw() int32 { return _sceAppMgrContentInstallPeriodStart() }

//go:linkname _sceAppMgrContentInstallPeriodStop _sceAppMgrContentInstallPeriodStop
func _sceAppMgrContentInstallPeriodStop() int32

func ContentInstallPeriodStopRaw() int32 { return _sceAppMgrContentInstallPeriodStop() }

//go:linkname _sceAppMgrConvertVs0UserDrivePath _sceAppMgrConvertVs0UserDrivePath
func _sceAppMgrConvertVs0UserDrivePath(path *byte, convertedPath *byte, convertedPathSize common.Size, opt *ConvertVs0UserDrivePathOpt) int32

func ConvertVs0UserDrivePathRaw(path *byte, convertedPath *byte, convertedPathSize common.Size, opt *ConvertVs0UserDrivePathOpt) int32 {
	return _sceAppMgrConvertVs0UserDrivePath(path, convertedPath, convertedPathSize, opt)
}

//go:linkname _sceAppMgrDeclareShellProcess2 _sceAppMgrDeclareShellProcess2
func _sceAppMgrDeclareShellProcess2(appName *byte, opt *DeclareShellProcess2Opt) int32

func DeclareShellProcess2Raw(appName *byte, opt *DeclareShellProcess2Opt) int32 {
	return _sceAppMgrDeclareShellProcess2(appName, opt)
}

//go:linkname _sceAppMgrForceUmount _sceAppMgrForceUmount
func _sceAppMgrForceUmount(mountID int32) int32

func ForceUmountRaw(mountID int32) int32 { return _sceAppMgrForceUmount(mountID) }

//go:linkname _sceAppMgrGameDataMount _sceAppMgrGameDataMount
func _sceAppMgrGameDataMount(appPath *byte, patchPath *byte, rifPath *byte, opt *GameDataMountOpt) int32

func GameDataMountRaw(appPath *byte, patchPath *byte, rifPath *byte, opt *GameDataMountOpt) int32 {
	return _sceAppMgrGameDataMount(appPath, patchPath, rifPath, opt)
}

//go:linkname _sceAppMgrGetAppInfo _sceAppMgrGetAppInfo
func _sceAppMgrGetAppInfo(appName *byte, appInfo *AppInfo, opt *GetAppInfoOpt) int32

func GetAppInfoRaw(appName *byte, appInfo *AppInfo, opt *GetAppInfoOpt) int32 {
	return _sceAppMgrGetAppInfo(appName, appInfo, opt)
}

//go:linkname _sceAppMgrGetAppMgrState _sceAppMgrGetAppMgrState
func _sceAppMgrGetAppMgrState(appMgrState *AppMgrState) int32

func GetAppMgrStateRaw(appMgrState *AppMgrState) int32 { return _sceAppMgrGetAppMgrState(appMgrState) }

//go:linkname _sceAppMgrGetAppParam _sceAppMgrGetAppParam
func _sceAppMgrGetAppParam(appParam *AppParam, opt *GetAppParamOpt) int32

func GetAppParamRaw(appParam *AppParam, opt *GetAppParamOpt) int32 {
	return _sceAppMgrGetAppParam(appParam, opt)
}

//go:linkname _sceAppMgrGetBootParam _sceAppMgrGetBootParam
func _sceAppMgrGetBootParam(selector uint32, bootParam *BootParam, opt *GetBootParamOpt) int32

func GetBootParamRaw(selector uint32, bootParam *BootParam, opt *GetBootParamOpt) int32 {
	return _sceAppMgrGetBootParam(selector, bootParam, opt)
}

//go:linkname _sceAppMgrGetCurrentBgmState _sceAppMgrGetCurrentBgmState
func _sceAppMgrGetCurrentBgmState(processID *common.PID, bgmState *uint32) int32

func GetCurrentBgmStateRaw(processID *common.PID, bgmState *uint32) int32 {
	return _sceAppMgrGetCurrentBgmState(processID, bgmState)
}

//go:linkname _sceAppMgrGetIdByName _sceAppMgrGetIdByName
func _sceAppMgrGetIdByName(processID *common.PID, appName *byte, opt *GetIdByNameOpt) int32

func GetIdByNameRaw(processID *common.PID, appName *byte, opt *GetIdByNameOpt) int32 {
	return _sceAppMgrGetIdByName(processID, appName, opt)
}

//go:linkname _sceAppMgrGetNameById _sceAppMgrGetNameById
func _sceAppMgrGetNameById(processID common.PID, appName *byte, opt *GetNameByIdOpt) int32

func GetNameByIdRaw(processID common.PID, appName *byte, opt *GetNameByIdOpt) int32 {
	return _sceAppMgrGetNameById(processID, appName, opt)
}

//go:linkname _sceAppMgrGetRawPath _sceAppMgrGetRawPath
func _sceAppMgrGetRawPath(path *byte, resolvedPath *byte, resolvedPathSize common.Size, opt *GetRawPathOpt) int32

func GetRawPathRaw(path *byte, resolvedPath *byte, resolvedPathSize common.Size, opt *GetRawPathOpt) int32 {
	return _sceAppMgrGetRawPath(path, resolvedPath, resolvedPathSize, opt)
}

//go:linkname _sceAppMgrGetRawPathOfApp0ByAppIdForShell _sceAppMgrGetRawPathOfApp0ByAppIdForShell
func _sceAppMgrGetRawPathOfApp0ByAppIdForShell(appID int32, resolvedPath *byte) int32

func GetRawPathOfApp0ByAppIdForShellRaw(appID int32, resolvedPath *byte) int32 {
	return _sceAppMgrGetRawPathOfApp0ByAppIdForShell(appID, resolvedPath)
}

//go:linkname _sceAppMgrGetSaveDataInfo _sceAppMgrGetSaveDataInfo
func _sceAppMgrGetSaveDataInfo(path *byte, titleID *byte, forceMountUX int32, opt *GetSaveDataInfoOpt) int32

func GetSaveDataInfoRaw(path *byte, titleID *byte, forceMountUX int32, opt *GetSaveDataInfoOpt) int32 {
	return _sceAppMgrGetSaveDataInfo(path, titleID, forceMountUX, opt)
}

//go:linkname _sceAppMgrGetSaveDataInfoForSpecialExport _sceAppMgrGetSaveDataInfoForSpecialExport
func _sceAppMgrGetSaveDataInfoForSpecialExport(path *byte, accountID *uint64, opt *GetSaveDataInfoForSpecialExportOpt) int32

func GetSaveDataInfoForSpecialExportRaw(path *byte, accountID *uint64, opt *GetSaveDataInfoForSpecialExportOpt) int32 {
	return _sceAppMgrGetSaveDataInfoForSpecialExport(path, accountID, opt)
}

//go:linkname _sceAppMgrGetStatusByAppId _sceAppMgrGetStatusByAppId
func _sceAppMgrGetStatusByAppId(appID int32, appStatus *AppStatus) int32

func GetStatusByAppIdRaw(appID int32, appStatus *AppStatus) int32 {
	return _sceAppMgrGetStatusByAppId(appID, appStatus)
}

//go:linkname _sceAppMgrGetStatusById _sceAppMgrGetStatusById
func _sceAppMgrGetStatusById(processID common.PID, appStatus *AppStatus) int32

func GetStatusByIdRaw(processID common.PID, appStatus *AppStatus) int32 {
	return _sceAppMgrGetStatusById(processID, appStatus)
}

//go:linkname _sceAppMgrGetStatusByName _sceAppMgrGetStatusByName
func _sceAppMgrGetStatusByName(appName *byte, appStatus *AppStatus, opt *GetStatusByNameOpt) int32

func GetStatusByNameRaw(appName *byte, appStatus *AppStatus, opt *GetStatusByNameOpt) int32 {
	return _sceAppMgrGetStatusByName(appName, appStatus, opt)
}

//go:linkname _sceAppMgrGetSystemDataFilePlayReady _sceAppMgrGetSystemDataFilePlayReady
func _sceAppMgrGetSystemDataFilePlayReady(location uint32, sdpr *uint64) int32

func GetSystemDataFilePlayReadyRaw(location uint32, sdpr *uint64) int32 {
	return _sceAppMgrGetSystemDataFilePlayReady(location, sdpr)
}

//go:linkname _sceAppMgrGetUserDirPath _sceAppMgrGetUserDirPath
func _sceAppMgrGetUserDirPath(partition UserDirPartition, userDirPath *byte, userDirPathSize common.Size, opt *GetUserDirPathOpt) int32

func GetUserDirPathRaw(partition UserDirPartition, userDirPath *byte, userDirPathSize common.Size, opt *GetUserDirPathOpt) int32 {
	return _sceAppMgrGetUserDirPath(partition, userDirPath, userDirPathSize, opt)
}

//go:linkname _sceAppMgrGetVs0UserDataDrive _sceAppMgrGetVs0UserDataDrive
func _sceAppMgrGetVs0UserDataDrive(rndDriveID *PfsRndDriveId) int32

func GetVs0UserDataDriveRaw(rndDriveID *PfsRndDriveId) int32 {
	return _sceAppMgrGetVs0UserDataDrive(rndDriveID)
}

//go:linkname _sceAppMgrGetVs0UserModuleDrive _sceAppMgrGetVs0UserModuleDrive
func _sceAppMgrGetVs0UserModuleDrive(rndDriveID *PfsRndDriveId) int32

func GetVs0UserModuleDriveRaw(rndDriveID *PfsRndDriveId) int32 {
	return _sceAppMgrGetVs0UserModuleDrive(rndDriveID)
}

//go:linkname _sceAppMgrLaunchAppByUri2 _sceAppMgrLaunchAppByUri2
func _sceAppMgrLaunchAppByUri2(uri *byte, param *LaunchAppByUri2Param, opt *LaunchAppByUri2Opt) int32

func LaunchAppByUri2Raw(uri *byte, param *LaunchAppByUri2Param, opt *LaunchAppByUri2Opt) int32 {
	return _sceAppMgrLaunchAppByUri2(uri, param, opt)
}

//go:linkname _sceAppMgrLaunchVideoStreamingApp _sceAppMgrLaunchVideoStreamingApp
func _sceAppMgrLaunchVideoStreamingApp(extraData unsafe.Pointer, extraDataSize common.Size, param *LaunchVideoStreamingAppOpt) int32

func LaunchVideoStreamingAppRaw(extraData unsafe.Pointer, extraDataSize common.Size, param *LaunchVideoStreamingAppOpt) int32 {
	return _sceAppMgrLaunchVideoStreamingApp(extraData, extraDataSize, param)
}

//go:linkname _sceAppMgrLoadExec _sceAppMgrLoadExec
func _sceAppMgrLoadExec(appPath *byte, argv **byte, optParam *LoadExecOptParam, opt *LoadExecOpt) int32

func LoadExecRaw(appPath *byte, argv **byte, optParam *LoadExecOptParam, opt *LoadExecOpt) int32 {
	return _sceAppMgrLoadExec(appPath, argv, optParam, opt)
}

//go:linkname _sceAppMgrLoadSaveDataSystemFile _sceAppMgrLoadSaveDataSystemFile
func _sceAppMgrLoadSaveDataSystemFile(path *byte, paramSFOBuffer unsafe.Pointer, bufferSize common.Size, opt *LoadSaveDataSystemFileOpt) int32

func LoadSaveDataSystemFileRaw(path *byte, paramSFOBuffer unsafe.Pointer, bufferSize common.Size, opt *LoadSaveDataSystemFileOpt) int32 {
	return _sceAppMgrLoadSaveDataSystemFile(path, paramSFOBuffer, bufferSize, opt)
}

//go:linkname _sceAppMgrLoopBackMount _sceAppMgrLoopBackMount
func _sceAppMgrLoopBackMount(mountID int32, partitionName *byte, mountPoint *byte, opt *LoopBackMountOpt) int32

func LoopBackMountRaw(mountID int32, partitionName *byte, mountPoint *byte, opt *LoopBackMountOpt) int32 {
	return _sceAppMgrLoopBackMount(mountID, partitionName, mountPoint, opt)
}

//go:linkname _sceAppMgrMmsMount _sceAppMgrMmsMount
func _sceAppMgrMmsMount(mountID int32, mountPoint *byte) int32

func MmsMountRaw(mountID int32, mountPoint *byte) int32 {
	return _sceAppMgrMmsMount(mountID, mountPoint)
}

//go:linkname _sceAppMgrPhotoMount _sceAppMgrPhotoMount
func _sceAppMgrPhotoMount(param *PhotoMountParam, opt *PhotoMountOpt) int32

func PhotoMountRaw(param *PhotoMountParam, opt *PhotoMountOpt) int32 {
	return _sceAppMgrPhotoMount(param, opt)
}

//go:linkname _sceAppMgrPspSaveDataRootMount _sceAppMgrPspSaveDataRootMount
func _sceAppMgrPspSaveDataRootMount(mountPoint *byte) int32

func PspSaveDataRootMountRaw(mountPoint *byte) int32 {
	return _sceAppMgrPspSaveDataRootMount(mountPoint)
}

//go:linkname _sceAppMgrReceiveEvent _sceAppMgrReceiveEvent
func _sceAppMgrReceiveEvent(appEvent *Event) int32

func ReceiveEventRaw(appEvent *Event) int32 { return _sceAppMgrReceiveEvent(appEvent) }

//go:linkname _sceAppMgrReceiveEventNum _sceAppMgrReceiveEventNum
func _sceAppMgrReceiveEventNum(eventNum *int32) int32

func ReceiveEventNumRaw(eventNum *int32) int32 { return _sceAppMgrReceiveEventNum(eventNum) }

//go:linkname _sceAppMgrReceiveSystemEvent _sceAppMgrReceiveSystemEvent
func _sceAppMgrReceiveSystemEvent(systemEvent *SystemEvent) int32

func ReceiveSystemEventRaw(systemEvent *SystemEvent) int32 {
	return _sceAppMgrReceiveSystemEvent(systemEvent)
}

//go:linkname _sceAppMgrSaveDataAddMount _sceAppMgrSaveDataAddMount
func _sceAppMgrSaveDataAddMount(mountContext *GenericMountContext) int32

func SaveDataAddMountRaw(mountContext *GenericMountContext) int32 {
	return _sceAppMgrSaveDataAddMount(mountContext)
}

//go:linkname _sceAppMgrSetNetworkDisconnectionWarningDialogState _sceAppMgrSetNetworkDisconnectionWarningDialogState
func _sceAppMgrSetNetworkDisconnectionWarningDialogState(enable int32, optParam *NetworkDisconnectionWarningDialogStateOptParam) int32

func SetNetworkDisconnectionWarningDialogStateRaw(enable int32, optParam *NetworkDisconnectionWarningDialogStateOptParam) int32 {
	return _sceAppMgrSetNetworkDisconnectionWarningDialogState(enable, optParam)
}

//go:linkname _sceAppMgrSetSystemDataFilePlayReady _sceAppMgrSetSystemDataFilePlayReady
func _sceAppMgrSetSystemDataFilePlayReady(location uint32, sdpr *uint64, data unsafe.Pointer, dataSize common.Size) int32

func SetSystemDataFilePlayReadyRaw(location uint32, sdpr *uint64, data unsafe.Pointer, dataSize common.Size) int32 {
	return _sceAppMgrSetSystemDataFilePlayReady(location, sdpr, data, dataSize)
}

//go:linkname _sceAppMgrThemeDataMount _sceAppMgrThemeDataMount
func _sceAppMgrThemeDataMount(contentID *byte, themePath *byte, rifPath *byte, opt *ThemeDataMountOpt) int32

func ThemeDataMountRaw(contentID *byte, themePath *byte, rifPath *byte, opt *ThemeDataMountOpt) int32 {
	return _sceAppMgrThemeDataMount(contentID, themePath, rifPath, opt)
}

//go:linkname _sceAppMgrTrophyMount _sceAppMgrTrophyMount
func _sceAppMgrTrophyMount(mountID int32, processID common.PID, mountPoint *byte) int32

func TrophyMountRaw(mountID int32, processID common.PID, mountPoint *byte) int32 {
	return _sceAppMgrTrophyMount(mountID, processID, mountPoint)
}

//go:linkname _sceAppMgrTrophyMountById _sceAppMgrTrophyMountById
func _sceAppMgrTrophyMountById(mountID int32, titleID *byte, mountPoint *byte, opt *TrophyMountByIdOpt) int32

func TrophyMountByIdRaw(mountID int32, titleID *byte, mountPoint *byte, opt *TrophyMountByIdOpt) int32 {
	return _sceAppMgrTrophyMountById(mountID, titleID, mountPoint, opt)
}

//go:linkname _sceAppMgrUmount _sceAppMgrUmount
func _sceAppMgrUmount(mountPoint *byte) int32

func UmountRaw(mountPoint *byte) int32 { return _sceAppMgrUmount(mountPoint) }

//go:linkname _sceAppMgrUpdateSaveDataParam _sceAppMgrUpdateSaveDataParam
func _sceAppMgrUpdateSaveDataParam(path *byte, opt *UpdateSaveDataParamOpt) int32

func UpdateSaveDataParamRaw(path *byte, opt *UpdateSaveDataParamOpt) int32 {
	return _sceAppMgrUpdateSaveDataParam(path, opt)
}

//go:linkname _sceAppMgrWorkDirMount _sceAppMgrWorkDirMount
func _sceAppMgrWorkDirMount(mountID int32, mountPoint *byte) int32

func WorkDirMountRaw(mountID int32, mountPoint *byte) int32 {
	return _sceAppMgrWorkDirMount(mountID, mountPoint)
}

//go:linkname _sceAppMgrWorkDirMountById _sceAppMgrWorkDirMountById
func _sceAppMgrWorkDirMountById(mountID int32, titleID *byte, mountPoint *byte, opt *WorkDirMountByIdOpt) int32

func WorkDirMountByIdRaw(mountID int32, titleID *byte, mountPoint *byte, opt *WorkDirMountByIdOpt) int32 {
	return _sceAppMgrWorkDirMountById(mountID, titleID, mountPoint, opt)
}

//go:linkname sceAppMgrActivateApp sceAppMgrActivateApp
func sceAppMgrActivateApp(appID int32) int32

func ActivateApp(appID int32) int32 { return sceAppMgrActivateApp(appID) }
