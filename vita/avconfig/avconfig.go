//go:build vita

// Generated from psp2/avconfig.h.
package avconfig

import (
	_ "unsafe"
)

const (
	ColorSpaceModeDefault      ColorSpaceMode = 0
	ColorSpaceModeHighContrast ColorSpaceMode = 1
)

// ColorSpaceMode matches SceAVConfigColorSpaceMode from psp2/avconfig.h.
type ColorSpaceMode uint8

//go:linkname sceAVConfigGetDisplayMaxBrightness sceAVConfigGetDisplayMaxBrightness
func sceAVConfigGetDisplayMaxBrightness(maxBrightness *int32) int32

func GetDisplayMaxBrightness(maxBrightness *int32) int32 {
	return sceAVConfigGetDisplayMaxBrightness(maxBrightness)
}

//go:linkname sceAVConfigSetDisplayBrightness sceAVConfigSetDisplayBrightness
func sceAVConfigSetDisplayBrightness(brightness int32) int32

func SetDisplayBrightness(brightness int32) int32 { return sceAVConfigSetDisplayBrightness(brightness) }

//go:linkname sceAVConfigGetShutterVol sceAVConfigGetShutterVol
func sceAVConfigGetShutterVol(volume *int32) int32

func GetShutterVol(volume *int32) int32 { return sceAVConfigGetShutterVol(volume) }

//go:linkname sceAVConfigGetSystemVol sceAVConfigGetSystemVol
func sceAVConfigGetSystemVol(volume *int32) int32

func GetSystemVol(volume *int32) int32 { return sceAVConfigGetSystemVol(volume) }

//go:linkname sceAVConfigSetSystemVol sceAVConfigSetSystemVol
func sceAVConfigSetSystemVol(volume int32) int32

func SetSystemVol(volume int32) int32 { return sceAVConfigSetSystemVol(volume) }

//go:linkname sceAVConfigMuteOn sceAVConfigMuteOn
func sceAVConfigMuteOn() int32

func MuteOn() int32 { return sceAVConfigMuteOn() }

//go:linkname sceAVConfigSetDisplayColorSpaceMode sceAVConfigSetDisplayColorSpaceMode
func sceAVConfigSetDisplayColorSpaceMode(csm int32) int32

func SetDisplayColorSpaceMode(csm int32) int32 { return sceAVConfigSetDisplayColorSpaceMode(csm) }
