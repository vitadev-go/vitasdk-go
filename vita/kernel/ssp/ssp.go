//go:build vita

// Generated from psp2/kernel/ssp.h.
package ssp

import (
	_ "unsafe"
)

//go:linkname sceLibSspStackChkFail sceLibSspStackChkFail
func sceLibSspStackChkFail()

func StackChkFail() { sceLibSspStackChkFail() }
