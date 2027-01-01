//go:build vita

// Generated from psp2/coredump.h.
package coredump

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// Handler matches SceCoredumpHandler from psp2/coredump.h.
type Handler = unsafe.Pointer

//go:linkname sceCoredumpRegisterCoredumpHandler sceCoredumpRegisterCoredumpHandler
func sceCoredumpRegisterCoredumpHandler(handler Handler, stackSize common.Size, handlerArg unsafe.Pointer) int32

func RegisterCoredumpHandler(handler Handler, stackSize common.Size, handlerArg unsafe.Pointer) int32 {
	return sceCoredumpRegisterCoredumpHandler(handler, stackSize, handlerArg)
}

//go:linkname sceCoredumpUnregisterCoredumpHandler sceCoredumpUnregisterCoredumpHandler
func sceCoredumpUnregisterCoredumpHandler() int32

func UnregisterCoredumpHandler() int32 { return sceCoredumpUnregisterCoredumpHandler() }
