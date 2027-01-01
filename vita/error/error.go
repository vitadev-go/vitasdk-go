//go:build vita

// Generated from psp2/error.h.
package error

import (
	_ "unsafe"
)

// String matches SceErrorString from psp2/error.h.
type String struct {
	S [16]byte
}

// DefaultFormat matches SceErrorDefaultFormat from psp2/error.h.
type DefaultFormat struct {
	NetworkStatus int32
	Enable        int32
}

// HistoryPostInfo matches SceErrorHistoryPostInfo from psp2/error.h.
type HistoryPostInfo struct {
	ErrorMessage               [256]byte
	SuggestedActions           [15]uint32
	Reserved0                  [2]uint8
	SuggestedActionCount       uint8
	Reserved1                  uint8
	ErrorCodeHex               int32
	ApplicationCode            uint32
	Version                    uint32
	NetworkStatus              int32
	Titleid                    [12]byte
	SystemSoftwareVersionUnk24 uint32
	Reserved2                  [32]uint8
}

// HistoryInfo matches SceErrorHistoryInfo from psp2/error.h.
type HistoryInfo struct {
	Reserved0  uint8
	Flags      uint8
	SequenceID uint8
	Reserved1  uint8
	Reserved2  uint32
	Time       int64
	ErrorCode  String
	Reserved3  [16]uint8
	Post       HistoryPostInfo
}

// SequenceInfo matches SceErrorSequenceInfo from psp2/error.h.
type SequenceInfo struct {
	SequenceID uint8
	Flags      uint8
	Reserved0  [6]uint8
	Time       int64
	Reserved1  [16]uint8
}

//go:linkname _sceErrorGetExternalString _sceErrorGetExternalString
func _sceErrorGetExternalString(errorString *byte, errorCode int32) int32

func GetExternalStringRaw(errorString *byte, errorCode int32) int32 {
	return _sceErrorGetExternalString(errorString, errorCode)
}

//go:linkname _sceErrorHistoryClearError _sceErrorHistoryClearError
func _sceErrorHistoryClearError(zero int32) int32

func HistoryClearErrorRaw(zero int32) int32 { return _sceErrorHistoryClearError(zero) }

//go:linkname _sceErrorHistoryGetError _sceErrorHistoryGetError
func _sceErrorHistoryGetError(errorIdx uint32, info *HistoryInfo) int32

func HistoryGetErrorRaw(errorIdx uint32, info *HistoryInfo) int32 {
	return _sceErrorHistoryGetError(errorIdx, info)
}

//go:linkname _sceErrorHistoryPostError _sceErrorHistoryPostError
func _sceErrorHistoryPostError(info *HistoryPostInfo) int32

func HistoryPostErrorRaw(info *HistoryPostInfo) int32 { return _sceErrorHistoryPostError(info) }

//go:linkname _sceErrorHistorySetDefaultFormat _sceErrorHistorySetDefaultFormat
func _sceErrorHistorySetDefaultFormat(format *DefaultFormat) int32

func HistorySetDefaultFormatRaw(format *DefaultFormat) int32 {
	return _sceErrorHistorySetDefaultFormat(format)
}

//go:linkname _sceErrorHistoryUpdateSequenceInfo _sceErrorHistoryUpdateSequenceInfo
func _sceErrorHistoryUpdateSequenceInfo(info *SequenceInfo, zero int32) int32

func HistoryUpdateSequenceInfoRaw(info *SequenceInfo, zero int32) int32 {
	return _sceErrorHistoryUpdateSequenceInfo(info, zero)
}
