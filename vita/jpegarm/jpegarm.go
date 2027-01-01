//go:build vita

// Generated from psp2/jpegarm.h.
package jpegarm

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
	"github.com/vitadev-go/vitasdk-go/vita/jpeg"
)

const (
	OK ErrorCode = 0
)

// ErrorCode matches SceJpegArmErrorCode from psp2/jpegarm.h.
type ErrorCode uint8

//go:linkname sceJpegArmDecodeMJpeg sceJpegArmDecodeMJpeg
func sceJpegArmDecodeMJpeg(pJpeg *uint8, isize common.Size, decodeMode int32, prgba unsafe.Pointer, osize common.Size, pCoefBuffer unsafe.Pointer, coefBufferSize common.Size) int32

func DecodeMJpeg(pJpeg *uint8, isize common.Size, decodeMode int32, prgba unsafe.Pointer, osize common.Size, pCoefBuffer unsafe.Pointer, coefBufferSize common.Size) int32 {
	return sceJpegArmDecodeMJpeg(pJpeg, isize, decodeMode, prgba, osize, pCoefBuffer, coefBufferSize)
}

//go:linkname sceJpegArmDecodeMJpegYCbCr sceJpegArmDecodeMJpegYCbCr
func sceJpegArmDecodeMJpegYCbCr(pJpeg *uint8, isize common.Size, decodeMode int32, pyCbCr *uint8, osize common.Size, pCoefBuffer unsafe.Pointer, coefBufferSize common.Size) int32

func DecodeMJpegYCbCr(pJpeg *uint8, isize common.Size, decodeMode int32, pyCbCr *uint8, osize common.Size, pCoefBuffer unsafe.Pointer, coefBufferSize common.Size) int32 {
	return sceJpegArmDecodeMJpegYCbCr(pJpeg, isize, decodeMode, pyCbCr, osize, pCoefBuffer, coefBufferSize)
}

//go:linkname sceJpegArmGetOutputInfo sceJpegArmGetOutputInfo
func sceJpegArmGetOutputInfo(pJpeg *uint8, isize common.Size, decodeMode int32, outputFormat int32, pOutputInfo *jpeg.OutputInfo) int32

func GetOutputInfo(pJpeg *uint8, isize common.Size, decodeMode int32, outputFormat int32, pOutputInfo *jpeg.OutputInfo) int32 {
	return sceJpegArmGetOutputInfo(pJpeg, isize, decodeMode, outputFormat, pOutputInfo)
}
