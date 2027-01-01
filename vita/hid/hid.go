//go:build vita

// Generated from psp2/hid.h.
package hid

import (
	_ "unsafe"
)

const (
	MaxReport      int32 = 0x10
	MaxDeviceCount int32 = 8
)

// KeyboardReport matches SceHidKeyboardReport from psp2/hid.h.
type KeyboardReport struct {
	Reserved  uint8
	Modifiers [2]uint8
	Keycodes  [6]uint8
	Reserved2 [7]uint8
	Timestamp uint64
}

// MouseReport matches SceHidMouseReport from psp2/hid.h.
type MouseReport struct {
	Buttons   uint8
	Reserved  uint8
	RelX      int16
	RelY      int16
	Wheel     int8
	Tilt      int8
	Timestamp uint64
}

//go:linkname sceHidKeyboardEnumerate sceHidKeyboardEnumerate
func sceHidKeyboardEnumerate(handle *int32, count int32) int32

func KeyboardEnumerate(handle *int32, count int32) int32 {
	return sceHidKeyboardEnumerate(handle, count)
}

//go:linkname sceHidKeyboardRead sceHidKeyboardRead
func sceHidKeyboardRead(handle uint32, reports **KeyboardReport, nReports int32) int32

func KeyboardRead(handle uint32, reports **KeyboardReport, nReports int32) int32 {
	return sceHidKeyboardRead(handle, reports, nReports)
}

//go:linkname sceHidKeyboardPeek sceHidKeyboardPeek
func sceHidKeyboardPeek(handle uint32, reports **KeyboardReport, nReports int32) int32

func KeyboardPeek(handle uint32, reports **KeyboardReport, nReports int32) int32 {
	return sceHidKeyboardPeek(handle, reports, nReports)
}

//go:linkname sceHidMouseEnumerate sceHidMouseEnumerate
func sceHidMouseEnumerate(handle *int32, count int32) int32

func MouseEnumerate(handle *int32, count int32) int32 { return sceHidMouseEnumerate(handle, count) }

//go:linkname sceHidMouseRead sceHidMouseRead
func sceHidMouseRead(handle uint32, reports **MouseReport, nReports int32) int32

func MouseRead(handle uint32, reports **MouseReport, nReports int32) int32 {
	return sceHidMouseRead(handle, reports, nReports)
}
