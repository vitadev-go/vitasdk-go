//go:build vita

// Generated from psp2/shutter_sound.h.
package shutter_sound

import (
	_ "unsafe"
)

const (
	ErrorInvalidArgument ErrorCode = 0x80105201
	ErrorInternal        ErrorCode = 0x80105202
	ErrorFatal           ErrorCode = 0x80105203
)

const (
	TypeSaveImage      Type = 0
	TypeSaveVideoStart Type = 1
	TypeSaveVideoEnd   Type = 2
)

// ErrorCode matches SceShutterSoundErrorCode from psp2/shutter_sound.h.
type ErrorCode uint32

// Type matches SceShutterSoundType from psp2/shutter_sound.h.
type Type uint8

//go:linkname sceShutterSoundPlay sceShutterSoundPlay
func sceShutterSoundPlay(type_ uint32) int32

func Play(type_ uint32) int32 { return sceShutterSoundPlay(type_) }
