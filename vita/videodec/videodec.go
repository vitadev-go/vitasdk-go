//go:build vita

// Generated from psp2/videodec.h.
package videodec

import (
	"unsafe"
)

const (
	ErrorInvalidType            ErrorCode = 0x80620801
	ErrorInvalidParam           ErrorCode = 0x80620802
	ErrorOutOfMemory            ErrorCode = 0x80620803
	ErrorInvalidState           ErrorCode = 0x80620804
	ErrorUnsupportImageSize     ErrorCode = 0x80620805
	ErrorInvalidColorFormat     ErrorCode = 0x80620806
	ErrorNotPhyContinuousMemory ErrorCode = 0x80620807
	ErrorAlreadyUsed            ErrorCode = 0x80620808
	ErrorInvalidPointer         ErrorCode = 0x80620809
	ErrorEsBufferFull           ErrorCode = 0x8062080a
	ErrorInitialize             ErrorCode = 0x8062080b
	ErrorNotInitialize          ErrorCode = 0x8062080c
	ErrorInvalidStream          ErrorCode = 0x8062080d
	ErrorInvalidArgumentSize    ErrorCode = 0x8062080e
)

const (
	TypeHWAvcdec Type = 0x1001
	TypeHWM4vdec Type = 0x1002
)

const (
	AvcdecErrorInvalidType            AvcdecErrorCode = 0x80620001
	AvcdecErrorInvalidParam           AvcdecErrorCode = 0x80620002
	AvcdecErrorOutOfMemory            AvcdecErrorCode = 0x80620003
	AvcdecErrorInvalidState           AvcdecErrorCode = 0x80620004
	AvcdecErrorUnsupportImageSize     AvcdecErrorCode = 0x80620005
	AvcdecErrorInvalidColorFormat     AvcdecErrorCode = 0x80620006
	AvcdecErrorNotPhyContinuousMemory AvcdecErrorCode = 0x80620007
	AvcdecErrorAlreadyUsed            AvcdecErrorCode = 0x80620008
	AvcdecErrorInvalidPointer         AvcdecErrorCode = 0x80620009
	AvcdecErrorEsBufferFull           AvcdecErrorCode = 0x8062000a
	AvcdecErrorInitialize             AvcdecErrorCode = 0x8062000b
	AvcdecErrorNotInitialize          AvcdecErrorCode = 0x8062000c
	AvcdecErrorInvalidStream          AvcdecErrorCode = 0x8062000d
	AvcdecErrorInvalidArgumentSize    AvcdecErrorCode = 0x8062000e
)

const (
	AvcdecPixelformatRgba8888           AvcdecPixelFormat = 0
	AvcdecPixelformatRgba565            AvcdecPixelFormat = 1
	AvcdecPixelformatRgba5551           AvcdecPixelFormat = 2
	AvcdecPixelformatYUV420Raster       AvcdecPixelFormat = 0x10
	AvcdecPixelformatYUV420PackedRaster AvcdecPixelFormat = 0x20
)

// ErrorCode matches SceVideodecErrorCode from psp2/videodec.h.
type ErrorCode uint32

// Type matches SceVideodecType from psp2/videodec.h.
type Type uint16

// AvcdecErrorCode matches SceAvcdecErrorCode from psp2/videodec.h.
type AvcdecErrorCode uint32

// AvcdecPixelFormat matches SceAvcdecPixelFormat from psp2/videodec.h.
type AvcdecPixelFormat uint8

// QueryInitInfoHwAvcdec matches SceVideodecQueryInitInfoHwAvcdec from psp2/videodec.h.
type QueryInitInfoHwAvcdec struct {
	Size           uint32
	Horizontal     uint32
	Vertical       uint32
	NumOfRefFrames uint32
	NumOfStreams   uint32
}

// QueryInitInfo matches union SceVideodecQueryInitInfo from psp2/videodec.h.
type QueryInitInfo [8]uint32

// TimeStamp matches SceVideodecTimeStamp from psp2/videodec.h.
type TimeStamp struct {
	Upper uint32
	Lower uint32
}

// AvcdecQueryDecoderInfo matches SceAvcdecQueryDecoderInfo from psp2/videodec.h.
type AvcdecQueryDecoderInfo struct {
	Horizontal     uint32
	Vertical       uint32
	NumOfRefFrames uint32
}

// AvcdecDecoderInfo matches SceAvcdecDecoderInfo from psp2/videodec.h.
type AvcdecDecoderInfo struct {
	FrameMemSize uint32
}

// AvcdecBuf matches SceAvcdecBuf from psp2/videodec.h.
type AvcdecBuf struct {
	PBuf unsafe.Pointer
	Size uint32
}

// AvcdecCtrl matches SceAvcdecCtrl from psp2/videodec.h.
type AvcdecCtrl struct {
	Handle   uint32
	FrameBuf AvcdecBuf
}

// AvcdecAu matches SceAvcdecAu from psp2/videodec.h.
type AvcdecAu struct {
	Pts TimeStamp
	Dts TimeStamp
	Es  AvcdecBuf
}

// AvcdecInfo matches SceAvcdecInfo from psp2/videodec.h.
type AvcdecInfo struct {
	NumUnitsInTick          uint32
	TimeScale               uint32
	FixedFrameRateFlag      uint8
	AspectRatioIdc          uint8
	SarWidth                uint16
	SarHeight               uint16
	ColourPrimaries         uint8
	TransferCharacteristics uint8
	MatrixCoefficients      uint8
	VideoFullRangeFlag      uint8
	PicStruct               [2]uint8
	CtType                  uint8
	Pts                     TimeStamp
}

// AvcdecFrameOptionRGBA matches SceAvcdecFrameOptionRGBA from psp2/videodec.h.
type AvcdecFrameOptionRGBA struct {
	Alpha          uint8
	CscCoefficient uint8
	Reserved       [14]uint8
}

// AvcdecFrameOption matches union SceAvcdecFrameOption from psp2/videodec.h.
type AvcdecFrameOption [16]byte

// AvcdecFrame matches SceAvcdecFrame from psp2/videodec.h.
type AvcdecFrame struct {
	PixelType             uint32
	FramePitch            uint32
	FrameWidth            uint32
	FrameHeight           uint32
	HorizontalSize        uint32
	VerticalSize          uint32
	FrameCropLeftOffset   uint32
	FrameCropRightOffset  uint32
	FrameCropTopOffset    uint32
	FrameCropBottomOffset uint32
	Opt                   AvcdecFrameOption
	PPicture              [2]unsafe.Pointer
}

// AvcdecPicture matches SceAvcdecPicture from psp2/videodec.h.
type AvcdecPicture struct {
	Size  uint32
	Frame AvcdecFrame
	Info  AvcdecInfo
}

// AvcdecArrayPicture matches SceAvcdecArrayPicture from psp2/videodec.h.
type AvcdecArrayPicture struct {
	NumOfOutput uint32
	NumOfElm    uint32
	PPicture    **AvcdecPicture
}

//go:linkname sceVideodecInitLibrary sceVideodecInitLibrary
func sceVideodecInitLibrary(codec Type, initInfo *QueryInitInfoHwAvcdec) int32

func InitLibrary(codec Type, initInfo *QueryInitInfoHwAvcdec) int32 {
	return sceVideodecInitLibrary(codec, initInfo)
}

//go:linkname sceVideodecInitLibraryInternal sceVideodecInitLibraryInternal
func sceVideodecInitLibraryInternal(codec Type, initInfo *QueryInitInfoHwAvcdec) int32

func InitLibraryInternal(codec Type, initInfo *QueryInitInfoHwAvcdec) int32 {
	return sceVideodecInitLibraryInternal(codec, initInfo)
}

//go:linkname sceVideodecTermLibrary sceVideodecTermLibrary
func sceVideodecTermLibrary(codec Type) int32

func TermLibrary(codec Type) int32 { return sceVideodecTermLibrary(codec) }

//go:linkname sceAvcdecQueryDecoderMemSize sceAvcdecQueryDecoderMemSize
func sceAvcdecQueryDecoderMemSize(codec Type, query *AvcdecQueryDecoderInfo, decoderInfo *AvcdecDecoderInfo) int32

func AvcdecQueryDecoderMemSize(codec Type, query *AvcdecQueryDecoderInfo, decoderInfo *AvcdecDecoderInfo) int32 {
	return sceAvcdecQueryDecoderMemSize(codec, query, decoderInfo)
}

//go:linkname sceAvcdecCreateDecoder sceAvcdecCreateDecoder
func sceAvcdecCreateDecoder(codec Type, decoder *AvcdecCtrl, query *AvcdecQueryDecoderInfo) int32

func AvcdecCreateDecoder(codec Type, decoder *AvcdecCtrl, query *AvcdecQueryDecoderInfo) int32 {
	return sceAvcdecCreateDecoder(codec, decoder, query)
}

//go:linkname sceAvcdecDeleteDecoder sceAvcdecDeleteDecoder
func sceAvcdecDeleteDecoder(decoder *AvcdecCtrl) int32

func AvcdecDeleteDecoder(decoder *AvcdecCtrl) int32 { return sceAvcdecDeleteDecoder(decoder) }

//go:linkname sceAvcdecDecode sceAvcdecDecode
func sceAvcdecDecode(decoder *AvcdecCtrl, au *AvcdecAu, arrayPicture *AvcdecArrayPicture) int32

func AvcdecDecode(decoder *AvcdecCtrl, au *AvcdecAu, arrayPicture *AvcdecArrayPicture) int32 {
	return sceAvcdecDecode(decoder, au, arrayPicture)
}

//go:linkname sceAvcdecDecodeStop sceAvcdecDecodeStop
func sceAvcdecDecodeStop(decoder *AvcdecCtrl, arrayPicture *AvcdecArrayPicture) int32

func AvcdecDecodeStop(decoder *AvcdecCtrl, arrayPicture *AvcdecArrayPicture) int32 {
	return sceAvcdecDecodeStop(decoder, arrayPicture)
}

//go:linkname sceM4vdecQueryDecoderMemSize sceM4vdecQueryDecoderMemSize
func sceM4vdecQueryDecoderMemSize(type_ Type, query *AvcdecQueryDecoderInfo, decoderInfo *AvcdecDecoderInfo) int32

func M4vdecQueryDecoderMemSize(type_ Type, query *AvcdecQueryDecoderInfo, decoderInfo *AvcdecDecoderInfo) int32 {
	return sceM4vdecQueryDecoderMemSize(type_, query, decoderInfo)
}

//go:linkname sceM4vdecCreateDecoder sceM4vdecCreateDecoder
func sceM4vdecCreateDecoder(type_ Type, decoder *AvcdecCtrl, query *AvcdecQueryDecoderInfo) int32

func M4vdecCreateDecoder(type_ Type, decoder *AvcdecCtrl, query *AvcdecQueryDecoderInfo) int32 {
	return sceM4vdecCreateDecoder(type_, decoder, query)
}

//go:linkname sceM4vdecDeleteDecoder sceM4vdecDeleteDecoder
func sceM4vdecDeleteDecoder(decoder *AvcdecCtrl) int32

func M4vdecDeleteDecoder(decoder *AvcdecCtrl) int32 { return sceM4vdecDeleteDecoder(decoder) }

//go:linkname sceM4vdecDecode sceM4vdecDecode
func sceM4vdecDecode(decoder *AvcdecCtrl, au *AvcdecAu, arrayPicture *AvcdecArrayPicture) int32

func M4vdecDecode(decoder *AvcdecCtrl, au *AvcdecAu, arrayPicture *AvcdecArrayPicture) int32 {
	return sceM4vdecDecode(decoder, au, arrayPicture)
}

//go:linkname sceM4vdecDecodeStop sceM4vdecDecodeStop
func sceM4vdecDecodeStop(decoder *AvcdecCtrl, arrayPicture *AvcdecArrayPicture) int32

func M4vdecDecodeStop(decoder *AvcdecCtrl, arrayPicture *AvcdecArrayPicture) int32 {
	return sceM4vdecDecodeStop(decoder, arrayPicture)
}
