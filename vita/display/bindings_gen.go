//go:build vita

// Generated from psp2/display.h, psp2common/display.h.
package display

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	ErrorOK                  ErrorCode = 0
	ErrorInvalidHead         ErrorCode = 0x80290000
	ErrorInvalidValue        ErrorCode = 0x80290001
	ErrorInvalidAddr         ErrorCode = 0x80290002
	ErrorInvalidPixelformat  ErrorCode = 0x80290003
	ErrorInvalidPitch        ErrorCode = 0x80290004
	ErrorInvalidResolution   ErrorCode = 0x80290005
	ErrorInvalidUpdatetiming ErrorCode = 0x80290006
	ErrorNoFrameBuffer       ErrorCode = 0x80290007
	ErrorNoPixelData         ErrorCode = 0x80290008
	ErrorNoOutputSignal      ErrorCode = 0x80290009
)

const (
	PixelformatA8b8g8r8    PixelFormat = 0
	PixelformatA2b10g10r10 PixelFormat = 0x60800000
)

const (
	SetbufImmediate  SetBufSync = 0
	SetbufNextframe  SetBufSync = 1
	SceDisplaySetbuf SetBufSync = 0xffffffff
)

const (
	FramebufFlagShared   FrameBufFlag = 0x40000
	FramebufFlagBilinear FrameBufFlag = 0x100000
)

const (
	FramebufGameApp  FrameBufType = 0
	FramebufLivearea FrameBufType = 1
)

const (
	HeadMainLCDOLED Head = 0
	HeadHdmi        Head = 1
	HeadSubLCD      Head = 2
)

const (
	ScreenmodeInternal960x544         ScreenModeId = 0
	ScreenmodeInternal960x5441375x567 ScreenModeId = 0x20
	ScreenmodeInternal960x540         ScreenModeId = 0x80
	ScreenmodeExternal720x480858x525  ScreenModeId = 0x8300
	ScreenmodeExternal720x480858x526  ScreenModeId = 0x8370
	ScreenmodeExternal720x576864x625  ScreenModeId = 0x8480
	ScreenmodeExternal720x575864x626  ScreenModeId = 0x84f0
	ScreenmodeExternal1080i60hz       ScreenModeId = 0x8500
	ScreenmodeExternal1080i50hz       ScreenModeId = 0x8580
	ScreenmodeExternal720p60hz        ScreenModeId = 0x8600
	ScreenmodeExternal720p50hz        ScreenModeId = 0x8680
	ScreenmodeExternal1080p60hz       ScreenModeId = 0x8710
	ScreenmodeExternal1080p24hz       ScreenModeId = 0x8730
	ScreenmodeExternal1080p50hz       ScreenModeId = 0x8790
	Screenmode1280x7201428x775        ScreenModeId = 0x8900
)

const (
	ScanmodeProgressive ScanMode = 0
	ScanmodeInterlaced  ScanMode = 1
)

const (
	FramebufForCompatFlagBilinear FrameBufForCompatFlag = 0x100000
)

// ErrorCode matches SceDisplayErrorCode from psp2common/display.h.
type ErrorCode uint32

// PixelFormat matches SceDisplayPixelFormat from psp2common/display.h.
type PixelFormat uint32

// SetBufSync matches SceDisplaySetBufSync from psp2common/display.h.
type SetBufSync uint32

// FrameBufFlag matches SceDisplayFrameBufFlag from psp2common/display.h.
type FrameBufFlag uint32

// FrameBufExt matches SceDisplayFrameBufExt from psp2common/display.h.
type FrameBufExt struct {
	Size        common.Size
	Base        unsafe.Pointer
	Pitch       uint32
	Pixelformat uint32
	Width       uint32
	Height      uint32
	Flags       uint32
}

// FrameBufType matches SceDisplayFrameBufType from psp2common/display.h.
type FrameBufType uint8

// Head matches SceDisplayHead from psp2common/display.h.
type Head uint8

// ScreenModeId matches SceDisplayScreenModeId from psp2common/display.h.
type ScreenModeId uint16

// ScreenMode matches SceDisplayScreenMode from psp2common/display.h.
type ScreenMode = uint32

// ScanMode matches SceDisplayScanMode from psp2common/display.h.
type ScanMode uint8

// CaptureFrameBuf matches SceDisplayCaptureFrameBuf from psp2common/display.h.
type CaptureFrameBuf struct {
	Size        common.Size
	Base        unsafe.Pointer
	Pitch       uint32
	Pixelformat uint32
	Width       uint32
	Height      uint32
}

// ResolutionInfo matches SceDisplayResolutionInfo from psp2common/display.h.
type ResolutionInfo struct {
	Size         common.Size
	ScreenMode   ScreenMode
	Width        uint32
	Height       uint32
	OutputFormat uint32
	ScanMode     uint32
	Fps          float32
}

// GetFrameBufInternalOpt matches SceDisplayGetFrameBufInternalOpt from psp2/display.h.
type GetFrameBufInternalOpt struct {
	UpdateTimingMode SetBufSync
	FrameBufSize     common.Size
	Reserved         [2]uint32
}

// GetFrameBufOpt matches SceDisplayGetFrameBufOpt from psp2/display.h.
type GetFrameBufOpt struct {
	FrameBufSize common.Size
	Reserved     uint32
}

// GetResolutionInfoInternalOpt matches SceDisplayGetResolutionInfoInternalOpt from psp2/display.h.
type GetResolutionInfoInternalOpt struct {
	InfoSize common.Size
	Reserved uint32
}

// FrameBufForCompat matches SceDisplayFrameBufForCompat from psp2/display.h.
type FrameBufForCompat struct {
	Size        common.Size
	Base        unsafe.Pointer
	Pitch       uint32
	Pixelformat uint32
	Width       uint32
	Height      uint32
	Flags       uint32
}

// FrameBufForCompatFlag matches SceDisplayFrameBufForCompatFlag from psp2/display.h.
type FrameBufForCompatFlag uint32

// SetFrameBufForCompatOpt matches SceDisplaySetFrameBufForCompatOpt from psp2/display.h.
type SetFrameBufForCompatOpt struct {
	ScaleY              uint32
	FrameBuf            *FrameBufForCompat
	CaptureFrameBuf     *CaptureFrameBuf
	FrameBufSize        common.Size
	CaptureFrameBufSize common.Size
	Reserved            uint32
}

// SetFrameBufOpt matches SceDisplaySetFrameBufOpt from psp2/display.h.
type SetFrameBufOpt struct {
	FrameBufSize common.Size
	Reserved     uint32
}

// SetFrameBufInternalOpt matches SceDisplaySetFrameBufInternalOpt from psp2/display.h.
type SetFrameBufInternalOpt struct {
	UpdateTimingMode SetBufSync
	FrameBufSize     common.Size
	Reserved         [2]uint32
}

//go:linkname sceDisplayGetFrameBuf sceDisplayGetFrameBuf
func sceDisplayGetFrameBuf(pParam *FrameBuf, sync SetBufSync) int32

func GetFrameBuf(pParam *FrameBuf, sync SetBufSync) int32 { return sceDisplayGetFrameBuf(pParam, sync) }

//go:linkname sceDisplayGetPrimaryHead sceDisplayGetPrimaryHead
func sceDisplayGetPrimaryHead() int32

func GetPrimaryHead() int32 { return sceDisplayGetPrimaryHead() }

//go:linkname sceDisplayGetRefreshRate sceDisplayGetRefreshRate
func sceDisplayGetRefreshRate(pFps *float32) int32

func GetRefreshRate(pFps *float32) int32 { return sceDisplayGetRefreshRate(pFps) }

//go:linkname sceDisplayGetMaximumFrameBufResolution sceDisplayGetMaximumFrameBufResolution
func sceDisplayGetMaximumFrameBufResolution(width *int32, height *int32) int32

func GetMaximumFrameBufResolution(width *int32, height *int32) int32 {
	return sceDisplayGetMaximumFrameBufResolution(width, height)
}

//go:linkname sceDisplayGetVcount sceDisplayGetVcount
func sceDisplayGetVcount() int32

func GetVcount() int32 { return sceDisplayGetVcount() }

//go:linkname sceDisplayGetVcountInternal sceDisplayGetVcountInternal
func sceDisplayGetVcountInternal(arg0 int32) int32

func GetVcountInternal(arg0 int32) int32 { return sceDisplayGetVcountInternal(arg0) }

//go:linkname sceDisplayWaitVblankStartCB sceDisplayWaitVblankStartCB
func sceDisplayWaitVblankStartCB() int32

func WaitVblankStartCB() int32 { return sceDisplayWaitVblankStartCB() }

//go:linkname sceDisplayWaitVblankStartMulti sceDisplayWaitVblankStartMulti
func sceDisplayWaitVblankStartMulti(vcount uint32) int32

func WaitVblankStartMulti(vcount uint32) int32 { return sceDisplayWaitVblankStartMulti(vcount) }

//go:linkname sceDisplayWaitVblankStartMultiCB sceDisplayWaitVblankStartMultiCB
func sceDisplayWaitVblankStartMultiCB(vcount uint32) int32

func WaitVblankStartMultiCB(vcount uint32) int32 { return sceDisplayWaitVblankStartMultiCB(vcount) }

//go:linkname sceDisplayWaitSetFrameBuf sceDisplayWaitSetFrameBuf
func sceDisplayWaitSetFrameBuf() int32

func WaitSetFrameBuf() int32 { return sceDisplayWaitSetFrameBuf() }

//go:linkname sceDisplayWaitSetFrameBufCB sceDisplayWaitSetFrameBufCB
func sceDisplayWaitSetFrameBufCB() int32

func WaitSetFrameBufCB() int32 { return sceDisplayWaitSetFrameBufCB() }

//go:linkname sceDisplayWaitSetFrameBufMulti sceDisplayWaitSetFrameBufMulti
func sceDisplayWaitSetFrameBufMulti(vcount uint32) int32

func WaitSetFrameBufMulti(vcount uint32) int32 { return sceDisplayWaitSetFrameBufMulti(vcount) }

//go:linkname sceDisplayWaitSetFrameBufMultiCB sceDisplayWaitSetFrameBufMultiCB
func sceDisplayWaitSetFrameBufMultiCB(vcount uint32) int32

func WaitSetFrameBufMultiCB(vcount uint32) int32 { return sceDisplayWaitSetFrameBufMultiCB(vcount) }

//go:linkname sceDisplayRegisterVblankStartCallback sceDisplayRegisterVblankStartCallback
func sceDisplayRegisterVblankStartCallback(uid common.UID) int32

func RegisterVblankStartCallback(uid common.UID) int32 {
	return sceDisplayRegisterVblankStartCallback(uid)
}

//go:linkname sceDisplayUnregisterVblankStartCallback sceDisplayUnregisterVblankStartCallback
func sceDisplayUnregisterVblankStartCallback(uid common.UID) int32

func UnregisterVblankStartCallback(uid common.UID) int32 {
	return sceDisplayUnregisterVblankStartCallback(uid)
}

//go:linkname _sceDisplayGetFrameBuf _sceDisplayGetFrameBuf
func _sceDisplayGetFrameBuf(frameBuf *FrameBuf, sync SetBufSync, opt *GetFrameBufOpt) int32

func GetFrameBufRaw(frameBuf *FrameBuf, sync SetBufSync, opt *GetFrameBufOpt) int32 {
	return _sceDisplayGetFrameBuf(frameBuf, sync, opt)
}

//go:linkname _sceDisplayGetFrameBufInternal _sceDisplayGetFrameBufInternal
func _sceDisplayGetFrameBufInternal(head Head, fbIdx FrameBufType, frameBuf *FrameBuf, opt *GetFrameBufInternalOpt) int32

func GetFrameBufInternalRaw(head Head, fbIdx FrameBufType, frameBuf *FrameBuf, opt *GetFrameBufInternalOpt) int32 {
	return _sceDisplayGetFrameBufInternal(head, fbIdx, frameBuf, opt)
}

//go:linkname _sceDisplayGetMaximumFrameBufResolution _sceDisplayGetMaximumFrameBufResolution
func _sceDisplayGetMaximumFrameBufResolution(width *uint32, height *uint32) int32

func GetMaximumFrameBufResolutionRaw(width *uint32, height *uint32) int32 {
	return _sceDisplayGetMaximumFrameBufResolution(width, height)
}

//go:linkname _sceDisplayGetResolutionInfoInternal _sceDisplayGetResolutionInfoInternal
func _sceDisplayGetResolutionInfoInternal(head Head, info *ResolutionInfo, opt *GetResolutionInfoInternalOpt) int32

func GetResolutionInfoInternalRaw(head Head, info *ResolutionInfo, opt *GetResolutionInfoInternalOpt) int32 {
	return _sceDisplayGetResolutionInfoInternal(head, info, opt)
}

//go:linkname _sceDisplaySetFrameBuf _sceDisplaySetFrameBuf
func _sceDisplaySetFrameBuf(frameBuf *FrameBuf, sync SetBufSync, opt *SetFrameBufOpt) int32

func SetFrameBufRaw(frameBuf *FrameBuf, sync SetBufSync, opt *SetFrameBufOpt) int32 {
	return _sceDisplaySetFrameBuf(frameBuf, sync, opt)
}

//go:linkname _sceDisplaySetFrameBufForCompat _sceDisplaySetFrameBufForCompat
func _sceDisplaySetFrameBufForCompat(dstX int32, dstY int32, scaleX uint32, opt *SetFrameBufForCompatOpt) int32

func SetFrameBufForCompatRaw(dstX int32, dstY int32, scaleX uint32, opt *SetFrameBufForCompatOpt) int32 {
	return _sceDisplaySetFrameBufForCompat(dstX, dstY, scaleX, opt)
}

//go:linkname _sceDisplaySetFrameBufInternal _sceDisplaySetFrameBufInternal
func _sceDisplaySetFrameBufInternal(head Head, fbIdx FrameBufType, frameBuf *FrameBuf, opt *SetFrameBufInternalOpt) int32

func SetFrameBufInternalRaw(head Head, fbIdx FrameBufType, frameBuf *FrameBuf, opt *SetFrameBufInternalOpt) int32 {
	return _sceDisplaySetFrameBufInternal(head, fbIdx, frameBuf, opt)
}
