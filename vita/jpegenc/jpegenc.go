//go:build vita

// Generated from psp2/jpegenc.h.
package jpegenc

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	InitParamOptionNone         OderInitParamOption = 0
	InitParamOptionLpddr2Memory OderInitParamOption = 1
)

// OderInitParamOption matches SceJpegEncoderInitParamOption from psp2/jpegenc.h.
type OderInitParamOption uint8

// OderInitParam matches SceJpegEncoderInitParam from psp2/jpegenc.h.
type OderInitParam struct {
	Size        common.Size
	InWidth     int32
	InHeight    int32
	PixelFormat int32
	OutBuffer   unsafe.Pointer
	OutSize     common.Size
	Option      int32
}

//go:linkname sceJpegEncoderInit sceJpegEncoderInit
func sceJpegEncoderInit(context OderContext, inWidth int32, inHeight int32, pixelformat OderPixelFormat, outBuffer unsafe.Pointer, outSize common.Size) int32

func OderInit(context OderContext, inWidth int32, inHeight int32, pixelformat OderPixelFormat, outBuffer unsafe.Pointer, outSize common.Size) int32 {
	return sceJpegEncoderInit(context, inWidth, inHeight, pixelformat, outBuffer, outSize)
}

//go:linkname sceJpegEncoderInitWithParam sceJpegEncoderInitWithParam
func sceJpegEncoderInitWithParam(context OderContext, initParam *OderInitParam) int32

func OderInitWithParam(context OderContext, initParam *OderInitParam) int32 {
	return sceJpegEncoderInitWithParam(context, initParam)
}

//go:linkname sceJpegEncoderEnd sceJpegEncoderEnd
func sceJpegEncoderEnd(context OderContext) int32

func OderEnd(context OderContext) int32 { return sceJpegEncoderEnd(context) }

//go:linkname sceJpegEncoderEncode sceJpegEncoderEncode
func sceJpegEncoderEncode(context OderContext, inBuffer unsafe.Pointer) int32

func OderEncode(context OderContext, inBuffer unsafe.Pointer) int32 {
	return sceJpegEncoderEncode(context, inBuffer)
}

//go:linkname sceJpegEncoderSetCompressionRatio sceJpegEncoderSetCompressionRatio
func sceJpegEncoderSetCompressionRatio(context OderContext, ratio int32) int32

func OderSetCompressionRatio(context OderContext, ratio int32) int32 {
	return sceJpegEncoderSetCompressionRatio(context, ratio)
}

//go:linkname sceJpegEncoderSetOutputAddr sceJpegEncoderSetOutputAddr
func sceJpegEncoderSetOutputAddr(context OderContext, outBuffer unsafe.Pointer, outSize common.Size) int32

func OderSetOutputAddr(context OderContext, outBuffer unsafe.Pointer, outSize common.Size) int32 {
	return sceJpegEncoderSetOutputAddr(context, outBuffer, outSize)
}

//go:linkname sceJpegEncoderCsc sceJpegEncoderCsc
func sceJpegEncoderCsc(context OderContext, outBuffer unsafe.Pointer, inBuffer unsafe.Pointer, inPitch int32, inPixelFormat OderPixelFormat) int32

func OderCsc(context OderContext, outBuffer unsafe.Pointer, inBuffer unsafe.Pointer, inPitch int32, inPixelFormat OderPixelFormat) int32 {
	return sceJpegEncoderCsc(context, outBuffer, inBuffer, inPitch, inPixelFormat)
}

//go:linkname sceJpegEncoderGetContextSize sceJpegEncoderGetContextSize
func sceJpegEncoderGetContextSize() int32

func OderGetContextSize() int32 { return sceJpegEncoderGetContextSize() }

//go:linkname sceJpegEncoderSetValidRegion sceJpegEncoderSetValidRegion
func sceJpegEncoderSetValidRegion(context OderContext, inWidth int32, inHeight int32) int32

func OderSetValidRegion(context OderContext, inWidth int32, inHeight int32) int32 {
	return sceJpegEncoderSetValidRegion(context, inWidth, inHeight)
}

//go:linkname sceJpegEncoderSetHeaderMode sceJpegEncoderSetHeaderMode
func sceJpegEncoderSetHeaderMode(context OderContext, mode int32) int32

func OderSetHeaderMode(context OderContext, mode int32) int32 {
	return sceJpegEncoderSetHeaderMode(context, mode)
}
