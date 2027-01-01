//go:build vita

// Generated from psp2/atrac.h.
package atrac

import (
	"unsafe"
)

const (
	ErrorInvalidPointer           ErrorCode = 0x80630000
	ErrorInvalidSize              ErrorCode = 0x80630001
	ErrorInvalidWordLength        ErrorCode = 0x80630002
	ErrorInvalidType              ErrorCode = 0x80630003
	ErrorInvalidTotalCh           ErrorCode = 0x80630004
	ErrorInvalidAlignment         ErrorCode = 0x80630005
	ErrorAlreadyCreated           ErrorCode = 0x80630006
	ErrorNotCreated               ErrorCode = 0x80630007
	ErrorShortageOfCh             ErrorCode = 0x80630008
	ErrorUnsupportedData          ErrorCode = 0x80630009
	ErrorInvalidData              ErrorCode = 0x8063000a
	ErrorReadSizeIsTooSmall       ErrorCode = 0x8063000b
	ErrorInvalidHandle            ErrorCode = 0x8063000c
	ErrorReadSizeOverBuffer       ErrorCode = 0x8063000d
	ErrorMainBufferSizeIsTooSmall ErrorCode = 0x8063000e
	ErrorSubBufferSizeIsTooSmall  ErrorCode = 0x8063000f
	ErrorDataShortageInBuffer     ErrorCode = 0x80630010
	ErrorAllDataWasDecoded        ErrorCode = 0x80630011
	ErrorInvalidMaxOutputSamples  ErrorCode = 0x80630012
	ErrorAddedDataIsTooBig        ErrorCode = 0x80630013
	ErrorNeedSubBuffer            ErrorCode = 0x80630014
	ErrorInvalidSample            ErrorCode = 0x80630015
	ErrorNoNeedSubBuffer          ErrorCode = 0x80630016
	ErrorInvalidLoopStatus        ErrorCode = 0x80630017
	ErrorRemainValidHandle        ErrorCode = 0x80630018
	ErrorInvalidLoopNum           ErrorCode = 0x80630030
)

const (
	DecoderStatusAllDataWasDecoded     DecoderStatus = 1
	DecoderStatusAllDataIsOnMemory     DecoderStatus = 2
	DecoderStatusNonloopPartIsOnMemory DecoderStatus = 4
	DecoderStatusLoopPartIsOnMemory    DecoderStatus = 8
)

const (
	LoopStatusNonResetablePart LoopStatus = 0
	LoopStatusResetablePart    LoopStatus = 1
)

// ErrorCode matches SceAtracErrorCode from psp2/atrac.h.
type ErrorCode uint32

// DecoderStatus matches SceAtracDecoderStatus from psp2/atrac.h.
type DecoderStatus uint8

// LoopStatus matches SceAtracLoopStatus from psp2/atrac.h.
type LoopStatus uint8

// DecoderGroup matches SceAtracDecoderGroup from psp2/atrac.h.
type DecoderGroup struct {
	Size       uint32
	WordLength uint32
	TotalCh    uint32
}

// ContentInfo matches SceAtracContentInfo from psp2/atrac.h.
type ContentInfo struct {
	Size                uint32
	AtracType           uint32
	Channel             uint32
	SamplingRate        uint32
	EndSample           int32
	LoopStartSample     int32
	LoopEndSample       int32
	BitRate             uint32
	FixedEncBlockSize   uint32
	FixedEncBlockSample uint32
	FrameSample         uint32
	LoopBlockOffset     uint32
	LoopBlockSize       uint32
}

// StreamInfo matches SceAtracStreamInfo from psp2/atrac.h.
type StreamInfo struct {
	Size           uint32
	PWritePosition *uint8
	ReadPosition   uint32
	WritableSize   uint32
}

//go:linkname sceAtracQueryDecoderGroupMemSize sceAtracQueryDecoderGroupMemSize
func sceAtracQueryDecoderGroupMemSize(atracType uint32, pDecoderGroup *DecoderGroup) int32

func QueryDecoderGroupMemSize(atracType uint32, pDecoderGroup *DecoderGroup) int32 {
	return sceAtracQueryDecoderGroupMemSize(atracType, pDecoderGroup)
}

//go:linkname sceAtracCreateDecoderGroup sceAtracCreateDecoderGroup
func sceAtracCreateDecoderGroup(atracType uint32, pDecoderGroup *DecoderGroup, pvWorkMem unsafe.Pointer, initAudiodecFlag int32) int32

func CreateDecoderGroup(atracType uint32, pDecoderGroup *DecoderGroup, pvWorkMem unsafe.Pointer, initAudiodecFlag int32) int32 {
	return sceAtracCreateDecoderGroup(atracType, pDecoderGroup, pvWorkMem, initAudiodecFlag)
}

//go:linkname sceAtracDeleteDecoderGroup sceAtracDeleteDecoderGroup
func sceAtracDeleteDecoderGroup(atracType uint32, termAudiodecFlag int32) int32

func DeleteDecoderGroup(atracType uint32, termAudiodecFlag int32) int32 {
	return sceAtracDeleteDecoderGroup(atracType, termAudiodecFlag)
}

//go:linkname sceAtracGetDecoderGroupInfo sceAtracGetDecoderGroupInfo
func sceAtracGetDecoderGroupInfo(atracType uint32, pCreatedDecoder *DecoderGroup, pAvailableDecoder *DecoderGroup) int32

func GetDecoderGroupInfo(atracType uint32, pCreatedDecoder *DecoderGroup, pAvailableDecoder *DecoderGroup) int32 {
	return sceAtracGetDecoderGroupInfo(atracType, pCreatedDecoder, pAvailableDecoder)
}

//go:linkname sceAtracSetDataAndAcquireHandle sceAtracSetDataAndAcquireHandle
func sceAtracSetDataAndAcquireHandle(pucBuffer *uint8, uiReadSize uint32, uiBufferSize uint32) int32

func SetDataAndAcquireHandle(pucBuffer *uint8, uiReadSize uint32, uiBufferSize uint32) int32 {
	return sceAtracSetDataAndAcquireHandle(pucBuffer, uiReadSize, uiBufferSize)
}

//go:linkname sceAtracReleaseHandle sceAtracReleaseHandle
func sceAtracReleaseHandle(atracHandle int32) int32

func ReleaseHandle(atracHandle int32) int32 { return sceAtracReleaseHandle(atracHandle) }

//go:linkname sceAtracDecode sceAtracDecode
func sceAtracDecode(atracHandle int32, pOutputBuffer unsafe.Pointer, pOutputSamples *uint32, pDecoderStatus *uint32) int32

func Decode(atracHandle int32, pOutputBuffer unsafe.Pointer, pOutputSamples *uint32, pDecoderStatus *uint32) int32 {
	return sceAtracDecode(atracHandle, pOutputBuffer, pOutputSamples, pDecoderStatus)
}

//go:linkname sceAtracGetStreamInfo sceAtracGetStreamInfo
func sceAtracGetStreamInfo(atracHandle int32, pStreamInfo *StreamInfo) int32

func GetStreamInfo(atracHandle int32, pStreamInfo *StreamInfo) int32 {
	return sceAtracGetStreamInfo(atracHandle, pStreamInfo)
}

//go:linkname sceAtracAddStreamData sceAtracAddStreamData
func sceAtracAddStreamData(atracHandle int32, addSize uint32) int32

func AddStreamData(atracHandle int32, addSize uint32) int32 {
	return sceAtracAddStreamData(atracHandle, addSize)
}

//go:linkname sceAtracIsSubBufferNeeded sceAtracIsSubBufferNeeded
func sceAtracIsSubBufferNeeded(atracHandle int32) int32

func IsSubBufferNeeded(atracHandle int32) int32 { return sceAtracIsSubBufferNeeded(atracHandle) }

//go:linkname sceAtracGetSubBufferInfo sceAtracGetSubBufferInfo
func sceAtracGetSubBufferInfo(atracHandle int32, pReadPosition *uint32, pMinSubBufferSize *uint32, pDataSize *uint32) int32

func GetSubBufferInfo(atracHandle int32, pReadPosition *uint32, pMinSubBufferSize *uint32, pDataSize *uint32) int32 {
	return sceAtracGetSubBufferInfo(atracHandle, pReadPosition, pMinSubBufferSize, pDataSize)
}

//go:linkname sceAtracSetSubBuffer sceAtracSetSubBuffer
func sceAtracSetSubBuffer(atracHandle int32, pSubBuffer *uint8, subBufferSize uint32) int32

func SetSubBuffer(atracHandle int32, pSubBuffer *uint8, subBufferSize uint32) int32 {
	return sceAtracSetSubBuffer(atracHandle, pSubBuffer, subBufferSize)
}

//go:linkname sceAtracSetLoopNum sceAtracSetLoopNum
func sceAtracSetLoopNum(atracHandle int32, loopNum int32) int32

func SetLoopNum(atracHandle int32, loopNum int32) int32 {
	return sceAtracSetLoopNum(atracHandle, loopNum)
}

//go:linkname sceAtracSetOutputSamples sceAtracSetOutputSamples
func sceAtracSetOutputSamples(atracHandle int32, outputSamples uint32) int32

func SetOutputSamples(atracHandle int32, outputSamples uint32) int32 {
	return sceAtracSetOutputSamples(atracHandle, outputSamples)
}

//go:linkname sceAtracResetNextOutputPosition sceAtracResetNextOutputPosition
func sceAtracResetNextOutputPosition(atracHandle int32, resetSample uint32) int32

func ResetNextOutputPosition(atracHandle int32, resetSample uint32) int32 {
	return sceAtracResetNextOutputPosition(atracHandle, resetSample)
}

//go:linkname sceAtracGetContentInfo sceAtracGetContentInfo
func sceAtracGetContentInfo(atracHandle int32, pContentInfo *ContentInfo) int32

func GetContentInfo(atracHandle int32, pContentInfo *ContentInfo) int32 {
	return sceAtracGetContentInfo(atracHandle, pContentInfo)
}

//go:linkname sceAtracGetLoopInfo sceAtracGetLoopInfo
func sceAtracGetLoopInfo(atracHandle int32, pLoopNum *int32, pLoopStatus *uint32) int32

func GetLoopInfo(atracHandle int32, pLoopNum *int32, pLoopStatus *uint32) int32 {
	return sceAtracGetLoopInfo(atracHandle, pLoopNum, pLoopStatus)
}

//go:linkname sceAtracGetOutputSamples sceAtracGetOutputSamples
func sceAtracGetOutputSamples(atracHandle int32, pOutputSamples *uint32) int32

func GetOutputSamples(atracHandle int32, pOutputSamples *uint32) int32 {
	return sceAtracGetOutputSamples(atracHandle, pOutputSamples)
}

//go:linkname sceAtracGetNextOutputPosition sceAtracGetNextOutputPosition
func sceAtracGetNextOutputPosition(atracHandle int32, pNextOutputSample *uint32) int32

func GetNextOutputPosition(atracHandle int32, pNextOutputSample *uint32) int32 {
	return sceAtracGetNextOutputPosition(atracHandle, pNextOutputSample)
}

//go:linkname sceAtracGetRemainSamples sceAtracGetRemainSamples
func sceAtracGetRemainSamples(atracHandle int32, pRemainSamples *int64) int32

func GetRemainSamples(atracHandle int32, pRemainSamples *int64) int32 {
	return sceAtracGetRemainSamples(atracHandle, pRemainSamples)
}

//go:linkname sceAtracGetOutputableSamples sceAtracGetOutputableSamples
func sceAtracGetOutputableSamples(atracHandle int32, pOutputableSamples *int64) int32

func GetOutputableSamples(atracHandle int32, pOutputableSamples *int64) int32 {
	return sceAtracGetOutputableSamples(atracHandle, pOutputableSamples)
}

//go:linkname sceAtracGetDecoderStatus sceAtracGetDecoderStatus
func sceAtracGetDecoderStatus(atracHandle int32, pDecoderStatus *uint32) int32

func GetDecoderStatus(atracHandle int32, pDecoderStatus *uint32) int32 {
	return sceAtracGetDecoderStatus(atracHandle, pDecoderStatus)
}

//go:linkname sceAtracGetVacantSize sceAtracGetVacantSize
func sceAtracGetVacantSize(atracHandle int32, pVacantSize *uint32) int32

func GetVacantSize(atracHandle int32, pVacantSize *uint32) int32 {
	return sceAtracGetVacantSize(atracHandle, pVacantSize)
}

//go:linkname sceAtracGetInternalError sceAtracGetInternalError
func sceAtracGetInternalError(atracHandle int32, pInternalError *int32) int32

func GetInternalError(atracHandle int32, pInternalError *int32) int32 {
	return sceAtracGetInternalError(atracHandle, pInternalError)
}
