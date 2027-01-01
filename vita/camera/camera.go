//go:build vita

// Generated from psp2/camera.h.
package camera

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	ErrorParam             ErrorCode = 0x802e0000
	ErrorAlreadyInit       ErrorCode = 0x802e0001
	ErrorNotInit           ErrorCode = 0x802e0002
	ErrorAlreadyOpen       ErrorCode = 0x802e0003
	ErrorNotOpen           ErrorCode = 0x802e0004
	ErrorAlreadyStart      ErrorCode = 0x802e0005
	ErrorNotStart          ErrorCode = 0x802e0006
	ErrorFormatUnknown     ErrorCode = 0x802e0007
	ErrorResolutionUnknown ErrorCode = 0x802e0008
	ErrorBadFramerate      ErrorCode = 0x802e0009
	ErrorTimeout           ErrorCode = 0x802e000a
	ErrorExclusive         ErrorCode = 0x802e000b
	ErrorAttributeUnknown  ErrorCode = 0x802e000c
	ErrorMaxProcess        ErrorCode = 0x802e000d
	ErrorNotActive         ErrorCode = 0x802e000e
	ErrorAlreadyRead       ErrorCode = 0x802e000f
	ErrorNotMounted        ErrorCode = 0x802e0010
	ErrorDataRangeUnknown  ErrorCode = 0x802e0011
	ErrorOtherAlreadyStart ErrorCode = 0x802e0012
	ErrorFatal             ErrorCode = 0x802e00ff
)

const (
	DeviceFront Device = 0
	DeviceBack  Device = 1
)

const (
	PriorityShare     Priority = 0
	PriorityExclusive Priority = 1
)

const (
	FormatInvalid      Format = 0
	FormatYUV422Plane  Format = 1
	FormatYUV422Packed Format = 2
	FormatYUV420Plane  Format = 3
	FormatARGB         Format = 4
	FormatABGR         Format = 5
	FormatRaw8         Format = 6
)

const (
	Resolution00     Resolution = 0
	Resolution640480 Resolution = 1
	Resolution320240 Resolution = 2
	Resolution160120 Resolution = 3
	Resolution352288 Resolution = 4
	Resolution176144 Resolution = 5
	Resolution480272 Resolution = 6
	Resolution640360 Resolution = 8
)

const (
	Framerate3Fps   FrameRate = 3
	Framerate5Fps   FrameRate = 5
	Framerate7Fps   FrameRate = 7
	Framerate10Fps  FrameRate = 10
	Framerate15Fps  FrameRate = 15
	Framerate20Fps  FrameRate = 0x14
	Framerate30Fps  FrameRate = 0x1e
	Framerate60Fps  FrameRate = 0x3c
	Framerate120Fps FrameRate = 0x78
)

const (
	EvNegative20 ExposureCompensation = -20
	EvNegative17 ExposureCompensation = -17
	EvNegative15 ExposureCompensation = -15
	EvNegative13 ExposureCompensation = -13
	EvNegative10 ExposureCompensation = -10
	EvNegative7  ExposureCompensation = -7
	EvNegative5  ExposureCompensation = -5
	EvNegative3  ExposureCompensation = -3
	EvPositive0  ExposureCompensation = 0
	EvPositive3  ExposureCompensation = 3
	EvPositive5  ExposureCompensation = 5
	EvPositive7  ExposureCompensation = 7
	EvPositive10 ExposureCompensation = 10
	EvPositive13 ExposureCompensation = 13
	EvPositive15 ExposureCompensation = 15
	EvPositive17 ExposureCompensation = 0x11
	EvPositive20 ExposureCompensation = 0x14
)

const (
	EffectNormal     Effect = 0
	EffectNegative   Effect = 1
	EffectBlackwhite Effect = 2
	EffectSepia      Effect = 3
	EffectBlue       Effect = 4
	EffectRed        Effect = 5
	EffectGreen      Effect = 6
)

const (
	ReverseOff        Reverse = 0
	ReverseMirror     Reverse = 1
	ReverseFlip       Reverse = 2
	ReverseMirrorFlip Reverse = 3
)

const (
	Saturation0  Saturation = 0
	Saturation5  Saturation = 5
	Saturation10 Saturation = 10
	Saturation20 Saturation = 0x14
	Saturation30 Saturation = 0x1e
	Saturation40 Saturation = 0x28
)

const (
	Sharpness100 Sharpness = 1
	Sharpness200 Sharpness = 2
	Sharpness300 Sharpness = 3
	Sharpness400 Sharpness = 4
)

const (
	AntiflickerAuto AntiFlicker = 1
	Antiflicker50hz AntiFlicker = 2
	Antiflicker60hz AntiFlicker = 3
)

const (
	IsoAuto Iso = 1
	Iso100  Iso = 0x64
	Iso200  Iso = 0xc8
	Iso400  Iso = 0x190
)

const (
	GainAuto Gain = 0
	Gain1    Gain = 1
	Gain2    Gain = 2
	Gain3    Gain = 3
	Gain4    Gain = 4
	Gain5    Gain = 5
	Gain6    Gain = 6
	Gain7    Gain = 7
	Gain8    Gain = 8
	Gain9    Gain = 9
	Gain10   Gain = 10
	Gain11   Gain = 11
	Gain12   Gain = 12
	Gain13   Gain = 13
	Gain14   Gain = 14
	Gain15   Gain = 15
	Gain16   Gain = 0x10
)

const (
	WbAuto WhiteBalance = 0
	WbDay  WhiteBalance = 1
	WbCwf  WhiteBalance = 2
	WbSlsa WhiteBalance = 4
)

const (
	BacklightOff Backlight = 0
	BacklightOn  Backlight = 1
)

const (
	NightmodeOff     Nightmode = 0
	NightmodeLess10  Nightmode = 1
	NightmodeLess100 Nightmode = 2
	NightmodeOver100 Nightmode = 3
)

// ErrorCode matches SceCameraErrorCode from psp2/camera.h.
type ErrorCode uint32

// Device matches SceCameraDevice from psp2/camera.h.
type Device uint8

// Priority matches SceCameraPriority from psp2/camera.h.
type Priority uint8

// Format matches SceCameraFormat from psp2/camera.h.
type Format uint8

// Resolution matches SceCameraResolution from psp2/camera.h.
type Resolution uint8

// FrameRate matches SceCameraFrameRate from psp2/camera.h.
type FrameRate uint8

// ExposureCompensation matches SceCameraExposureCompensation from psp2/camera.h.
type ExposureCompensation int8

// Effect matches SceCameraEffect from psp2/camera.h.
type Effect uint8

// Reverse matches SceCameraReverse from psp2/camera.h.
type Reverse uint8

// Saturation matches SceCameraSaturation from psp2/camera.h.
type Saturation uint8

// Sharpness matches SceCameraSharpness from psp2/camera.h.
type Sharpness uint8

// AntiFlicker matches SceCameraAntiFlicker from psp2/camera.h.
type AntiFlicker uint8

// Iso matches SceCameraISO from psp2/camera.h.
type Iso uint16

// Gain matches SceCameraGain from psp2/camera.h.
type Gain uint8

// WhiteBalance matches SceCameraWhiteBalance from psp2/camera.h.
type WhiteBalance uint8

// Backlight matches SceCameraBacklight from psp2/camera.h.
type Backlight uint8

// Nightmode matches SceCameraNightmode from psp2/camera.h.
type Nightmode uint8

// Info matches SceCameraInfo from psp2/camera.h.
type Info struct {
	Size       common.Size
	Priority   uint16
	Format     uint16
	Resolution uint16
	Framerate  uint16
	Width      uint16
	Height     uint16
	Range      uint16
	Pad        uint16
	SizeIBase  common.Size
	SizeUBase  common.Size
	SizeVBase  common.Size
	PIBase     unsafe.Pointer
	PUBase     unsafe.Pointer
	PVBase     unsafe.Pointer
	Pitch      uint16
	Buffer     uint16
}

// Read matches SceCameraRead from psp2/camera.h.
type Read struct {
	Size      common.Size
	Mode      int32
	Pad       int32
	Status    int32
	Frame     uint64
	Timestamp uint64
	SizeIBase common.Size
	SizeUBase common.Size
	SizeVBase common.Size
	PIBase    unsafe.Pointer
	PUBase    unsafe.Pointer
	PVBase    unsafe.Pointer
}

//go:linkname sceCameraOpen sceCameraOpen
func sceCameraOpen(devnum int32, pInfo *Info) int32

func Open(devnum int32, pInfo *Info) int32 { return sceCameraOpen(devnum, pInfo) }

//go:linkname sceCameraClose sceCameraClose
func sceCameraClose(devnum int32) int32

func Close(devnum int32) int32 { return sceCameraClose(devnum) }

//go:linkname sceCameraStart sceCameraStart
func sceCameraStart(devnum int32) int32

func Start(devnum int32) int32 { return sceCameraStart(devnum) }

//go:linkname sceCameraStop sceCameraStop
func sceCameraStop(devnum int32) int32

func Stop(devnum int32) int32 { return sceCameraStop(devnum) }

//go:linkname sceCameraRead sceCameraRead
func sceCameraRead(devnum int32, pRead *Read) int32

func ReadFn(devnum int32, pRead *Read) int32 { return sceCameraRead(devnum, pRead) }

//go:linkname sceCameraIsActive sceCameraIsActive
func sceCameraIsActive(devnum int32) int32

func IsActive(devnum int32) int32 { return sceCameraIsActive(devnum) }

//go:linkname sceCameraGetSaturation sceCameraGetSaturation
func sceCameraGetSaturation(devnum int32, pLevel *int32) int32

func GetSaturation(devnum int32, pLevel *int32) int32 { return sceCameraGetSaturation(devnum, pLevel) }

//go:linkname sceCameraSetSaturation sceCameraSetSaturation
func sceCameraSetSaturation(devnum int32, level int32) int32

func SetSaturation(devnum int32, level int32) int32 { return sceCameraSetSaturation(devnum, level) }

//go:linkname sceCameraGetBrightness sceCameraGetBrightness
func sceCameraGetBrightness(devnum int32, pLevel *int32) int32

func GetBrightness(devnum int32, pLevel *int32) int32 { return sceCameraGetBrightness(devnum, pLevel) }

//go:linkname sceCameraSetBrightness sceCameraSetBrightness
func sceCameraSetBrightness(devnum int32, level int32) int32

func SetBrightness(devnum int32, level int32) int32 { return sceCameraSetBrightness(devnum, level) }

//go:linkname sceCameraGetContrast sceCameraGetContrast
func sceCameraGetContrast(devnum int32, pLevel *int32) int32

func GetContrast(devnum int32, pLevel *int32) int32 { return sceCameraGetContrast(devnum, pLevel) }

//go:linkname sceCameraSetContrast sceCameraSetContrast
func sceCameraSetContrast(devnum int32, level int32) int32

func SetContrast(devnum int32, level int32) int32 { return sceCameraSetContrast(devnum, level) }

//go:linkname sceCameraGetSharpness sceCameraGetSharpness
func sceCameraGetSharpness(devnum int32, pLevel *int32) int32

func GetSharpness(devnum int32, pLevel *int32) int32 { return sceCameraGetSharpness(devnum, pLevel) }

//go:linkname sceCameraSetSharpness sceCameraSetSharpness
func sceCameraSetSharpness(devnum int32, level int32) int32

func SetSharpness(devnum int32, level int32) int32 { return sceCameraSetSharpness(devnum, level) }

//go:linkname sceCameraGetReverse sceCameraGetReverse
func sceCameraGetReverse(devnum int32, pMode *int32) int32

func GetReverse(devnum int32, pMode *int32) int32 { return sceCameraGetReverse(devnum, pMode) }

//go:linkname sceCameraSetReverse sceCameraSetReverse
func sceCameraSetReverse(devnum int32, mode int32) int32

func SetReverse(devnum int32, mode int32) int32 { return sceCameraSetReverse(devnum, mode) }

//go:linkname sceCameraGetEffect sceCameraGetEffect
func sceCameraGetEffect(devnum int32, pMode *int32) int32

func GetEffect(devnum int32, pMode *int32) int32 { return sceCameraGetEffect(devnum, pMode) }

//go:linkname sceCameraSetEffect sceCameraSetEffect
func sceCameraSetEffect(devnum int32, mode int32) int32

func SetEffect(devnum int32, mode int32) int32 { return sceCameraSetEffect(devnum, mode) }

//go:linkname sceCameraGetEV sceCameraGetEV
func sceCameraGetEV(devnum int32, pLevel *int32) int32

func GetEV(devnum int32, pLevel *int32) int32 { return sceCameraGetEV(devnum, pLevel) }

//go:linkname sceCameraSetEV sceCameraSetEV
func sceCameraSetEV(devnum int32, level int32) int32

func SetEV(devnum int32, level int32) int32 { return sceCameraSetEV(devnum, level) }

//go:linkname sceCameraGetZoom sceCameraGetZoom
func sceCameraGetZoom(devnum int32, pLevel *int32) int32

func GetZoom(devnum int32, pLevel *int32) int32 { return sceCameraGetZoom(devnum, pLevel) }

//go:linkname sceCameraSetZoom sceCameraSetZoom
func sceCameraSetZoom(devnum int32, level int32) int32

func SetZoom(devnum int32, level int32) int32 { return sceCameraSetZoom(devnum, level) }

//go:linkname sceCameraGetAntiFlicker sceCameraGetAntiFlicker
func sceCameraGetAntiFlicker(devnum int32, pMode *int32) int32

func GetAntiFlicker(devnum int32, pMode *int32) int32 { return sceCameraGetAntiFlicker(devnum, pMode) }

//go:linkname sceCameraSetAntiFlicker sceCameraSetAntiFlicker
func sceCameraSetAntiFlicker(devnum int32, mode int32) int32

func SetAntiFlicker(devnum int32, mode int32) int32 { return sceCameraSetAntiFlicker(devnum, mode) }

//go:linkname sceCameraGetISO sceCameraGetISO
func sceCameraGetISO(devnum int32, pMode *int32) int32

func GetISO(devnum int32, pMode *int32) int32 { return sceCameraGetISO(devnum, pMode) }

//go:linkname sceCameraSetISO sceCameraSetISO
func sceCameraSetISO(devnum int32, mode int32) int32

func SetISO(devnum int32, mode int32) int32 { return sceCameraSetISO(devnum, mode) }

//go:linkname sceCameraGetGain sceCameraGetGain
func sceCameraGetGain(devnum int32, pMode *int32) int32

func GetGain(devnum int32, pMode *int32) int32 { return sceCameraGetGain(devnum, pMode) }

//go:linkname sceCameraSetGain sceCameraSetGain
func sceCameraSetGain(devnum int32, mode int32) int32

func SetGain(devnum int32, mode int32) int32 { return sceCameraSetGain(devnum, mode) }

//go:linkname sceCameraGetWhiteBalance sceCameraGetWhiteBalance
func sceCameraGetWhiteBalance(devnum int32, pMode *int32) int32

func GetWhiteBalance(devnum int32, pMode *int32) int32 {
	return sceCameraGetWhiteBalance(devnum, pMode)
}

//go:linkname sceCameraSetWhiteBalance sceCameraSetWhiteBalance
func sceCameraSetWhiteBalance(devnum int32, mode int32) int32

func SetWhiteBalance(devnum int32, mode int32) int32 { return sceCameraSetWhiteBalance(devnum, mode) }

//go:linkname sceCameraGetBacklight sceCameraGetBacklight
func sceCameraGetBacklight(devnum int32, pMode *int32) int32

func GetBacklight(devnum int32, pMode *int32) int32 { return sceCameraGetBacklight(devnum, pMode) }

//go:linkname sceCameraSetBacklight sceCameraSetBacklight
func sceCameraSetBacklight(devnum int32, mode int32) int32

func SetBacklight(devnum int32, mode int32) int32 { return sceCameraSetBacklight(devnum, mode) }

//go:linkname sceCameraGetNightmode sceCameraGetNightmode
func sceCameraGetNightmode(devnum int32, pMode *int32) int32

func GetNightmode(devnum int32, pMode *int32) int32 { return sceCameraGetNightmode(devnum, pMode) }

//go:linkname sceCameraSetNightmode sceCameraSetNightmode
func sceCameraSetNightmode(devnum int32, mode int32) int32

func SetNightmode(devnum int32, mode int32) int32 { return sceCameraSetNightmode(devnum, mode) }

//go:linkname sceCameraGetExposureCeiling sceCameraGetExposureCeiling
func sceCameraGetExposureCeiling(devnum int32, pMode *int32) int32

func GetExposureCeiling(devnum int32, pMode *int32) int32 {
	return sceCameraGetExposureCeiling(devnum, pMode)
}

//go:linkname sceCameraSetExposureCeiling sceCameraSetExposureCeiling
func sceCameraSetExposureCeiling(devnum int32, mode int32) int32

func SetExposureCeiling(devnum int32, mode int32) int32 {
	return sceCameraSetExposureCeiling(devnum, mode)
}

//go:linkname sceCameraGetAutoControlHold sceCameraGetAutoControlHold
func sceCameraGetAutoControlHold(devnum int32, pMode *int32) int32

func GetAutoControlHold(devnum int32, pMode *int32) int32 {
	return sceCameraGetAutoControlHold(devnum, pMode)
}

//go:linkname sceCameraSetAutoControlHold sceCameraSetAutoControlHold
func sceCameraSetAutoControlHold(devnum int32, mode int32) int32

func SetAutoControlHold(devnum int32, mode int32) int32 {
	return sceCameraSetAutoControlHold(devnum, mode)
}

//go:linkname sceCameraGetDeviceLocation sceCameraGetDeviceLocation
func sceCameraGetDeviceLocation(devnum int32, pLocation *common.FVector3) int32

func GetDeviceLocation(devnum int32, pLocation *common.FVector3) int32 {
	return sceCameraGetDeviceLocation(devnum, pLocation)
}

//go:linkname sceCameraGetImageQuality sceCameraGetImageQuality
func sceCameraGetImageQuality(devnum int32, pLevel *int32) int32

func GetImageQuality(devnum int32, pLevel *int32) int32 {
	return sceCameraGetImageQuality(devnum, pLevel)
}

//go:linkname sceCameraSetImageQuality sceCameraSetImageQuality
func sceCameraSetImageQuality(devnum int32, level int32) int32

func SetImageQuality(devnum int32, level int32) int32 { return sceCameraSetImageQuality(devnum, level) }

//go:linkname sceCameraGetNoiseReduction sceCameraGetNoiseReduction
func sceCameraGetNoiseReduction(devnum int32, pLevel *int32) int32

func GetNoiseReduction(devnum int32, pLevel *int32) int32 {
	return sceCameraGetNoiseReduction(devnum, pLevel)
}

//go:linkname sceCameraSetNoiseReduction sceCameraSetNoiseReduction
func sceCameraSetNoiseReduction(devnum int32, level int32) int32

func SetNoiseReduction(devnum int32, level int32) int32 {
	return sceCameraSetNoiseReduction(devnum, level)
}

//go:linkname sceCameraGetSharpnessOff sceCameraGetSharpnessOff
func sceCameraGetSharpnessOff(devnum int32, pLevel *int32) int32

func GetSharpnessOff(devnum int32, pLevel *int32) int32 {
	return sceCameraGetSharpnessOff(devnum, pLevel)
}

//go:linkname sceCameraSetSharpnessOff sceCameraSetSharpnessOff
func sceCameraSetSharpnessOff(devnum int32, level int32) int32

func SetSharpnessOff(devnum int32, level int32) int32 { return sceCameraSetSharpnessOff(devnum, level) }
