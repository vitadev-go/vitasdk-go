//go:build vita

// Generated from psp2/sblrng.h.
package sblrng

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// KernelGetRandomNumberParam matches SceKernelGetRandomNumberParam from psp2/sblrng.h.
type KernelGetRandomNumberParam struct {
	DstSize  uint32
	Reserved uint32
}

//go:linkname _sceKernelGetRandomNumber _sceKernelGetRandomNumber
func _sceKernelGetRandomNumber(dst unsafe.Pointer, length common.Size, param *KernelGetRandomNumberParam) int32

func KernelGetRandomNumberRaw(dst unsafe.Pointer, length common.Size, param *KernelGetRandomNumberParam) int32 {
	return _sceKernelGetRandomNumber(dst, length, param)
}
