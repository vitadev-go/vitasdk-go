//go:build vita

// Generated from psp2/shellutil.h.
package shellutil

import (
	"unsafe"
)

const (
	LockTypePsBtn         LockType = 1
	LockTypeQuickMenu     LockType = 2
	LockTypePoweroffMenu  LockType = 4
	LockTypeUnk8          LockType = 8
	LockTypeUSBConnection LockType = 0x10
	LockTypeMcInserted    LockType = 0x20
	LockTypeMcRemoved     LockType = 0x40
	LockTypeUnk80         LockType = 0x80
	LockTypeUnk100        LockType = 0x100
	LockTypeUnk200        LockType = 0x200
	LockTypeMusicPlayer   LockType = 0x400
	LockTypePsBtn2        LockType = 0x800
)

const (
	LockModeLock   LockMode = 1
	LockModeUnlock LockMode = 2
)

// LockType matches SceShellUtilLockType from psp2/shellutil.h.
type LockType uint16

// LockMode matches SceShellUtilLockMode from psp2/shellutil.h.
type LockMode uint8

// EventHandler matches SceShellUtilEventHandler from psp2/shellutil.h.
type EventHandler = unsafe.Pointer

// LaunchAppParam matches SceShellUtilLaunchAppParam from psp2/shellutil.h.
type LaunchAppParam struct {
	Cmd *byte
}

//go:linkname sceShellUtilInitEvents sceShellUtilInitEvents
func sceShellUtilInitEvents(unk int32) int32

func InitEvents(unk int32) int32 { return sceShellUtilInitEvents(unk) }

//go:linkname sceShellUtilRegisterEventHandler sceShellUtilRegisterEventHandler
func sceShellUtilRegisterEventHandler(handler *EventHandler, userData unsafe.Pointer) int32

func RegisterEventHandler(handler *EventHandler, userData unsafe.Pointer) int32 {
	return sceShellUtilRegisterEventHandler(handler, userData)
}

//go:linkname sceShellUtilLock sceShellUtilLock
func sceShellUtilLock(type_ LockType) int32

func Lock(type_ LockType) int32 { return sceShellUtilLock(type_) }

//go:linkname sceShellUtilUnlock sceShellUtilUnlock
func sceShellUtilUnlock(type_ LockType) int32

func Unlock(type_ LockType) int32 { return sceShellUtilUnlock(type_) }

//go:linkname sceShellUtilRequestLaunchApp sceShellUtilRequestLaunchApp
func sceShellUtilRequestLaunchApp(param *LaunchAppParam) int32

func RequestLaunchApp(param *LaunchAppParam) int32 { return sceShellUtilRequestLaunchApp(param) }

//go:linkname sceShellUtilLaunchAppRequestLaunchApp sceShellUtilLaunchAppRequestLaunchApp
func sceShellUtilLaunchAppRequestLaunchApp(param *LaunchAppParam) int32

func LaunchAppRequestLaunchApp(param *LaunchAppParam) int32 {
	return sceShellUtilLaunchAppRequestLaunchApp(param)
}
