//go:build vita

// Generated from psp2/bgapputil.h.
package bgapputil

import (
	_ "unsafe"
)

const (
	BgappUtilErrorInvalidArg ErrorCode = 0x80106502
)

// ErrorCode matches SceBgAppUtilErrorCode from psp2/bgapputil.h.
type ErrorCode uint32

//go:linkname sceBgAppUtilStartBgApp sceBgAppUtilStartBgApp
func sceBgAppUtilStartBgApp(mode int32) int32

func StartBgApp(mode int32) int32 { return sceBgAppUtilStartBgApp(mode) }
