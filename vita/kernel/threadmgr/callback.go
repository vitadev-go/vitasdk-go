//go:build vita

// Generated from psp2/kernel/threadmgr/callback.h.
package threadmgr

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

//go:linkname sceKernelCreateCallback sceKernelCreateCallback
func sceKernelCreateCallback(name *byte, attr uint32, func_ CallbackFunction, userData unsafe.Pointer) int32

func CreateCallback(name *byte, attr uint32, func_ CallbackFunction, userData unsafe.Pointer) int32 {
	return sceKernelCreateCallback(name, attr, func_, userData)
}

//go:linkname sceKernelGetCallbackInfo sceKernelGetCallbackInfo
func sceKernelGetCallbackInfo(cb common.UID, infop *CallbackInfo) int32

func GetCallbackInfo(cb common.UID, infop *CallbackInfo) int32 {
	return sceKernelGetCallbackInfo(cb, infop)
}

//go:linkname sceKernelDeleteCallback sceKernelDeleteCallback
func sceKernelDeleteCallback(cb common.UID) int32

func DeleteCallback(cb common.UID) int32 { return sceKernelDeleteCallback(cb) }

//go:linkname sceKernelNotifyCallback sceKernelNotifyCallback
func sceKernelNotifyCallback(cb common.UID, arg2 int32) int32

func NotifyCallback(cb common.UID, arg2 int32) int32 { return sceKernelNotifyCallback(cb, arg2) }

//go:linkname sceKernelCancelCallback sceKernelCancelCallback
func sceKernelCancelCallback(cb common.UID) int32

func CancelCallback(cb common.UID) int32 { return sceKernelCancelCallback(cb) }

//go:linkname sceKernelGetCallbackCount sceKernelGetCallbackCount
func sceKernelGetCallbackCount(cb common.UID) int32

func GetCallbackCount(cb common.UID) int32 { return sceKernelGetCallbackCount(cb) }

//go:linkname sceKernelCheckCallback sceKernelCheckCallback
func sceKernelCheckCallback() int32

func CheckCallback() int32 { return sceKernelCheckCallback() }
