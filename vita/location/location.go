//go:build vita

// Generated from psp2/location.h.
package location

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/rtc"
)

const (
	Success                     ErrorCode = 0
	InfoUndeterminedLocation    ErrorCode = 0x80101200
	InfoInsufficientInformation ErrorCode = 0x80101201
	InfoGetLocationCanceled     ErrorCode = 0x80101202
	InfoDeniedByUser            ErrorCode = 0x80101203
	ErrorInvalidAddress         ErrorCode = 0x80101204
	ErrorInvalidHandle          ErrorCode = 0x80101205
	ErrorNoMemory               ErrorCode = 0x80101206
	ErrorTooManyHandles         ErrorCode = 0x80101207
	ErrorInvalidLocationMethod  ErrorCode = 0x80101208
	ErrorInvalidHeadingMethod   ErrorCode = 0x80101209
	ErrorMultipleCallback       ErrorCode = 0x8010120a
	ErrorNotRunningCallback     ErrorCode = 0x8010120b
	ErrorDialogResultNone       ErrorCode = 0x8010120c
	ErrorDisableApplication     ErrorCode = 0x8010120d
	ErrorMultipleConfirm        ErrorCode = 0x8010120e
	ErrorUnauthorized           ErrorCode = 0x80101280
	ErrorProviderUnavailable    ErrorCode = 0x80101281
	ErrorFileIO                 ErrorCode = 0x80101282
	ErrorInvalidFileFormat      ErrorCode = 0x80101283
	ErrorTimeOut                ErrorCode = 0x80101284
	ErrorNoServerMemory         ErrorCode = 0x80101285
	ErrorInvalidTitleID         ErrorCode = 0x80101286
	ErrorFatalError             ErrorCode = 0x801012ff
)

const (
	DialogStatusIdle        DialogStatus = 0
	DialogStatusRunning     DialogStatus = 1
	DialogStatusFinished    DialogStatus = 2
	SceLocationDialogStatus DialogStatus = 0xffffffff
)

const (
	DialogResultNone        DialogResult = 0
	DialogResultDisable     DialogResult = 1
	DialogResultEnable      DialogResult = 2
	SceLocationDialogResult DialogResult = 0xffffffff
)

const (
	PermissionApplicationNone        PermissionApplicationStatus = 0
	PermissionApplicationInit        PermissionApplicationStatus = 1
	PermissionApplicationDeny        PermissionApplicationStatus = 2
	PermissionApplicationAllow       PermissionApplicationStatus = 3
	SceLocationPermissionApplication PermissionApplicationStatus = 0xffffffff
)

const (
	PermissionDeny        PermissionStatus = 0
	PermissionAllow       PermissionStatus = 1
	SceLocationPermission PermissionStatus = 0xffffffff
)

const (
	LmethodNone             LocationMethod = 0
	LmethodAgpsAnd3gAndWifi LocationMethod = 1
	LmethodGPSAndWifi       LocationMethod = 2
	LmethodWifi             LocationMethod = 3
	Lmethod3g               LocationMethod = 4
	LmethodGPS              LocationMethod = 5
	SceLocationLmethod      LocationMethod = 0xffffffff
)

const (
	HmethodNone        HeadingMethod = 0
	HmethodAuto        HeadingMethod = 1
	HmethodVertical    HeadingMethod = 2
	HmethodHorizontal  HeadingMethod = 3
	HmethodCamera      HeadingMethod = 4
	SceLocationHmethod HeadingMethod = 0xffffffff
)

// ErrorCode matches SceLocationErrorCode from psp2/location.h.
type ErrorCode uint32

// Handle matches SceLocationHandle from psp2/location.h.
type Handle = uint32

// DialogStatus matches SceLocationDialogStatus from psp2/location.h.
type DialogStatus uint32

// DialogResult matches SceLocationDialogResult from psp2/location.h.
type DialogResult uint32

// PermissionApplicationStatus matches SceLocationPermissionApplicationStatus from psp2/location.h.
type PermissionApplicationStatus uint32

// PermissionStatus matches SceLocationPermissionStatus from psp2/location.h.
type PermissionStatus uint32

// LocationMethod matches SceLocationLocationMethod from psp2/location.h.
type LocationMethod uint32

// HeadingMethod matches SceLocationHeadingMethod from psp2/location.h.
type HeadingMethod uint32

// LocationInfo matches SceLocationLocationInfo from psp2/location.h.
type LocationInfo struct {
	Latitude  float64
	Longitude float64
	Altitude  float64
	Accuracy  float32
	Reserve   float32
	Direction float32
	Speed     float32
	Timestamp rtc.Tick
}

// HeadingInfo matches SceLocationHeadingInfo from psp2/location.h.
type HeadingInfo struct {
	TrueHeading    float32
	HeadingVectorX float32
	HeadingVectorY float32
	HeadingVectorZ float32
	Reserve        float32
	Reserve2       float32
	Timestamp      rtc.Tick
}

// LocationInfoCallback matches SceLocationLocationInfoCallback from psp2/location.h.
type LocationInfoCallback = unsafe.Pointer

// HeadingInfoCallback matches SceLocationHeadingInfoCallback from psp2/location.h.
type HeadingInfoCallback = unsafe.Pointer

// PermissionInfo matches SceLocationPermissionInfo from psp2/location.h.
type PermissionInfo struct {
	Parentalstatus    PermissionStatus
	Mainstatus        PermissionStatus
	Applicationstatus PermissionApplicationStatus
	Unk0x0c           int32
	Unk0x10           int32
}

//go:linkname sceLocationOpen sceLocationOpen
func sceLocationOpen(handle *Handle, locateMethod LocationMethod, headingMethod HeadingMethod) int32

func Open(handle *Handle, locateMethod LocationMethod, headingMethod HeadingMethod) int32 {
	return sceLocationOpen(handle, locateMethod, headingMethod)
}

//go:linkname sceLocationClose sceLocationClose
func sceLocationClose(handle Handle) int32

func Close(handle Handle) int32 { return sceLocationClose(handle) }

//go:linkname sceLocationReopen sceLocationReopen
func sceLocationReopen(handle Handle, locateMethod LocationMethod, headingMethod HeadingMethod) int32

func Reopen(handle Handle, locateMethod LocationMethod, headingMethod HeadingMethod) int32 {
	return sceLocationReopen(handle, locateMethod, headingMethod)
}

//go:linkname sceLocationGetMethod sceLocationGetMethod
func sceLocationGetMethod(handle Handle, locateMethod *LocationMethod, headingMethod *HeadingMethod) int32

func GetMethod(handle Handle, locateMethod *LocationMethod, headingMethod *HeadingMethod) int32 {
	return sceLocationGetMethod(handle, locateMethod, headingMethod)
}

//go:linkname sceLocationGetLocation sceLocationGetLocation
func sceLocationGetLocation(handle Handle, locationInfo *LocationInfo) int32

func GetLocation(handle Handle, locationInfo *LocationInfo) int32 {
	return sceLocationGetLocation(handle, locationInfo)
}

//go:linkname sceLocationCancelGetLocation sceLocationCancelGetLocation
func sceLocationCancelGetLocation(handle Handle) int32

func CancelGetLocation(handle Handle) int32 { return sceLocationCancelGetLocation(handle) }

//go:linkname sceLocationStartLocationCallback sceLocationStartLocationCallback
func sceLocationStartLocationCallback(handle Handle, distance uint32, callback LocationInfoCallback, userdata unsafe.Pointer) int32

func StartLocationCallback(handle Handle, distance uint32, callback LocationInfoCallback, userdata unsafe.Pointer) int32 {
	return sceLocationStartLocationCallback(handle, distance, callback, userdata)
}

//go:linkname sceLocationStopLocationCallback sceLocationStopLocationCallback
func sceLocationStopLocationCallback(handle Handle) int32

func StopLocationCallback(handle Handle) int32 { return sceLocationStopLocationCallback(handle) }

//go:linkname sceLocationGetHeading sceLocationGetHeading
func sceLocationGetHeading(handle Handle, headingInfo *HeadingInfo) int32

func GetHeading(handle Handle, headingInfo *HeadingInfo) int32 {
	return sceLocationGetHeading(handle, headingInfo)
}

//go:linkname sceLocationStartHeadingCallback sceLocationStartHeadingCallback
func sceLocationStartHeadingCallback(handle Handle, difference uint32, callback HeadingInfoCallback, userdata unsafe.Pointer) int32

func StartHeadingCallback(handle Handle, difference uint32, callback HeadingInfoCallback, userdata unsafe.Pointer) int32 {
	return sceLocationStartHeadingCallback(handle, difference, callback, userdata)
}

//go:linkname sceLocationStopHeadingCallback sceLocationStopHeadingCallback
func sceLocationStopHeadingCallback(handle Handle) int32

func StopHeadingCallback(handle Handle) int32 { return sceLocationStopHeadingCallback(handle) }

//go:linkname sceLocationConfirm sceLocationConfirm
func sceLocationConfirm(handle Handle) int32

func Confirm(handle Handle) int32 { return sceLocationConfirm(handle) }

//go:linkname sceLocationConfirmGetStatus sceLocationConfirmGetStatus
func sceLocationConfirmGetStatus(handle Handle, status *DialogStatus) int32

func ConfirmGetStatus(handle Handle, status *DialogStatus) int32 {
	return sceLocationConfirmGetStatus(handle, status)
}

//go:linkname sceLocationConfirmGetResult sceLocationConfirmGetResult
func sceLocationConfirmGetResult(handle Handle, result *DialogResult) int32

func ConfirmGetResult(handle Handle, result *DialogResult) int32 {
	return sceLocationConfirmGetResult(handle, result)
}

//go:linkname sceLocationConfirmAbort sceLocationConfirmAbort
func sceLocationConfirmAbort(handle Handle) int32

func ConfirmAbort(handle Handle) int32 { return sceLocationConfirmAbort(handle) }

//go:linkname sceLocationGetPermission sceLocationGetPermission
func sceLocationGetPermission(handle Handle, info *PermissionInfo) int32

func GetPermission(handle Handle, info *PermissionInfo) int32 {
	return sceLocationGetPermission(handle, info)
}

//go:linkname sceLocationSetGpsEmulationFile sceLocationSetGpsEmulationFile
func sceLocationSetGpsEmulationFile(filename *uint8) int32

func SetGpsEmulationFile(filename *uint8) int32 { return sceLocationSetGpsEmulationFile(filename) }
