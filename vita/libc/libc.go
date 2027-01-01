//go:build vita

// Generated from psp2/libc.h.
package libc

import (
	_ "unsafe"
)

//go:linkname strncat strncat
func strncat(dest *byte, src *byte, count uint32) *byte

func Strncat(dest *byte, src *byte, count uint32) *byte { return strncat(dest, src, count) }

//go:linkname strncpy_s strncpy_s
func strncpy_s(dest *byte, destSize uint32, src *byte, count uint32) int32

func StrncpyS(dest *byte, destSize uint32, src *byte, count uint32) int32 {
	return strncpy_s(dest, destSize, src, count)
}
