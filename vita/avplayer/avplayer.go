//go:build vita

// Generated from psp2/avplayer.h.
package avplayer

import (
	"unsafe"
)

const (
	ErrorInvalidParam ErrorCode = 0x806a0001
	ErrorOutOfMemory  ErrorCode = 0x806a0003
)

const (
	TrickSpeedRewind32x      TrickSpeeds = -3200
	TrickSpeedRewind16x      TrickSpeeds = -1600
	TrickSpeedRewind8x       TrickSpeeds = -800
	TrickSpeedNormal         TrickSpeeds = 0x64
	TrickSpeedFastForward2x  TrickSpeeds = 0xc8
	TrickSpeedFastForward4x  TrickSpeeds = 0x190
	TrickSpeedFastForward8x  TrickSpeeds = 0x320
	TrickSpeedFastForward16x TrickSpeeds = 0x640
	TrickSpeedFastForward32x TrickSpeeds = 0xc80
)

const (
	VideoConst StreamType = 0
	AudioConst StreamType = 1
	Timedtext  StreamType = 2
)

// Handle matches SceAvPlayerHandle from psp2/avplayer.h.
type Handle = int32

// ErrorCode matches SceAvPlayerErrorCode from psp2/avplayer.h.
type ErrorCode uint32

// TrickSpeeds matches SceAvPlayerTrickSpeeds from psp2/avplayer.h.
type TrickSpeeds int16

// StreamType matches SceAvPlayerStreamType from psp2/avplayer.h.
type StreamType uint8

// Alloc matches SceAvPlayerAlloc from psp2/avplayer.h.
type Alloc = unsafe.Pointer

// Free matches SceAvPlayerFree from psp2/avplayer.h.
type Free = unsafe.Pointer

// AllocFrame matches SceAvPlayerAllocFrame from psp2/avplayer.h.
type AllocFrame = unsafe.Pointer

// FreeFrame matches SceAvPlayerFreeFrame from psp2/avplayer.h.
type FreeFrame = unsafe.Pointer

// OpenFile matches SceAvPlayerOpenFile from psp2/avplayer.h.
type OpenFile = unsafe.Pointer

// CloseFile matches SceAvPlayerCloseFile from psp2/avplayer.h.
type CloseFile = unsafe.Pointer

// ReadOffsetFile matches SceAvPlayerReadOffsetFile from psp2/avplayer.h.
type ReadOffsetFile = unsafe.Pointer

// SizeFile matches SceAvPlayerSizeFile from psp2/avplayer.h.
type SizeFile = unsafe.Pointer

// EventCallback matches SceAvPlayerEventCallback from psp2/avplayer.h.
type EventCallback = unsafe.Pointer

// MemReplacement matches SceAvPlayerMemReplacement from psp2/avplayer.h.
type MemReplacement struct {
	ObjectPointer     unsafe.Pointer
	Allocate          Alloc
	Deallocate        Free
	AllocateTexture   AllocFrame
	DeallocateTexture FreeFrame
}

// FileReplacement matches SceAvPlayerFileReplacement from psp2/avplayer.h.
type FileReplacement struct {
	ObjectPointer unsafe.Pointer
	Open          OpenFile
	Close         CloseFile
	ReadOffset    ReadOffsetFile
	Size          SizeFile
}

// EventReplacement matches SceAvPlayerEventReplacement from psp2/avplayer.h.
type EventReplacement struct {
	ObjectPointer unsafe.Pointer
	EventCallback EventCallback
}

// InitData matches SceAvPlayerInitData from psp2/avplayer.h.
type InitData struct {
	MemoryReplacement          MemReplacement
	FileReplacement            FileReplacement
	EventReplacement           EventReplacement
	DebugLevel                 int32
	BasePriority               uint32
	NumOutputVideoFrameBuffers int32
	AutoStart                  int32
	Reserved                   [3]uint8
	DefaultLanguage            *byte
}

// Audio matches SceAvPlayerAudio from psp2/avplayer.h.
type Audio struct {
	ChannelCount uint16
	Reserved     [2]uint8
	SampleRate   uint32
	Size         uint32
	LanguageCode uint32
}

// Video matches SceAvPlayerVideo from psp2/avplayer.h.
type Video struct {
	Width        uint32
	Height       uint32
	AspectRatio  float32
	LanguageCode uint32
}

// TextPosition matches SceAvPlayerTextPosition from psp2/avplayer.h.
type TextPosition struct {
	Top    uint16
	Left   uint16
	Bottom uint16
	Right  uint16
}

// TimedText matches SceAvPlayerTimedText from psp2/avplayer.h.
type TimedText struct {
	LanguageCode uint32
	TextSize     uint16
	FontSize     uint16
	Position     TextPosition
}

// StreamDetails matches union SceAvPlayerStreamDetails from psp2/avplayer.h.
type StreamDetails [4]uint32

// FrameInfo matches SceAvPlayerFrameInfo from psp2/avplayer.h.
type FrameInfo struct {
	PData     *uint8
	Reserved  uint32
	TimeStamp uint64
	Details   StreamDetails
}

// StreamInfo matches SceAvPlayerStreamInfo from psp2/avplayer.h.
type StreamInfo struct {
	Type      uint32
	Reserved  uint32
	Details   StreamDetails
	Duration  uint64
	StartTime uint64
}

//go:linkname sceAvPlayerInit sceAvPlayerInit
func sceAvPlayerInit(data *InitData) Handle

func Init(data *InitData) Handle { return sceAvPlayerInit(data) }

//go:linkname sceAvPlayerPause sceAvPlayerPause
func sceAvPlayerPause(handle Handle) int32

func Pause(handle Handle) int32 { return sceAvPlayerPause(handle) }

//go:linkname sceAvPlayerResume sceAvPlayerResume
func sceAvPlayerResume(handle Handle) int32

func Resume(handle Handle) int32 { return sceAvPlayerResume(handle) }

//go:linkname sceAvPlayerStart sceAvPlayerStart
func sceAvPlayerStart(handle Handle) int32

func Start(handle Handle) int32 { return sceAvPlayerStart(handle) }

//go:linkname sceAvPlayerStop sceAvPlayerStop
func sceAvPlayerStop(handle Handle) int32

func Stop(handle Handle) int32 { return sceAvPlayerStop(handle) }

//go:linkname sceAvPlayerSetLooping sceAvPlayerSetLooping
func sceAvPlayerSetLooping(handle Handle, looping int32) int32

func SetLooping(handle Handle, looping int32) int32 { return sceAvPlayerSetLooping(handle, looping) }

//go:linkname sceAvPlayerIsActive sceAvPlayerIsActive
func sceAvPlayerIsActive(handle Handle) int32

func IsActive(handle Handle) int32 { return sceAvPlayerIsActive(handle) }

//go:linkname sceAvPlayerAddSource sceAvPlayerAddSource
func sceAvPlayerAddSource(handle Handle, filename *byte) int32

func AddSource(handle Handle, filename *byte) int32 { return sceAvPlayerAddSource(handle, filename) }

//go:linkname sceAvPlayerClose sceAvPlayerClose
func sceAvPlayerClose(handle Handle) int32

func Close(handle Handle) int32 { return sceAvPlayerClose(handle) }

//go:linkname sceAvPlayerGetAudioData sceAvPlayerGetAudioData
func sceAvPlayerGetAudioData(handle Handle, info *FrameInfo) int32

func GetAudioData(handle Handle, info *FrameInfo) int32 { return sceAvPlayerGetAudioData(handle, info) }

//go:linkname sceAvPlayerGetVideoData sceAvPlayerGetVideoData
func sceAvPlayerGetVideoData(handle Handle, info *FrameInfo) int32

func GetVideoData(handle Handle, info *FrameInfo) int32 { return sceAvPlayerGetVideoData(handle, info) }

//go:linkname sceAvPlayerCurrentTime sceAvPlayerCurrentTime
func sceAvPlayerCurrentTime(handle Handle) uint64

func CurrentTime(handle Handle) uint64 { return sceAvPlayerCurrentTime(handle) }

//go:linkname sceAvPlayerJumpToTime sceAvPlayerJumpToTime
func sceAvPlayerJumpToTime(handle Handle, offset uint64) int32

func JumpToTime(handle Handle, offset uint64) int32 { return sceAvPlayerJumpToTime(handle, offset) }

//go:linkname sceAvPlayerSetTrickSpeed sceAvPlayerSetTrickSpeed
func sceAvPlayerSetTrickSpeed(handle Handle, speed int32) int32

func SetTrickSpeed(handle Handle, speed int32) int32 { return sceAvPlayerSetTrickSpeed(handle, speed) }

//go:linkname sceAvPlayerGetStreamInfo sceAvPlayerGetStreamInfo
func sceAvPlayerGetStreamInfo(handle Handle, id uint32, info *StreamInfo) int32

func GetStreamInfo(handle Handle, id uint32, info *StreamInfo) int32 {
	return sceAvPlayerGetStreamInfo(handle, id, info)
}
