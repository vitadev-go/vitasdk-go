//go:build vita

// Generated from psp2/deci4p/user.h.
package deci4p

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

//go:linkname sceKernelDeci4pOpen sceKernelDeci4pOpen
func sceKernelDeci4pOpen(protoname *byte, protonum uint32, bufsize common.Size) common.UID

func KernelDeci4pOpen(protoname *byte, protonum uint32, bufsize common.Size) common.UID {
	return sceKernelDeci4pOpen(protoname, protonum, bufsize)
}

//go:linkname sceKernelDeci4pClose sceKernelDeci4pClose
func sceKernelDeci4pClose(socketid common.UID) int32

func KernelDeci4pClose(socketid common.UID) int32 { return sceKernelDeci4pClose(socketid) }

//go:linkname sceKernelDeci4pDisableWatchpoint sceKernelDeci4pDisableWatchpoint
func sceKernelDeci4pDisableWatchpoint() int32

func KernelDeci4pDisableWatchpoint() int32 { return sceKernelDeci4pDisableWatchpoint() }

//go:linkname sceKernelDeci4pEnableWatchpoint sceKernelDeci4pEnableWatchpoint
func sceKernelDeci4pEnableWatchpoint() int32

func KernelDeci4pEnableWatchpoint() int32 { return sceKernelDeci4pEnableWatchpoint() }

//go:linkname sceKernelDeci4pIsProcessAttached sceKernelDeci4pIsProcessAttached
func sceKernelDeci4pIsProcessAttached() int32

func KernelDeci4pIsProcessAttached() int32 { return sceKernelDeci4pIsProcessAttached() }

//go:linkname sceKernelDeci4pRead sceKernelDeci4pRead
func sceKernelDeci4pRead(socketid common.UID, buffer unsafe.Pointer, size common.Size, reserved uint32) int32

func KernelDeci4pRead(socketid common.UID, buffer unsafe.Pointer, size common.Size, reserved uint32) int32 {
	return sceKernelDeci4pRead(socketid, buffer, size, reserved)
}

//go:linkname sceKernelDeci4pRegisterCallback sceKernelDeci4pRegisterCallback
func sceKernelDeci4pRegisterCallback(socketid common.UID, cbid common.UID) int32

func KernelDeci4pRegisterCallback(socketid common.UID, cbid common.UID) int32 {
	return sceKernelDeci4pRegisterCallback(socketid, cbid)
}

//go:linkname sceKernelDeci4pWrite sceKernelDeci4pWrite
func sceKernelDeci4pWrite(socketid common.UID, buffer unsafe.Pointer, size common.Size, reserved uint32) int32

func KernelDeci4pWrite(socketid common.UID, buffer unsafe.Pointer, size common.Size, reserved uint32) int32 {
	return sceKernelDeci4pWrite(socketid, buffer, size, reserved)
}
