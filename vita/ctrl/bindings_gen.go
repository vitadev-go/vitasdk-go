//go:build vita

// Generated from psp2/ctrl.h, psp2common/ctrl.h.
package ctrl

import (
	_ "unsafe"
)

const (
	ErrorInvalidArg   ErrorCode = 0x80340001
	ErrorPrivRequired ErrorCode = 0x80340002
	ErrorNoDevice     ErrorCode = 0x80340020
	ErrorNotSupported ErrorCode = 0x80340021
	ErrorInvalidMode  ErrorCode = 0x80340022
	ErrorFatal        ErrorCode = 0x803400ff
)

const (
	Select      Buttons = 1
	L3          Buttons = 2
	R3          Buttons = 4
	Start       Buttons = 8
	Up          Buttons = 0x10
	Right       Buttons = 0x20
	Down        Buttons = 0x40
	Left        Buttons = 0x80
	Ltrigger    Buttons = 0x100
	L2          Buttons = 0x100
	Rtrigger    Buttons = 0x200
	R2          Buttons = 0x200
	L1          Buttons = 0x400
	R1          Buttons = 0x800
	Triangle    Buttons = 0x1000
	Circle      Buttons = 0x2000
	Cross       Buttons = 0x4000
	Square      Buttons = 0x8000
	Intercepted Buttons = 0x10000
	Psbutton    Buttons = 0x10000
	Headphone   Buttons = 0x80000
	Volup       Buttons = 0x100000
	Voldown     Buttons = 0x200000
	Power       Buttons = 0x40000000
)

const (
	TypeUnpaired ExternalInputMode = 0
	TypePhy      ExternalInputMode = 1
	TypeVirt     ExternalInputMode = 2
	TypeDS3      ExternalInputMode = 4
	TypeDS4      ExternalInputMode = 8
)

// ErrorCode matches SceCtrlErrorCode from psp2common/ctrl.h.
type ErrorCode uint32

// Buttons matches SceCtrlButtons from psp2common/ctrl.h.
type Buttons uint32

// ExternalInputMode matches SceCtrlExternalInputMode from psp2common/ctrl.h.
type ExternalInputMode uint8

// PadInputMode matches SceCtrlPadInputMode from psp2common/ctrl.h.
type PadInputMode uint8

// RapidFireRule matches SceCtrlRapidFireRule from psp2common/ctrl.h.
type RapidFireRule struct {
	Mask    uint32
	Trigger uint32
	Target  uint32
	Delay   uint32
	Make    uint32
	Break   uint32
}

// Actuator matches SceCtrlActuator from psp2common/ctrl.h.
type Actuator struct {
	Small uint8
	Large uint8
	Unk   [6]uint8
}

// PortInfo matches SceCtrlPortInfo from psp2common/ctrl.h.
type PortInfo struct {
	Port [5]uint8
	Unk  [11]uint8
}

//go:linkname sceCtrlSetSamplingModeExt sceCtrlSetSamplingModeExt
func sceCtrlSetSamplingModeExt(mode PadInputMode) int32

func SetSamplingModeExt(mode PadInputMode) int32 { return sceCtrlSetSamplingModeExt(mode) }

//go:linkname sceCtrlGetSamplingMode sceCtrlGetSamplingMode
func sceCtrlGetSamplingMode(pMode *PadInputMode) int32

func GetSamplingMode(pMode *PadInputMode) int32 { return sceCtrlGetSamplingMode(pMode) }

//go:linkname sceCtrlPeekBufferPositive2 sceCtrlPeekBufferPositive2
func sceCtrlPeekBufferPositive2(port int32, padData *Data, count int32) int32

func PeekBufferPositive2(port int32, padData *Data, count int32) int32 {
	return sceCtrlPeekBufferPositive2(port, padData, count)
}

//go:linkname sceCtrlPeekBufferPositiveExt sceCtrlPeekBufferPositiveExt
func sceCtrlPeekBufferPositiveExt(port int32, padData *Data, count int32) int32

func PeekBufferPositiveExt(port int32, padData *Data, count int32) int32 {
	return sceCtrlPeekBufferPositiveExt(port, padData, count)
}

//go:linkname sceCtrlPeekBufferNegative sceCtrlPeekBufferNegative
func sceCtrlPeekBufferNegative(port int32, padData *Data, count int32) int32

func PeekBufferNegative(port int32, padData *Data, count int32) int32 {
	return sceCtrlPeekBufferNegative(port, padData, count)
}

//go:linkname sceCtrlPeekBufferNegative2 sceCtrlPeekBufferNegative2
func sceCtrlPeekBufferNegative2(port int32, padData *Data, count int32) int32

func PeekBufferNegative2(port int32, padData *Data, count int32) int32 {
	return sceCtrlPeekBufferNegative2(port, padData, count)
}

//go:linkname sceCtrlReadBufferPositive2 sceCtrlReadBufferPositive2
func sceCtrlReadBufferPositive2(port int32, padData *Data, count int32) int32

func ReadBufferPositive2(port int32, padData *Data, count int32) int32 {
	return sceCtrlReadBufferPositive2(port, padData, count)
}

//go:linkname sceCtrlReadBufferPositiveExt sceCtrlReadBufferPositiveExt
func sceCtrlReadBufferPositiveExt(port int32, padData *Data, count int32) int32

func ReadBufferPositiveExt(port int32, padData *Data, count int32) int32 {
	return sceCtrlReadBufferPositiveExt(port, padData, count)
}

//go:linkname sceCtrlReadBufferNegative sceCtrlReadBufferNegative
func sceCtrlReadBufferNegative(port int32, padData *Data, count int32) int32

func ReadBufferNegative(port int32, padData *Data, count int32) int32 {
	return sceCtrlReadBufferNegative(port, padData, count)
}

//go:linkname sceCtrlReadBufferNegative2 sceCtrlReadBufferNegative2
func sceCtrlReadBufferNegative2(port int32, padData *Data, count int32) int32

func ReadBufferNegative2(port int32, padData *Data, count int32) int32 {
	return sceCtrlReadBufferNegative2(port, padData, count)
}

//go:linkname sceCtrlSetRapidFire sceCtrlSetRapidFire
func sceCtrlSetRapidFire(port int32, idx int32, pRule *RapidFireRule) int32

func SetRapidFire(port int32, idx int32, pRule *RapidFireRule) int32 {
	return sceCtrlSetRapidFire(port, idx, pRule)
}

//go:linkname sceCtrlClearRapidFire sceCtrlClearRapidFire
func sceCtrlClearRapidFire(port int32, idx int32) int32

func ClearRapidFire(port int32, idx int32) int32 { return sceCtrlClearRapidFire(port, idx) }

//go:linkname sceCtrlSetActuator sceCtrlSetActuator
func sceCtrlSetActuator(port int32, pState *Actuator) int32

func SetActuator(port int32, pState *Actuator) int32 { return sceCtrlSetActuator(port, pState) }

//go:linkname sceCtrlSetLightBar sceCtrlSetLightBar
func sceCtrlSetLightBar(port int32, r uint8, g uint8, b uint8) int32

func SetLightBar(port int32, r uint8, g uint8, b uint8) int32 {
	return sceCtrlSetLightBar(port, r, g, b)
}

//go:linkname sceCtrlGetControllerPortInfo sceCtrlGetControllerPortInfo
func sceCtrlGetControllerPortInfo(info *PortInfo) int32

func GetControllerPortInfo(info *PortInfo) int32 { return sceCtrlGetControllerPortInfo(info) }

//go:linkname sceCtrlGetBatteryInfo sceCtrlGetBatteryInfo
func sceCtrlGetBatteryInfo(port int32, batt *uint8) int32

func GetBatteryInfo(port int32, batt *uint8) int32 { return sceCtrlGetBatteryInfo(port, batt) }

//go:linkname sceCtrlSetButtonIntercept sceCtrlSetButtonIntercept
func sceCtrlSetButtonIntercept(intercept int32) int32

func SetButtonIntercept(intercept int32) int32 { return sceCtrlSetButtonIntercept(intercept) }

//go:linkname sceCtrlGetButtonIntercept sceCtrlGetButtonIntercept
func sceCtrlGetButtonIntercept(intercept *int32) int32

func GetButtonIntercept(intercept *int32) int32 { return sceCtrlGetButtonIntercept(intercept) }

//go:linkname sceCtrlIsMultiControllerSupported sceCtrlIsMultiControllerSupported
func sceCtrlIsMultiControllerSupported() int32

func IsMultiControllerSupported() int32 { return sceCtrlIsMultiControllerSupported() }
