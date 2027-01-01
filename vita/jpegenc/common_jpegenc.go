//go:build vita

// Generated from psp2common/jpegenc.h.
package jpegenc

import (
	"unsafe"
)

const (
	ErrorImageSize              ErrorCode = 0x80650200
	ErrorInsufficientBuffer     ErrorCode = 0x80650201
	ErrorInvalidCompratio       ErrorCode = 0x80650202
	ErrorInvalidPixelformat     ErrorCode = 0x80650203
	ErrorInvalidHeaderMode      ErrorCode = 0x80650204
	ErrorInvalidPointer         ErrorCode = 0x80650205
	ErrorNotPhyContinuousMemory ErrorCode = 0x80650206
)

const (
	PixelformatArgb8888     OderPixelFormat = 0
	PixelformatYcbcr420     OderPixelFormat = 8
	PixelformatYcbcr422     OderPixelFormat = 9
	PixelformatCscARGBYcbcr OderPixelFormat = 0x10
)

const (
	HeaderModeJPEG  OderHeaderMode = 0
	HeaderModeMjpeg OderHeaderMode = 1
)

// OderContext matches SceJpegEncoderContext from psp2common/jpegenc.h.
type OderContext = unsafe.Pointer

// ErrorCode matches SceJpegEncErrorCode from psp2common/jpegenc.h.
type ErrorCode uint32

// OderPixelFormat matches SceJpegEncoderPixelFormat from psp2common/jpegenc.h.
type OderPixelFormat uint8

// OderHeaderMode matches SceJpegEncoderHeaderMode from psp2common/jpegenc.h.
type OderHeaderMode uint8
