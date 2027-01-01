//go:build vita

// Generated from psp2/kernel/debugled.h.
package debugled

import (
	_ "unsafe"
)

//go:linkname sceDebugLedInvokeHandle0 sceDebugLedInvokeHandle0
func sceDebugLedInvokeHandle0(arg0 int32, arg1 int32, arg2 int32, arg3 int32)

func InvokeHandle0(arg0 int32, arg1 int32, arg2 int32, arg3 int32) {
	sceDebugLedInvokeHandle0(arg0, arg1, arg2, arg3)
}

//go:linkname sceDebugLedInvokeHandle1 sceDebugLedInvokeHandle1
func sceDebugLedInvokeHandle1(arg0 int32, arg1 int32, arg2 int32, arg3 int32)

func InvokeHandle1(arg0 int32, arg1 int32, arg2 int32, arg3 int32) {
	sceDebugLedInvokeHandle1(arg0, arg1, arg2, arg3)
}

//go:linkname sceKernelGetGPI sceKernelGetGPI
func sceKernelGetGPI() uint32

func GetGPI() uint32 { return sceKernelGetGPI() }

//go:linkname sceKernelSetGPO sceKernelSetGPO
func sceKernelSetGPO(bits uint32) int32

func SetGPO(bits uint32) int32 { return sceKernelSetGPO(bits) }
