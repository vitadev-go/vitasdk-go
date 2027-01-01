//go:build vita

// Generated from psp2/mtpif.h.
package mtpif

import (
	_ "unsafe"
)

//go:linkname sceMtpIfStartDriver sceMtpIfStartDriver
func sceMtpIfStartDriver(flags int32) int32

func StartDriver(flags int32) int32 { return sceMtpIfStartDriver(flags) }

//go:linkname sceMtpIfStopDriver sceMtpIfStopDriver
func sceMtpIfStopDriver(flags int32) int32

func StopDriver(flags int32) int32 { return sceMtpIfStopDriver(flags) }
