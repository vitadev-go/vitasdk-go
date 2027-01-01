//go:build vita

// Generated from psp2/kernel/rng.h.
package rng

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

//go:linkname sceKernelGetRandomNumber sceKernelGetRandomNumber
func sceKernelGetRandomNumber(output unsafe.Pointer, size common.Size) int32

func GetRandomNumber(output unsafe.Pointer, size common.Size) int32 {
	return sceKernelGetRandomNumber(output, size)
}
