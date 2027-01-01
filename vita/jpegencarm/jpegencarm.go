//go:build vita

// Generated from psp2/jpegencarm.h.
package jpegencarm

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	ErrorImageSize          ErrorCode = 0x80650300
	ErrorInsufficientBuffer ErrorCode = 0x80650301
	ErrorInvalidCompRatio   ErrorCode = 0x80650302
	ErrorInvalidPixelformat ErrorCode = 0x80650303
	ErrorInvalidHeaderMode  ErrorCode = 0x80650304
	ErrorInvalidPointer     ErrorCode = 0x80650305
)

const (
	PixelformatYcbcr420 JpegArmEncoderPixelFormat = 8
	PixelformatYcbcr422 JpegArmEncoderPixelFormat = 9
)

const (
	HeaderModeJPEG  JpegArmEncoderHeaderMode = 0
	HeaderModeMjpeg JpegArmEncoderHeaderMode = 1
)

const (
	MinCompRatio     int32 = 1
	DefaultCompRatio int32 = 0x40
	MaxCompRatio     int32 = 0xff
)

// JpegArmEncoderContext matches SceJpegArmEncoderContext from psp2/jpegencarm.h.
type JpegArmEncoderContext = unsafe.Pointer

// ErrorCode matches SceJpegEncArmErrorCode from psp2/jpegencarm.h.
type ErrorCode uint32

// JpegArmEncoderPixelFormat matches SceJpegArmEncoderPixelFormat from psp2/jpegencarm.h.
type JpegArmEncoderPixelFormat uint8

// JpegArmEncoderHeaderMode matches SceJpegArmEncoderHeaderMode from psp2/jpegencarm.h.
type JpegArmEncoderHeaderMode uint8

//go:linkname sceJpegArmEncoderGetContextSize sceJpegArmEncoderGetContextSize
func sceJpegArmEncoderGetContextSize() common.Size

func JpegArmEncoderGetContextSize() common.Size { return sceJpegArmEncoderGetContextSize() }

//go:linkname sceJpegArmEncoderInit sceJpegArmEncoderInit
func sceJpegArmEncoderInit(context JpegArmEncoderContext, inWidth uint16, inHeight uint16, pixelformat JpegArmEncoderPixelFormat, outBuffer unsafe.Pointer, outSize common.Size) int32

func JpegArmEncoderInit(context JpegArmEncoderContext, inWidth uint16, inHeight uint16, pixelformat JpegArmEncoderPixelFormat, outBuffer unsafe.Pointer, outSize common.Size) int32 {
	return sceJpegArmEncoderInit(context, inWidth, inHeight, pixelformat, outBuffer, outSize)
}

//go:linkname sceJpegArmEncoderEnd sceJpegArmEncoderEnd
func sceJpegArmEncoderEnd(context JpegArmEncoderContext) int32

func JpegArmEncoderEnd(context JpegArmEncoderContext) int32 { return sceJpegArmEncoderEnd(context) }

//go:linkname sceJpegArmEncoderEncode sceJpegArmEncoderEncode
func sceJpegArmEncoderEncode(context JpegArmEncoderContext, inBuffer unsafe.Pointer) int32

func JpegArmEncoderEncode(context JpegArmEncoderContext, inBuffer unsafe.Pointer) int32 {
	return sceJpegArmEncoderEncode(context, inBuffer)
}

//go:linkname sceJpegArmEncoderSetCompressionRatio sceJpegArmEncoderSetCompressionRatio
func sceJpegArmEncoderSetCompressionRatio(context JpegArmEncoderContext, ratio uint8) int32

func JpegArmEncoderSetCompressionRatio(context JpegArmEncoderContext, ratio uint8) int32 {
	return sceJpegArmEncoderSetCompressionRatio(context, ratio)
}

//go:linkname sceJpegArmEncoderSetOutputAddr sceJpegArmEncoderSetOutputAddr
func sceJpegArmEncoderSetOutputAddr(context JpegArmEncoderContext, outBuffer unsafe.Pointer, outSize common.Size) int32

func JpegArmEncoderSetOutputAddr(context JpegArmEncoderContext, outBuffer unsafe.Pointer, outSize common.Size) int32 {
	return sceJpegArmEncoderSetOutputAddr(context, outBuffer, outSize)
}

//go:linkname sceJpegArmEncoderSetValidRegion sceJpegArmEncoderSetValidRegion
func sceJpegArmEncoderSetValidRegion(context JpegArmEncoderContext, regionWidth uint16, regionHeight uint16) int32

func JpegArmEncoderSetValidRegion(context JpegArmEncoderContext, regionWidth uint16, regionHeight uint16) int32 {
	return sceJpegArmEncoderSetValidRegion(context, regionWidth, regionHeight)
}

//go:linkname sceJpegArmEncoderSetHeaderMode sceJpegArmEncoderSetHeaderMode
func sceJpegArmEncoderSetHeaderMode(context JpegArmEncoderContext, mode JpegArmEncoderHeaderMode) int32

func JpegArmEncoderSetHeaderMode(context JpegArmEncoderContext, mode JpegArmEncoderHeaderMode) int32 {
	return sceJpegArmEncoderSetHeaderMode(context, mode)
}
