//go:build vita

// Generated from psp2/common_dialog.h.
package common_dialog

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/gxm"
	"github.com/vitadev-go/vitasdk-go/vita/system_param"
)

const (
	ErrorBusy                     ErrorCode = 0x80020401
	ErrorNull                     ErrorCode = 0x80020402
	ErrorInvalidArgument          ErrorCode = 0x80020403
	ErrorNotRunning               ErrorCode = 0x80020404
	ErrorNotSupported             ErrorCode = 0x80020405
	ErrorIllegalCallerThread      ErrorCode = 0x80020406
	ErrorNotConfigured            ErrorCode = 0x80020407
	ErrorNotAvailable             ErrorCode = 0x80020408
	ErrorNotFinished              ErrorCode = 0x80020410
	ErrorNotInUse                 ErrorCode = 0x80020411
	ErrorInvalidColorFormat       ErrorCode = 0x80020420
	ErrorInvalidSurfaceResolution ErrorCode = 0x80020421
	ErrorInvalidSurfaceStride     ErrorCode = 0x80020422
	ErrorInvalidSurfaceType       ErrorCode = 0x80020423
	ErrorWithinScene              ErrorCode = 0x80020424
	ErrorIMEInUse                 ErrorCode = 0x80020430
	ErrorInvalidLanguage          ErrorCode = 0x80020431
	ErrorInvalidEnterButtonAssign ErrorCode = 0x80020432
	ErrorInvalidInfobarParam      ErrorCode = 0x80020433
	ErrorInvalidBgColor           ErrorCode = 0x80020434
	ErrorInvalidDimmerColor       ErrorCode = 0x80020435
	ErrorGXMIsUninitialized       ErrorCode = 0x80020436
	ErrorUnexpectedFatal          ErrorCode = 0x8002047f
)

const (
	StatusNone     Status = 0
	StatusRunning  Status = 1
	StatusFinished Status = 2
)

const (
	ResultOK           Result = 0
	ResultUserCanceled Result = 1
	ResultAborted      Result = 2
)

const (
	MagicNumber uint32 = 0xc0d1a109
)

// ErrorCode matches SceCommonDialogErrorCode from psp2/common_dialog.h.
type ErrorCode uint32

// ConfigParam matches SceCommonDialogConfigParam from psp2/common_dialog.h.
type ConfigParam struct {
	SdkVersion        uint32
	Language          system_param.Lang
	EnterButtonAssign system_param.EnterButtonAssign
	Reserved          [32]uint8
}

// Status matches SceCommonDialogStatus from psp2/common_dialog.h.
type Status uint8

// Result matches SceCommonDialogResult from psp2/common_dialog.h.
type Result uint8

// RenderTargetInfo matches SceCommonDialogRenderTargetInfo from psp2/common_dialog.h.
type RenderTargetInfo struct {
	DepthSurfaceData unsafe.Pointer
	ColorSurfaceData unsafe.Pointer
	SurfaceType      gxm.ColorSurfaceType
	ColorFormat      gxm.ColorFormat
	Width            uint32
	Height           uint32
	StrideInPixels   uint32
	Reserved         [32]uint8
}

// UpdateParam matches SceCommonDialogUpdateParam from psp2/common_dialog.h.
type UpdateParam struct {
	RenderTarget      RenderTargetInfo
	DisplaySyncObject *gxm.SyncObject
	Reserved          [32]uint8
}

// InfobarParam matches SceCommonDialogInfobarParam from psp2/common_dialog.h.
type InfobarParam struct {
	Visibility   int32
	Color        int32
	Transparency int32
	Reserved     [32]uint8
}

// Color matches SceCommonDialogColor from psp2/common_dialog.h.
type Color struct {
	R uint8
	G uint8
	B uint8
	A uint8
}

// BgColor matches SceCommonDialogBgColor from psp2/common_dialog.h.
type BgColor = Color

// Param matches SceCommonDialogParam from psp2/common_dialog.h.
type Param struct {
	InfobarParam *InfobarParam
	BgColor      *Color
	DimmerColor  *Color
	Reserved     [60]uint8
	Magic        uint32
}

//go:linkname sceCommonDialogSetConfigParam sceCommonDialogSetConfigParam
func sceCommonDialogSetConfigParam(configParam *ConfigParam) int32

func SetConfigParam(configParam *ConfigParam) int32 {
	return sceCommonDialogSetConfigParam(configParam)
}

//go:linkname sceCommonDialogUpdate sceCommonDialogUpdate
func sceCommonDialogUpdate(updateParam *UpdateParam) int32

func Update(updateParam *UpdateParam) int32 { return sceCommonDialogUpdate(updateParam) }
