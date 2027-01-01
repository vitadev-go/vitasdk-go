//go:build vita

// Generated from psp2common/audioout.h.
package audioout

const (
	ErrorNotOpened         ErrorCode = 0x80260001
	ErrorBusy              ErrorCode = 0x80260002
	ErrorInvalidPort       ErrorCode = 0x80260003
	ErrorInvalidPointer    ErrorCode = 0x80260004
	ErrorPortFull          ErrorCode = 0x80260005
	ErrorInvalidSize       ErrorCode = 0x80260006
	ErrorInvalidFormat     ErrorCode = 0x80260007
	ErrorInvalidSampleFreq ErrorCode = 0x80260008
	ErrorInvalidVolume     ErrorCode = 0x80260009
	ErrorInvalidPortType   ErrorCode = 0x8026000a
	ErrorInvalidFxType     ErrorCode = 0x8026000b
	ErrorInvalidConfType   ErrorCode = 0x8026000c
	ErrorOutOfMemory       ErrorCode = 0x8026000d
)

const (
	ParamFormatS16Mono   Param = 0
	ParamFormatS16Stereo Param = 1
)

const (
	PortTypeMain            PortType = 0
	PortTypeBGM             PortType = 1
	PortTypeVoice           PortType = 2
	PortTypeVoiceCompressed PortType = 3
)

const (
	ModeMono   Mode = 0
	ModeStereo Mode = 1
)

const (
	EffectTypeOff    EffectType = 0
	EffectTypeHeavy  EffectType = 1
	EffectTypePops   EffectType = 2
	EffectTypeJazz   EffectType = 3
	EffectTypeUnique EffectType = 4
)

const (
	SampleRate8000  SampleRate = 0x1f40
	SampleRate11025 SampleRate = 0x2b11
	SampleRate12000 SampleRate = 0x2ee0
	SampleRate16000 SampleRate = 0x3e80
	SampleRate22050 SampleRate = 0x5622
	SampleRate24000 SampleRate = 0x5dc0
	SampleRate32000 SampleRate = 0x7d00
	SampleRate44100 SampleRate = 0xac44
	SampleRate44184 SampleRate = 0xac98
	SampleRate48000 SampleRate = 0xbb80
)

const (
	VolumeFlagLCh ChannelFlag = 1
	VolumeFlagRCh ChannelFlag = 2
)

const (
	ConfigTypeLen  ConfigType = 0
	ConfigTypeFreq ConfigType = 1
	ConfigTypeMode ConfigType = 2
)

const (
	AlcOff     AlcMode = 0
	AlcMode1   AlcMode = 1
	AlcModeMax AlcMode = 2
)

const (
	PortMaskMain  PortMask = 2
	PortMaskBGM   PortMask = 4
	PortMaskVoice PortMask = 8
)

const (
	AdoptModeAutomatic AdoptMode = 0
	AdoptModeManual    AdoptMode = 1
)

const (
	MinLen    int32 = 0x40
	MaxLen    int32 = 0xffc0
	MaxVol    int32 = 0x8000
	Volume0db int32 = 0x8000
)

// ErrorCode matches SceAudioOutErrorCode from psp2common/audioout.h.
type ErrorCode uint32

// Param matches SceAudioOutParam from psp2common/audioout.h.
type Param uint8

// PortType matches SceAudioOutPortType from psp2common/audioout.h.
type PortType uint8

// Mode matches SceAudioOutMode from psp2common/audioout.h.
type Mode uint8

// EffectType matches SceAudioOutEffectType from psp2common/audioout.h.
type EffectType uint8

// SampleRate matches SceAudioOutSampleRate from psp2common/audioout.h.
type SampleRate uint16

// ChannelFlag matches SceAudioOutChannelFlag from psp2common/audioout.h.
type ChannelFlag uint8

// ConfigType matches SceAudioOutConfigType from psp2common/audioout.h.
type ConfigType uint8

// AlcMode matches SceAudioOutAlcMode from psp2common/audioout.h.
type AlcMode uint8

// PortMask matches SceAudioOutPortMask from psp2common/audioout.h.
type PortMask uint8

// AdoptMode matches SceAudioOutAdoptMode from psp2common/audioout.h.
type AdoptMode uint8
