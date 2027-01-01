//go:build vita

// Generated from psp2/sblacmgr.h.
package sblacmgr

import (
	_ "unsafe"
)

//go:linkname sceSblACMgrIsGameProgram sceSblACMgrIsGameProgram
func sceSblACMgrIsGameProgram(result *int32) int32

func IsGameProgram(result *int32) int32 { return sceSblACMgrIsGameProgram(result) }

//go:linkname _sceSblACMgrIsGameProgram _sceSblACMgrIsGameProgram
func _sceSblACMgrIsGameProgram(result *int32) int32

func IsGameProgramRaw(result *int32) int32 { return _sceSblACMgrIsGameProgram(result) }
