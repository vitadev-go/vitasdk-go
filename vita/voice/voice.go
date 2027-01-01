//go:build vita

// Generated from psp2/voice.h.
package voice

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	ErrorNotInitialized     ErrorCode = 0x804e0801
	ErrorAlreadyInitialized ErrorCode = 0x804e0802
	ErrorInternal           ErrorCode = 0x804e0803
	ErrorInvalidPortID      ErrorCode = 0x804e0804
	ErrorInvalidArgument    ErrorCode = 0x804e0805
	ErrorInvalidMemblock    ErrorCode = 0x804e0806
	ErrorInvalidPort        ErrorCode = 0x804e0807
	ErrorResourceLimit      ErrorCode = 0x804e0808
	ErrorNotStarted         ErrorCode = 0x804e080a
)

const (
	ApplicationTypeUnk0x20000000 ApplicationType = 0x20000000
	ApplicationTypeUnk0x80000000 ApplicationType = 0x80000000
)

const (
	PortTypeInDevice    PortType = 0
	PortTypeInPcmaudio  PortType = 1
	PortTypeInVoice     PortType = 2
	PortTypeOutPcmaudio PortType = 3
	PortTypeOutVoice    PortType = 4
	PortTypeOutDevice   PortType = 5
)

const (
	PortStateInactive  PortState = 0
	PortStateIdle      PortState = 1
	PortStateBuffering PortState = 2
	PortStateActive    PortState = 3
)

const (
	BitRate3850  BitRate = 0xf0a
	BitRate4650  BitRate = 0x122a
	BitRate5700  BitRate = 0x1644
	BitRate7300  BitRate = 0x1c84
	BitRate12200 BitRate = 0x2fa8
)

const (
	PCMDataTypeS16le PcmDataType = 0
)

const (
	SamplingRate16000 SamplingRate = 0x3e80
)

const (
	PortAttrAudioInputOwnership PortAttr = 0x3e8
)

const (
	EventTypePortDataReady              EventType = 1
	EventTypeAudioInputOwnershipChanged EventType = 2
)

const (
	Version           int32 = 0x64
	WorkingMemorySize int32 = 0x40000
	MaxEventPorts     int32 = 7
)

// ErrorCode matches SceVoiceErrorCode from psp2/voice.h.
type ErrorCode uint32

// ApplicationType matches SceVoiceApplicationType from psp2/voice.h.
type ApplicationType uint32

// PortType matches SceVoicePortType from psp2/voice.h.
type PortType uint8

// PortState matches SceVoicePortState from psp2/voice.h.
type PortState uint8

// BitRate matches SceVoiceBitRate from psp2/voice.h.
type BitRate uint16

// PcmDataType matches SceVoicePcmDataType from psp2/voice.h.
type PcmDataType uint8

// SamplingRate matches SceVoiceSamplingRate from psp2/voice.h.
type SamplingRate uint16

// PortAttr matches SceVoicePortAttr from psp2/voice.h.
type PortAttr uint16

// EventType matches SceVoiceEventType from psp2/voice.h.
type EventType uint8

// PortId matches SceVoicePortId from psp2/voice.h.
type PortId = uint32

// EventPortDataReady matches SceVoiceEventPortDataReady from psp2/voice.h.
type EventPortDataReady struct {
	PortCount int16
	PortIDs   [7]uint16
}

// EventAudioInputOwnershipChanged matches SceVoiceEventAudioInputOwnershipChanged from psp2/voice.h.
type EventAudioInputOwnershipChanged struct {
	Owned    uint8
	Reserved [15]uint8
}

// Event matches SceVoiceEvent from psp2/voice.h.
type Event struct {
	EventType    uint32
	UserData     unsafe.Pointer
	EventPayload [8]uint16
}

// EventCallback matches SceVoiceEventCallback from psp2/voice.h.
type EventCallback = unsafe.Pointer

// InitParam matches SceVoiceInitParam from psp2/voice.h.
type InitParam struct {
	ApplicationType uint32
	EventCallback   EventCallback
	UserData        unsafe.Pointer
	Reserved        [5]uint32
}

// StartParam matches SceVoiceStartParam from psp2/voice.h.
type StartParam struct {
	MemBlockID common.UID
	Reserved   [7]uint32
}

// PortParam matches SceVoicePortParam from psp2/voice.h.
type PortParam struct {
	PortType     uint32
	Threshold    uint16
	MuteFlag     uint16
	Volume       float32
	Data         [1]uint32
	PCMDataType  uint32
	SamplingRate uint32
}

// ResourceInfo matches SceVoiceResourceInfo from psp2/voice.h.
type ResourceInfo struct {
	MaxVoiceInputPorts   uint16
	MaxVoiceOutputPorts  uint16
	MaxDeviceInputPorts  uint16
	MaxDeviceOutputPorts uint16
	MaxPorts             uint16
}

// PortInfo matches SceVoicePortInfo from psp2/voice.h.
type PortInfo struct {
	PortType  uint32
	State     uint32
	Reserved0 uint32
	DataSize  common.Size
	FrameSize common.Size
	Reserved1 uint32
}

//go:linkname sceVoiceInit sceVoiceInit
func sceVoiceInit(param *InitParam, version uint32) int32

func Init(param *InitParam, version uint32) int32 { return sceVoiceInit(param, version) }

//go:linkname sceVoiceEnd sceVoiceEnd
func sceVoiceEnd() int32

func End() int32 { return sceVoiceEnd() }

//go:linkname sceVoiceStart sceVoiceStart
func sceVoiceStart(param *StartParam) int32

func Start(param *StartParam) int32 { return sceVoiceStart(param) }

//go:linkname sceVoiceStop sceVoiceStop
func sceVoiceStop() int32

func Stop() int32 { return sceVoiceStop() }

//go:linkname sceVoiceGetResourceInfo sceVoiceGetResourceInfo
func sceVoiceGetResourceInfo(info *ResourceInfo) int32

func GetResourceInfo(info *ResourceInfo) int32 { return sceVoiceGetResourceInfo(info) }

//go:linkname sceVoiceCheckTopology sceVoiceCheckTopology
func sceVoiceCheckTopology() int32

func CheckTopology() int32 { return sceVoiceCheckTopology() }

//go:linkname sceVoiceSetMuteFlagAll sceVoiceSetMuteFlagAll
func sceVoiceSetMuteFlagAll(mute int32) int32

func SetMuteFlagAll(mute int32) int32 { return sceVoiceSetMuteFlagAll(mute) }

//go:linkname sceVoiceSetMuteFlag sceVoiceSetMuteFlag
func sceVoiceSetMuteFlag(portID PortId, mute int32) int32

func SetMuteFlag(portID PortId, mute int32) int32 { return sceVoiceSetMuteFlag(portID, mute) }

//go:linkname sceVoiceGetMuteFlag sceVoiceGetMuteFlag
func sceVoiceGetMuteFlag(portID PortId, mute *uint16) int32

func GetMuteFlag(portID PortId, mute *uint16) int32 { return sceVoiceGetMuteFlag(portID, mute) }

//go:linkname sceVoiceSetVolume sceVoiceSetVolume
func sceVoiceSetVolume(portID PortId, volume float32) int32

func SetVolume(portID PortId, volume float32) int32 { return sceVoiceSetVolume(portID, volume) }

//go:linkname sceVoiceGetVolume sceVoiceGetVolume
func sceVoiceGetVolume(portID PortId, volume *float32) int32

func GetVolume(portID PortId, volume *float32) int32 { return sceVoiceGetVolume(portID, volume) }

//go:linkname sceVoiceSetBitRate sceVoiceSetBitRate
func sceVoiceSetBitRate(portID PortId, bitRate uint32) int32

func SetBitRate(portID PortId, bitRate uint32) int32 { return sceVoiceSetBitRate(portID, bitRate) }

//go:linkname sceVoiceGetBitRate sceVoiceGetBitRate
func sceVoiceGetBitRate(portID PortId, bitRate *uint32) int32

func GetBitRate(portID PortId, bitRate *uint32) int32 { return sceVoiceGetBitRate(portID, bitRate) }

//go:linkname sceVoiceSetPortAttr sceVoiceSetPortAttr
func sceVoiceSetPortAttr(portID PortId, attr PortAttr, value *int32) int32

func SetPortAttr(portID PortId, attr PortAttr, value *int32) int32 {
	return sceVoiceSetPortAttr(portID, attr, value)
}

//go:linkname sceVoiceGetPortAttr sceVoiceGetPortAttr
func sceVoiceGetPortAttr(portID PortId, attr PortAttr, value *int32) int32

func GetPortAttr(portID PortId, attr PortAttr, value *int32) int32 {
	return sceVoiceGetPortAttr(portID, attr, value)
}

//go:linkname sceVoiceCreatePort sceVoiceCreatePort
func sceVoiceCreatePort(portID *PortId, param *PortParam) int32

func CreatePort(portID *PortId, param *PortParam) int32 { return sceVoiceCreatePort(portID, param) }

//go:linkname sceVoiceUpdatePort sceVoiceUpdatePort
func sceVoiceUpdatePort(portID PortId, param *PortParam) int32

func UpdatePort(portID PortId, param *PortParam) int32 { return sceVoiceUpdatePort(portID, param) }

//go:linkname sceVoiceConnectIPortToOPort sceVoiceConnectIPortToOPort
func sceVoiceConnectIPortToOPort(inputPortID PortId, outputPortID PortId) int32

func ConnectIPortToOPort(inputPortID PortId, outputPortID PortId) int32 {
	return sceVoiceConnectIPortToOPort(inputPortID, outputPortID)
}

//go:linkname sceVoiceDisconnectIPortFromOPort sceVoiceDisconnectIPortFromOPort
func sceVoiceDisconnectIPortFromOPort(inputPortID PortId, outputPortID PortId) int32

func DisconnectIPortFromOPort(inputPortID PortId, outputPortID PortId) int32 {
	return sceVoiceDisconnectIPortFromOPort(inputPortID, outputPortID)
}

//go:linkname sceVoiceDeletePort sceVoiceDeletePort
func sceVoiceDeletePort(portID PortId) int32

func DeletePort(portID PortId) int32 { return sceVoiceDeletePort(portID) }

//go:linkname sceVoiceWriteToIPort sceVoiceWriteToIPort
func sceVoiceWriteToIPort(portID PortId, data unsafe.Pointer, size *common.Size, frameGap int16) int32

func WriteToIPort(portID PortId, data unsafe.Pointer, size *common.Size, frameGap int16) int32 {
	return sceVoiceWriteToIPort(portID, data, size, frameGap)
}

//go:linkname sceVoiceReadFromOPort sceVoiceReadFromOPort
func sceVoiceReadFromOPort(portID PortId, data unsafe.Pointer, size *common.Size) int32

func ReadFromOPort(portID PortId, data unsafe.Pointer, size *common.Size) int32 {
	return sceVoiceReadFromOPort(portID, data, size)
}

//go:linkname sceVoiceGetPortInfo sceVoiceGetPortInfo
func sceVoiceGetPortInfo(portID PortId, info *PortInfo) int32

func GetPortInfo(portID PortId, info *PortInfo) int32 { return sceVoiceGetPortInfo(portID, info) }

//go:linkname sceVoiceResetPort sceVoiceResetPort
func sceVoiceResetPort(portID PortId) int32

func ResetPort(portID PortId) int32 { return sceVoiceResetPort(portID) }

//go:linkname sceVoicePausePort sceVoicePausePort
func sceVoicePausePort(portID PortId) int32

func PausePort(portID PortId) int32 { return sceVoicePausePort(portID) }

//go:linkname sceVoiceResumePort sceVoiceResumePort
func sceVoiceResumePort(portID PortId) int32

func ResumePort(portID PortId) int32 { return sceVoiceResumePort(portID) }

//go:linkname sceVoicePausePortAll sceVoicePausePortAll
func sceVoicePausePortAll() int32

func PausePortAll() int32 { return sceVoicePausePortAll() }

//go:linkname sceVoiceResumePortAll sceVoiceResumePortAll
func sceVoiceResumePortAll() int32

func ResumePortAll() int32 { return sceVoiceResumePortAll() }
