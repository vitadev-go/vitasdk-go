//go:build vita

// Generated from psp2common/power.h.
package power

import (
	"unsafe"
)

const (
	ErrorInvalidValue          ErrorCode = 0x802b0000
	ErrorAlreadyRegistered     ErrorCode = 0x802b0001
	ErrorCallbackNotRegistered ErrorCode = 0x802b0002
	ErrorCantSuspend           ErrorCode = 0x802b0003
	ErrorNoBattery             ErrorCode = 0x802b0100
	ErrorDetecting             ErrorCode = 0x802b0101
)

const (
	CBAfterSystemResume  CallbackType = 0x80
	CBBatteryOnline      CallbackType = 0x100
	CBThermalSuspend     CallbackType = 0x200
	CBLowBatterySuspend  CallbackType = 0x400
	CBLowBattery         CallbackType = 0x800
	CBPowerOnline        CallbackType = 0x1000
	CBSystemSuspend      CallbackType = 0x10000
	CBSystemResuming     CallbackType = 0x20000
	CBSystemResume       CallbackType = 0x40000
	CBUnk0x100000        CallbackType = 0x100000
	CBAppResume          CallbackType = 0x200000
	CBAppSuspend         CallbackType = 0x400000
	CBAppResuming        CallbackType = 0x800000
	CBButtonPsStartPress CallbackType = 0x4000000
	CBButtonPsPowerPress CallbackType = 0x8000000
	CBButtonPsHold       CallbackType = 0x10000000
	CBButtonPsPress      CallbackType = 0x20000000
	CBButtonPowerHold    CallbackType = 0x40000000
	CBButtonPowerPress   CallbackType = 0x80000000
	CBValidMaskKernel    CallbackType = 0xfcf71f80
	CBValidMaskSystem    CallbackType = 0xfcf71f80
	CBValidMaskNonSystem CallbackType = 0x361180
)

// ErrorCode matches ScePowerErrorCode from psp2common/power.h.
type ErrorCode uint32

// CallbackType matches ScePowerCallbackType from psp2common/power.h.
type CallbackType uint32

// Callback matches ScePowerCallback from psp2common/power.h.
type Callback = unsafe.Pointer
