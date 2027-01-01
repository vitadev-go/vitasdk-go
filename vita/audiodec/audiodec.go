//go:build vita

// Generated from psp2/audiodec.h.
package audiodec

import (
	"unsafe"
)

const (
	ErrorAPIFail               ErrorCode = 0x807f0000
	ErrorInvalidType           ErrorCode = 0x807f0001
	ErrorInvalidInitParam      ErrorCode = 0x807f0002
	ErrorAlreadyInitialized    ErrorCode = 0x807f0003
	ErrorOutOfMemory           ErrorCode = 0x807f0004
	ErrorNotInitialized        ErrorCode = 0x807f0005
	ErrorAHandleInUse          ErrorCode = 0x807f0006
	ErrorAllHandlesInUse       ErrorCode = 0x807f0007
	ErrorInvalidPtr            ErrorCode = 0x807f0008
	ErrorInvalidHandle         ErrorCode = 0x807f0009
	ErrorNotHandleInUse        ErrorCode = 0x807f000a
	ErrorChShortage            ErrorCode = 0x807f000b
	ErrorInvalidWordLength     ErrorCode = 0x807f000c
	ErrorInvalidSize           ErrorCode = 0x807f000d
	ErrorUnsupported           ErrorCode = 0x807f000e
	ErrorInvalidNframes        ErrorCode = 0x807f000f
	ErrorInvalidNstreams       ErrorCode = 0x807f0010
	ErrorDifferentTypes        ErrorCode = 0x807f0011
	ErrorSameHandles           ErrorCode = 0x807f0012
	ErrorBusy                  ErrorCode = 0x807f0013
	AT9ErrorInvalidConfig      ErrorCode = 0x807f2000
	Mp3ErrorInvalidCh          ErrorCode = 0x807f2800
	Mp3ErrorInvalidMpegVersion ErrorCode = 0x807f2801
	AACErrorInvalidCh          ErrorCode = 0x807f3000
	CelpErrorInvalidConfig     ErrorCode = 0x807f3800
)

const (
	TypeAT9  Type = 0x1003
	TypeMp3  Type = 0x1004
	TypeAAC  Type = 0x1005
	TypeCelp Type = 0x1006
)

const (
	Mp3MpegVersion25       MpegVersion = 0
	Mp3MpegVersionReserved MpegVersion = 1
	Mp3MpegVersion2        MpegVersion = 2
	Mp3MpegVersion1        MpegVersion = 3
)

const (
	CelpBitRate3850bps  CelpBitrate = 0xf0a
	CelpBitRate4650bps  CelpBitrate = 0x122a
	CelpBitRate5700bps  CelpBitrate = 0x1644
	CelpBitRate6600bps  CelpBitrate = 0x19c8
	CelpBitRate7300bps  CelpBitrate = 0x1c84
	CelpBitRate8700bps  CelpBitrate = 0x21fc
	CelpBitRate9900bps  CelpBitrate = 0x26ac
	CelpBitRate10700bps CelpBitrate = 0x29cc
	CelpBitRate11800bps CelpBitrate = 0x2e18
	CelpBitRate12200bps CelpBitrate = 0x2fa8
)

const (
	AlignmentSize        int32 = 0x100
	WordLength16bits     int32 = 0x10
	AT9MaxChInLibrary    int32 = 0x10
	Mp3MaxStreams        int32 = 8
	AACMaxStreams        int32 = 8
	CelpMaxStreams       int32 = 8
	AT9MaxChInDecoder    int32 = 2
	Mp3MaxChInDecoder    int32 = 2
	AACMaxChInDecoder    int32 = 2
	CelpMaxChInDecoder   int32 = 1
	AT9MaxSamples        int32 = 0x100
	Mp3MaxSamples        int32 = 0x480
	AACMaxSamples        int32 = 0x800
	CelpMaxSamples       int32 = 0x140
	AT9MaxEsSize         int32 = 0x400
	Mp3MaxEsSize         int32 = 0x5a1
	AACMaxEsSize         int32 = 0x600
	CelpMaxEsSize        int32 = 0x18
	AT9ExtraAccessSize   int32 = 0
	Mp3ExtraAccessSize   int32 = 0
	AACExtraAccessSize   int32 = 0
	CelpExtraAccessSize  int32 = 0
	AT9MaxNframes        int32 = 8
	Mp3MaxNframes        int32 = 1
	AACMaxNframes        int32 = 1
	CelpMaxNframes       int32 = 1
	AT9MaxNstreams       int32 = 6
	Mp3MaxNstreams       int32 = 6
	AACMaxNstreams       int32 = 6
	CelpMaxNstreams      int32 = 7
	CelpMpe              int32 = 0
	CelpSamplingRate8khz int32 = 0x1f40
)

// ErrorCode matches SceAudiodecErrorCode from psp2/audiodec.h.
type ErrorCode uint32

// Type matches SceAudiodecType from psp2/audiodec.h.
type Type uint16

// MpegVersion matches SceAudiodecMpegVersion from psp2/audiodec.h.
type MpegVersion uint8

// CelpBitrate matches SceAudiodecCelpBitrate from psp2/audiodec.h.
type CelpBitrate uint16

// InitStreamParam matches SceAudiodecInitStreamParam from psp2/audiodec.h.
type InitStreamParam struct {
	Size         uint32
	TotalStreams uint32
}

// InitChParam matches SceAudiodecInitChParam from psp2/audiodec.h.
type InitChParam struct {
	Size    uint32
	TotalCh uint32
}

// InitParam matches union SceAudiodecInitParam from psp2/audiodec.h.
type InitParam [2]uint32

// InfoAt9 matches SceAudiodecInfoAt9 from psp2/audiodec.h.
type InfoAt9 struct {
	Size               uint32
	ConfigData         [4]uint8
	Ch                 uint32
	BitRate            uint32
	SamplingRate       uint32
	SuperFrameSize     uint32
	FramesInSuperFrame uint32
}

// InfoMp3 matches SceAudiodecInfoMp3 from psp2/audiodec.h.
type InfoMp3 struct {
	Size    uint32
	Ch      uint32
	Version uint32
}

// InfoAac matches SceAudiodecInfoAac from psp2/audiodec.h.
type InfoAac struct {
	Size         uint32
	IsAdts       uint32
	Ch           uint32
	SamplingRate uint32
	IsSbr        uint32
}

// InfoCelp matches SceAudiodecInfoCelp from psp2/audiodec.h.
type InfoCelp struct {
	Size           uint32
	ExcitationMode uint32
	SamplingRate   uint32
	BitRate        uint32
	LostCount      uint32
}

// Info matches union SceAudiodecInfo from psp2/audiodec.h.
type Info [7]uint32

// Ctrl matches SceAudiodecCtrl from psp2/audiodec.h.
type Ctrl struct {
	Size          uint32
	Handle        int32
	PEs           *uint8
	InputEsSize   uint32
	MaxEsSize     uint32
	PPcm          unsafe.Pointer
	OutputPcmSize uint32
	MaxPcmSize    uint32
	WordLength    uint32
	PInfo         *Info
}

//go:linkname sceAudiodecInitLibrary sceAudiodecInitLibrary
func sceAudiodecInitLibrary(codecType uint32, pInitParam *InitParam) int32

func InitLibrary(codecType uint32, pInitParam *InitParam) int32 {
	return sceAudiodecInitLibrary(codecType, pInitParam)
}

//go:linkname sceAudiodecTermLibrary sceAudiodecTermLibrary
func sceAudiodecTermLibrary(codecType uint32) int32

func TermLibrary(codecType uint32) int32 { return sceAudiodecTermLibrary(codecType) }

//go:linkname sceAudiodecCreateDecoder sceAudiodecCreateDecoder
func sceAudiodecCreateDecoder(pCtrl *Ctrl, codecType uint32) int32

func CreateDecoder(pCtrl *Ctrl, codecType uint32) int32 {
	return sceAudiodecCreateDecoder(pCtrl, codecType)
}

//go:linkname sceAudiodecDeleteDecoder sceAudiodecDeleteDecoder
func sceAudiodecDeleteDecoder(pCtrl *Ctrl) int32

func DeleteDecoder(pCtrl *Ctrl) int32 { return sceAudiodecDeleteDecoder(pCtrl) }

//go:linkname sceAudiodecDecode sceAudiodecDecode
func sceAudiodecDecode(pCtrl *Ctrl) int32

func Decode(pCtrl *Ctrl) int32 { return sceAudiodecDecode(pCtrl) }

//go:linkname sceAudiodecDecodeNFrames sceAudiodecDecodeNFrames
func sceAudiodecDecodeNFrames(pCtrl *Ctrl, nFrames uint32) int32

func DecodeNFrames(pCtrl *Ctrl, nFrames uint32) int32 {
	return sceAudiodecDecodeNFrames(pCtrl, nFrames)
}

//go:linkname sceAudiodecDecodeNStreams sceAudiodecDecodeNStreams
func sceAudiodecDecodeNStreams(pCtrls **Ctrl, nStreams uint32) int32

func DecodeNStreams(pCtrls **Ctrl, nStreams uint32) int32 {
	return sceAudiodecDecodeNStreams(pCtrls, nStreams)
}

//go:linkname sceAudiodecClearContext sceAudiodecClearContext
func sceAudiodecClearContext(pCtrl *Ctrl) int32

func ClearContext(pCtrl *Ctrl) int32 { return sceAudiodecClearContext(pCtrl) }

//go:linkname sceAudiodecGetInternalError sceAudiodecGetInternalError
func sceAudiodecGetInternalError(pCtrl *Ctrl, pInternalError *int32) int32

func GetInternalError(pCtrl *Ctrl, pInternalError *int32) int32 {
	return sceAudiodecGetInternalError(pCtrl, pInternalError)
}

//go:linkname sceAudiodecGetContextSize sceAudiodecGetContextSize
func sceAudiodecGetContextSize(pCtrl *Ctrl, codecType uint32) int32

func GetContextSize(pCtrl *Ctrl, codecType uint32) int32 {
	return sceAudiodecGetContextSize(pCtrl, codecType)
}

//go:linkname sceAudiodecCreateDecoderExternal sceAudiodecCreateDecoderExternal
func sceAudiodecCreateDecoderExternal(pCtrl *Ctrl, codecType uint32, vaContext uintptr, contextSize uint32) int32

func CreateDecoderExternal(pCtrl *Ctrl, codecType uint32, vaContext uintptr, contextSize uint32) int32 {
	return sceAudiodecCreateDecoderExternal(pCtrl, codecType, vaContext, contextSize)
}

//go:linkname sceAudiodecDeleteDecoderExternal sceAudiodecDeleteDecoderExternal
func sceAudiodecDeleteDecoderExternal(pCtrl *Ctrl, pvaContext *uintptr) int32

func DeleteDecoderExternal(pCtrl *Ctrl, pvaContext *uintptr) int32 {
	return sceAudiodecDeleteDecoderExternal(pCtrl, pvaContext)
}
