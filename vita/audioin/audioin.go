//go:build vita

// Generated from psp2/audioin.h.
package audioin

import (
	"unsafe"
)

//go:linkname sceAudioInOpenPort sceAudioInOpenPort
func sceAudioInOpenPort(portType PortType, grain int32, freq int32, param Param) int32

func OpenPort(portType PortType, grain int32, freq int32, param Param) int32 {
	return sceAudioInOpenPort(portType, grain, freq, param)
}

//go:linkname sceAudioInOpenPortForDiag sceAudioInOpenPortForDiag
func sceAudioInOpenPortForDiag(portType PortType, grain int32, freq int32, param Param) int32

func OpenPortForDiag(portType PortType, grain int32, freq int32, param Param) int32 {
	return sceAudioInOpenPortForDiag(portType, grain, freq, param)
}

//go:linkname sceAudioInReleasePort sceAudioInReleasePort
func sceAudioInReleasePort(port int32) int32

func ReleasePort(port int32) int32 { return sceAudioInReleasePort(port) }

//go:linkname sceAudioInInput sceAudioInInput
func sceAudioInInput(port int32, destPtr unsafe.Pointer) int32

func Input(port int32, destPtr unsafe.Pointer) int32 { return sceAudioInInput(port, destPtr) }

//go:linkname sceAudioInInputWithInputDeviceState sceAudioInInputWithInputDeviceState
func sceAudioInInputWithInputDeviceState(port int32, destPtr unsafe.Pointer, inputDeviceState *int32) int32

func InputWithInputDeviceState(port int32, destPtr unsafe.Pointer, inputDeviceState *int32) int32 {
	return sceAudioInInputWithInputDeviceState(port, destPtr, inputDeviceState)
}

//go:linkname sceAudioInGetAdopt sceAudioInGetAdopt
func sceAudioInGetAdopt(portType PortType) int32

func GetAdopt(portType PortType) int32 { return sceAudioInGetAdopt(portType) }

//go:linkname sceAudioInGetStatus sceAudioInGetStatus
func sceAudioInGetStatus(select_ int32) int32

func GetStatus(select_ int32) int32 { return sceAudioInGetStatus(select_) }

//go:linkname sceAudioInGetInput sceAudioInGetInput
func sceAudioInGetInput() int32

func GetInput() int32 { return sceAudioInGetInput() }

//go:linkname sceAudioInSelectInput sceAudioInSelectInput
func sceAudioInSelectInput(inputMode InputMode) int32

func SelectInput(inputMode InputMode) int32 { return sceAudioInSelectInput(inputMode) }

//go:linkname sceAudioInSetMute sceAudioInSetMute
func sceAudioInSetMute(command MuteCommand) int32

func SetMute(command MuteCommand) int32 { return sceAudioInSetMute(command) }

//go:linkname sceAudioInSetMicGain sceAudioInSetMicGain
func sceAudioInSetMicGain(port int32, gain int32) int32

func SetMicGain(port int32, gain int32) int32 { return sceAudioInSetMicGain(port, gain) }

//go:linkname sceAudioInGetMicGain sceAudioInGetMicGain
func sceAudioInGetMicGain(port int32) int32

func GetMicGain(port int32) int32 { return sceAudioInGetMicGain(port) }
