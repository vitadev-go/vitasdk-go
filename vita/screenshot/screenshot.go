//go:build vita

// Generated from psp2/screenshot.h.
package screenshot

import (
	"unsafe"
)

const (
	ErrorInvalidArgument    ErrorCode = 0x80102f01
	ErrorNoMemory           ErrorCode = 0x80102f02
	ErrorFileNotFound       ErrorCode = 0x80102f03
	ErrorNotSupportedFormat ErrorCode = 0x80102f04
	ErrorMediaFull          ErrorCode = 0x80102f05
	ErrorInternal           ErrorCode = 0x80102f06
)

// ErrorCode matches SceScreenshotErrorCode from psp2/screenshot.h.
type ErrorCode uint32

// Param matches SceScreenShotParam from psp2/screenshot.h.
type Param struct {
	PhotoTitle  *uint32
	GameTitle   *uint32
	GameComment *uint32
	Reserved    unsafe.Pointer
}

//go:linkname sceScreenShotSetParam sceScreenShotSetParam
func sceScreenShotSetParam(param *Param) int32

func SetParam(param *Param) int32 { return sceScreenShotSetParam(param) }

//go:linkname sceScreenShotSetOverlayImage sceScreenShotSetOverlayImage
func sceScreenShotSetOverlayImage(filepath *byte, offsetX int32, offsetY int32) int32

func SetOverlayImage(filepath *byte, offsetX int32, offsetY int32) int32 {
	return sceScreenShotSetOverlayImage(filepath, offsetX, offsetY)
}

//go:linkname sceScreenShotDisable sceScreenShotDisable
func sceScreenShotDisable() int32

func Disable() int32 { return sceScreenShotDisable() }

//go:linkname sceScreenShotEnable sceScreenShotEnable
func sceScreenShotEnable() int32

func Enable() int32 { return sceScreenShotEnable() }
