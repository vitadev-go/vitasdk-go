//go:build vita

// Generated from psp2/jpeg.h.
package jpeg

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// MJpegInitParam matches SceJpegMJpegInitParam from psp2/jpeg.h.
type MJpegInitParam struct {
	Size         common.Size
	DecoderCount int32
	Options      int32
}

// Pitch matches SceJpegPitch from psp2/jpeg.h.
type Pitch struct {
	X uint32
	Y uint32
}

// OutputInfo matches SceJpegOutputInfo from psp2/jpeg.h.
type OutputInfo struct {
	ColorSpace int32
	Width      uint16
	Height     uint16
	OutputSize uint32
	Unk0xc     uint32
	Unk0x10    uint32
	Pitch      [4]Pitch
}

//go:linkname sceJpegInitMJpeg sceJpegInitMJpeg
func sceJpegInitMJpeg(decoderCount int32) int32

func InitMJpeg(decoderCount int32) int32 { return sceJpegInitMJpeg(decoderCount) }

//go:linkname sceJpegInitMJpegWithParam sceJpegInitMJpegWithParam
func sceJpegInitMJpegWithParam(params *MJpegInitParam) int32

func InitMJpegWithParam(params *MJpegInitParam) int32 { return sceJpegInitMJpegWithParam(params) }

//go:linkname sceJpegFinishMJpeg sceJpegFinishMJpeg
func sceJpegFinishMJpeg() int32

func FinishMJpeg() int32 { return sceJpegFinishMJpeg() }

//go:linkname sceJpegGetOutputInfo sceJpegGetOutputInfo
func sceJpegGetOutputInfo(jpegData *uint8, jpegSize common.Size, format int32, mode int32, output *OutputInfo) int32

func GetOutputInfo(jpegData *uint8, jpegSize common.Size, format int32, mode int32, output *OutputInfo) int32 {
	return sceJpegGetOutputInfo(jpegData, jpegSize, format, mode, output)
}

//go:linkname sceJpegDecodeMJpegYCbCr sceJpegDecodeMJpegYCbCr
func sceJpegDecodeMJpegYCbCr(jpegData *uint8, jpegSize common.Size, mode int32, output *uint8, outputSize common.Size, buffer unsafe.Pointer, bufferSize common.Size) int32

func DecodeMJpegYCbCr(jpegData *uint8, jpegSize common.Size, mode int32, output *uint8, outputSize common.Size, buffer unsafe.Pointer, bufferSize common.Size) int32 {
	return sceJpegDecodeMJpegYCbCr(jpegData, jpegSize, mode, output, outputSize, buffer, bufferSize)
}

//go:linkname sceJpegMJpegCsc sceJpegMJpegCsc
func sceJpegMJpegCsc(rgba *uint8, yuv *uint8, yuvSize common.Size, imageWidth int32, format int32, sampling int32) int32

func MJpegCsc(rgba *uint8, yuv *uint8, yuvSize common.Size, imageWidth int32, format int32, sampling int32) int32 {
	return sceJpegMJpegCsc(rgba, yuv, yuvSize, imageWidth, format, sampling)
}
