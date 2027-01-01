//go:build vita

// Generated from psp2common/audioin.h.
package audioin

const (
	ErrorFatal             ErrorCode = 0x80260100
	ErrorInvalidPort       ErrorCode = 0x80260101
	ErrorInvalidSize       ErrorCode = 0x80260102
	ErrorInvalidSampleFreq ErrorCode = 0x80260103
	ErrorInvalidPortType   ErrorCode = 0x80260104
	ErrorInvalidPointer    ErrorCode = 0x80260105
	ErrorInvalidPortParam  ErrorCode = 0x80260106
	ErrorPortFull          ErrorCode = 0x80260107
	ErrorOutOfMemory       ErrorCode = 0x80260108
	ErrorNotOpened         ErrorCode = 0x80260109
	ErrorBusy              ErrorCode = 0x8026010a
	ErrorInvalidParameter  ErrorCode = 0x8026010b
)

const (
	PortTypeVoice  PortType = 0
	PortTypeRaw    PortType = 2
	PortTypeDiag   PortType = 14
	PortTypeCamera PortType = 0x20
)

const (
	ParamFormatS16Mono Param = 0
	GetstatusMute      Param = 1
)

const (
	Mute   MuteCommand = 1
	Unmute MuteCommand = 2
)

const (
	InputModeNone       InputMode = -1
	InputModeBuiltinMic InputMode = 0
	InputModeHeadsetMic InputMode = 1
	InputModeCodec2     InputMode = 2
	InputModeBluetooth  InputMode = 0x10
	InputModeVitaTv     InputMode = 0x20
)

// ErrorCode matches SceAudioInErrorCode from psp2common/audioin.h.
type ErrorCode uint32

// PortType matches SceAudioInPortType from psp2common/audioin.h.
type PortType uint8

// Param matches SceAudioInParam from psp2common/audioin.h.
type Param uint8

// MuteCommand matches SceAudioInMuteCommand from psp2common/audioin.h.
type MuteCommand uint8

// InputMode matches SceAudioInInputMode from psp2common/audioin.h.
type InputMode int8
