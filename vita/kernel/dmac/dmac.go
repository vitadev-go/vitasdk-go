//go:build vita

// Generated from psp2/kernel/dmac.h.
package dmac

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

//go:linkname sceDmacMemcpy sceDmacMemcpy
func sceDmacMemcpy(dst unsafe.Pointer, src unsafe.Pointer, size common.Size) int32

func Memcpy(dst unsafe.Pointer, src unsafe.Pointer, size common.Size) int32 {
	return sceDmacMemcpy(dst, src, size)
}

//go:linkname sceDmacMemset sceDmacMemset
func sceDmacMemset(dst unsafe.Pointer, ch int32, size common.Size) int32

func Memset(dst unsafe.Pointer, ch int32, size common.Size) int32 {
	return sceDmacMemset(dst, ch, size)
}
