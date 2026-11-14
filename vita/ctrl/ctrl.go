//go:build vita

// Package ctrl provides Go bindings for the Vita controller APIs in psp2/ctrl.h.
package ctrl

import _ "unsafe"

// Data matches SceCtrlData from psp2common/ctrl.h.
type Data struct {
	TimeStamp uint64
	Buttons   uint32
	LX        uint8
	LY        uint8
	RX        uint8
	RY        uint8
	Up        uint8
	Right     uint8
	Down      uint8
	Left      uint8
	LT        uint8
	RT        uint8
	L1        uint8
	R1        uint8
	Triangle  uint8
	Circle    uint8
	Cross     uint8
	Square    uint8
	Reserved  [4]uint8
}

const (
	PortDefault int32 = 0

	ModeDigital    int32 = 0
	ModeAnalog     int32 = 1
	ModeAnalogWide int32 = 2
)

const (
	ButtonSelect      uint32 = 0x00000001
	ButtonL3          uint32 = 0x00000002
	ButtonR3          uint32 = 0x00000004
	ButtonStart       uint32 = 0x00000008
	ButtonUp          uint32 = 0x00000010
	ButtonRight       uint32 = 0x00000020
	ButtonDown        uint32 = 0x00000040
	ButtonLeft        uint32 = 0x00000080
	ButtonL2          uint32 = 0x00000100
	ButtonR2          uint32 = 0x00000200
	ButtonL1          uint32 = 0x00000400
	ButtonR1          uint32 = 0x00000800
	ButtonTriangle    uint32 = 0x00001000
	ButtonCircle      uint32 = 0x00002000
	ButtonCross       uint32 = 0x00004000
	ButtonSquare      uint32 = 0x00008000
	ButtonIntercepted uint32 = 0x00010000
	ButtonHeadphone   uint32 = 0x00080000
	ButtonVolumeUp    uint32 = 0x00100000
	ButtonVolumeDown  uint32 = 0x00200000
	ButtonPower       uint32 = 0x40000000
)

//go:linkname sceCtrlSetSamplingMode sceCtrlSetSamplingMode
func sceCtrlSetSamplingMode(mode int32) int32

//go:linkname sceCtrlPeekBufferPositive sceCtrlPeekBufferPositive
//go:noescape
func sceCtrlPeekBufferPositive(port int32, data *Data, count int32) int32

//go:linkname sceCtrlReadBufferPositive sceCtrlReadBufferPositive
//go:noescape
func sceCtrlReadBufferPositive(port int32, data *Data, count int32) int32

//go:linkname sceCtrlPeekBufferPositiveExt2 sceCtrlPeekBufferPositiveExt2
//go:noescape
func sceCtrlPeekBufferPositiveExt2(port int32, data *Data, count int32) int32

//go:linkname sceCtrlReadBufferPositiveExt2 sceCtrlReadBufferPositiveExt2
//go:noescape
func sceCtrlReadBufferPositiveExt2(port int32, data *Data, count int32) int32

// SetSamplingMode sets the controller mode. Use ModeAnalog for sticks.
func SetSamplingMode(mode int32) int32 {
	return sceCtrlSetSamplingMode(mode)
}

// PeekBufferPositive reads the current controller state without waiting.
func PeekBufferPositive(port int32, data *Data, count int32) int32 {
	return sceCtrlPeekBufferPositive(port, data, count)
}

// ReadBufferPositive waits for and reads controller state.
func ReadBufferPositive(port int32, data *Data, count int32) int32 {
	return sceCtrlReadBufferPositive(port, data, count)
}

// PeekBufferPositiveExt2 reads the full controller state without waiting.
func PeekBufferPositiveExt2(port int32, data *Data, count int32) int32 {
	return sceCtrlPeekBufferPositiveExt2(port, data, count)
}

// ReadBufferPositiveExt2 waits for and reads the full controller state.
func ReadBufferPositiveExt2(port int32, data *Data, count int32) int32 {
	return sceCtrlReadBufferPositiveExt2(port, data, count)
}
