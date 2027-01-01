//go:build vita

// Generated from psp2/audioenc.h.
package audioenc

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	ErrorAPIFail            ErrorCode = 0x80860000
	ErrorInvalidType        ErrorCode = 0x80860001
	ErrorInvalidInitParam   ErrorCode = 0x80860002
	ErrorAlreadyInitialized ErrorCode = 0x80860003
	ErrorOutOfMemory        ErrorCode = 0x80860004
	ErrorNotInitialized     ErrorCode = 0x80860005
	ErrorAHandleInUse       ErrorCode = 0x80860006
	ErrorAllHandlesInUse    ErrorCode = 0x80860007
	ErrorInvalidPtr         ErrorCode = 0x80860008
	ErrorInvalidHandle      ErrorCode = 0x80860009
	ErrorNotHandleInUse     ErrorCode = 0x8086000a
	ErrorChShortage         ErrorCode = 0x8086000b
	ErrorInvalidWordLength  ErrorCode = 0x8086000c
	ErrorInvalidSize        ErrorCode = 0x8086000d
	ErrorInvalidAlignment   ErrorCode = 0x8086000e
	ErrorUnsupported        ErrorCode = 0x8086000f
)

const (
	CelpErrorInvalidConfig CelpErrorCode = 0x80861001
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
	WordLength16bits int32 = 0x10
	TypeCelp         int32 = 0x2006
	CelpMaxStreams   int32 = 1
	CelpMaxSamples   int32 = 0x140
	CelpMaxEsSize    int32 = 0x18
)

// ErrorCode matches SceAudioencErrorCode from psp2/audioenc.h.
type ErrorCode uint32

// CelpErrorCode matches SceAudioencCelpErrorCode from psp2/audioenc.h.
type CelpErrorCode uint32

// CelpBitrate matches SceAudioencCelpBitrate from psp2/audioenc.h.
type CelpBitrate uint16

// InitStreamParam matches SceAudioencInitStreamParam from psp2/audioenc.h.
type InitStreamParam struct {
	Size         common.Size
	TotalStreams uint32
}

// InfoCelp matches SceAudioencInfoCelp from psp2/audioenc.h.
type InfoCelp struct {
	Size           common.Size
	ExcitationMode uint32
	SamplingRate   uint32
	BitRate        uint32
}

// OptInfoCelp matches SceAudioencOptInfoCelp from psp2/audioenc.h.
type OptInfoCelp struct {
	Size           common.Size
	Header         [32]uint8
	HeaderSize     common.Size
	EncoderVersion uint32
}

// InitParam matches union SceAudioencInitParam from psp2/audioenc.h.
type InitParam [2]uint32

// Info matches union SceAudioencInfo from psp2/audioenc.h.
type Info [4]uint32

// OptInfo matches union SceAudioencOptInfo from psp2/audioenc.h.
type OptInfo [11]uint32

// Ctrl matches SceAudioencCtrl from psp2/audioenc.h.
type Ctrl struct {
	Size         common.Size
	Handle       int32
	PInputPcm    unsafe.Pointer
	InputPcmSize common.Size
	MaxPcmSize   common.Size
	POutputEs    unsafe.Pointer
	OutputEsSize common.Size
	MaxEsSize    common.Size
	WordLength   common.Size
	PInfo        *Info
	POptInfo     *OptInfo
}

//go:linkname sceAudioencInitLibrary sceAudioencInitLibrary
func sceAudioencInitLibrary(codecType int32, pInitParam *InitParam) int32

func InitLibrary(codecType int32, pInitParam *InitParam) int32 {
	return sceAudioencInitLibrary(codecType, pInitParam)
}

//go:linkname sceAudioencTermLibrary sceAudioencTermLibrary
func sceAudioencTermLibrary(codecType uint32) int32

func TermLibrary(codecType uint32) int32 { return sceAudioencTermLibrary(codecType) }

//go:linkname sceAudioencCreateEncoder sceAudioencCreateEncoder
func sceAudioencCreateEncoder(pCtrl *Ctrl, codecType int32) int32

func CreateEncoder(pCtrl *Ctrl, codecType int32) int32 {
	return sceAudioencCreateEncoder(pCtrl, codecType)
}

//go:linkname sceAudioencDeleteEncoder sceAudioencDeleteEncoder
func sceAudioencDeleteEncoder(pCtrl *Ctrl) int32

func DeleteEncoder(pCtrl *Ctrl) int32 { return sceAudioencDeleteEncoder(pCtrl) }

//go:linkname sceAudioencEncode sceAudioencEncode
func sceAudioencEncode(pCtrl *Ctrl) int32

func Encode(pCtrl *Ctrl) int32 { return sceAudioencEncode(pCtrl) }

//go:linkname sceAudioencClearContext sceAudioencClearContext
func sceAudioencClearContext(pCtrl *Ctrl) int32

func ClearContext(pCtrl *Ctrl) int32 { return sceAudioencClearContext(pCtrl) }

//go:linkname sceAudioencGetOptInfo sceAudioencGetOptInfo
func sceAudioencGetOptInfo(pCtrl *Ctrl) int32

func GetOptInfo(pCtrl *Ctrl) int32 { return sceAudioencGetOptInfo(pCtrl) }

//go:linkname sceAudioencGetInternalError sceAudioencGetInternalError
func sceAudioencGetInternalError(pCtrl *Ctrl, pInternalError *int32) int32

func GetInternalError(pCtrl *Ctrl, pInternalError *int32) int32 {
	return sceAudioencGetInternalError(pCtrl, pInternalError)
}
