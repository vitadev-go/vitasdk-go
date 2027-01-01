//go:build vita

// Generated from psp2/audioout.h.
package audioout

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

//go:linkname sceAudioOutOpenPort sceAudioOutOpenPort
func sceAudioOutOpenPort(type_ PortType, len int32, freq int32, mode Mode) int32

func OpenPort(type_ PortType, len int32, freq int32, mode Mode) int32 {
	return sceAudioOutOpenPort(type_, len, freq, mode)
}

//go:linkname sceAudioOutOpenExtPort sceAudioOutOpenExtPort
func sceAudioOutOpenExtPort(len int32, mode Mode) int32

func OpenExtPort(len int32, mode Mode) int32 { return sceAudioOutOpenExtPort(len, mode) }

//go:linkname sceAudioOutReleasePort sceAudioOutReleasePort
func sceAudioOutReleasePort(port int32) int32

func ReleasePort(port int32) int32 { return sceAudioOutReleasePort(port) }

//go:linkname sceAudioOutOutput sceAudioOutOutput
func sceAudioOutOutput(port int32, buf unsafe.Pointer) int32

func Output(port int32, buf unsafe.Pointer) int32 { return sceAudioOutOutput(port, buf) }

//go:linkname sceAudioOutSetVolume sceAudioOutSetVolume
func sceAudioOutSetVolume(port int32, ch ChannelFlag, vol *int32) int32

func SetVolume(port int32, ch ChannelFlag, vol *int32) int32 {
	return sceAudioOutSetVolume(port, ch, vol)
}

//go:linkname sceAudioOutSetConfig sceAudioOutSetConfig
func sceAudioOutSetConfig(port int32, len common.Size, freq int32, mode Mode) int32

func SetConfig(port int32, len common.Size, freq int32, mode Mode) int32 {
	return sceAudioOutSetConfig(port, len, freq, mode)
}

//go:linkname sceAudioOutGetConfig sceAudioOutGetConfig
func sceAudioOutGetConfig(port int32, type_ ConfigType) int32

func GetConfig(port int32, type_ ConfigType) int32 { return sceAudioOutGetConfig(port, type_) }

//go:linkname sceAudioOutSetAlcMode sceAudioOutSetAlcMode
func sceAudioOutSetAlcMode(mode AlcMode) int32

func SetAlcMode(mode AlcMode) int32 { return sceAudioOutSetAlcMode(mode) }

//go:linkname sceAudioOutSetCompress sceAudioOutSetCompress
func sceAudioOutSetCompress(port int32, enable int32) int32

func SetCompress(port int32, enable int32) int32 { return sceAudioOutSetCompress(port, enable) }

//go:linkname sceAudioOutSetEffectType sceAudioOutSetEffectType
func sceAudioOutSetEffectType(effectType EffectType) int32

func SetEffectType(effectType EffectType) int32 { return sceAudioOutSetEffectType(effectType) }

//go:linkname sceAudioOutSetAdoptMode sceAudioOutSetAdoptMode
func sceAudioOutSetAdoptMode(mode AdoptMode) int32

func SetAdoptMode(mode AdoptMode) int32 { return sceAudioOutSetAdoptMode(mode) }

//go:linkname sceAudioOutSetAdopt_forUser sceAudioOutSetAdopt_forUser
func sceAudioOutSetAdopt_forUser(type_ PortType, adopt int32, rampLength int32, waitForCompletion int32) int32

func SetadoptForuser(type_ PortType, adopt int32, rampLength int32, waitForCompletion int32) int32 {
	return sceAudioOutSetAdopt_forUser(type_, adopt, rampLength, waitForCompletion)
}

//go:linkname sceAudioOutSetPortVolume_forUser sceAudioOutSetPortVolume_forUser
func sceAudioOutSetPortVolume_forUser(portMask int32, volume uint32, rampLength int32) int32

func SetportvolumeForuser(portMask int32, volume uint32, rampLength int32) int32 {
	return sceAudioOutSetPortVolume_forUser(portMask, volume, rampLength)
}

//go:linkname sceAudioOutGetPortVolume_forUser sceAudioOutGetPortVolume_forUser
func sceAudioOutGetPortVolume_forUser(type_ PortType) int32

func GetportvolumeForuser(type_ PortType) int32 { return sceAudioOutGetPortVolume_forUser(type_) }

//go:linkname sceAudioOutGetRestSample sceAudioOutGetRestSample
func sceAudioOutGetRestSample(port int32) int32

func GetRestSample(port int32) int32 { return sceAudioOutGetRestSample(port) }

//go:linkname sceAudioOutGetAdopt sceAudioOutGetAdopt
func sceAudioOutGetAdopt(type_ PortType) int32

func GetAdopt(type_ PortType) int32 { return sceAudioOutGetAdopt(type_) }
