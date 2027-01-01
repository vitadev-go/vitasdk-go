//go:build vita

// Generated from psp2/kernel/clib.h.
package clib

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// Mspace matches SceClibMspace from psp2/kernel/clib.h.
type Mspace = unsafe.Pointer

// MspaceStats matches SceClibMspaceStats from psp2/kernel/clib.h.
type MspaceStats struct {
	Capacity     common.Size
	Unk          common.Size
	PeakInUse    common.Size
	CurrentInUse common.Size
}

//go:linkname sceClibAbort sceClibAbort
func sceClibAbort()

func Abort() { sceClibAbort() }

//go:linkname sceClibLookCtypeTable sceClibLookCtypeTable
func sceClibLookCtypeTable(ch byte) byte

func LookCtypeTable(ch byte) byte { return sceClibLookCtypeTable(ch) }

//go:linkname sceClibTolower sceClibTolower
func sceClibTolower(ch byte) int32

func Tolower(ch byte) int32 { return sceClibTolower(ch) }

//go:linkname sceClibToupper sceClibToupper
func sceClibToupper(ch byte) int32

func Toupper(ch byte) int32 { return sceClibToupper(ch) }

//go:linkname sceClibVprintf sceClibVprintf
func sceClibVprintf(fmt *byte, args unsafe.Pointer) int32

func Vprintf(fmt *byte, args unsafe.Pointer) int32 { return sceClibVprintf(fmt, args) }

//go:linkname sceClibVsnprintf sceClibVsnprintf
func sceClibVsnprintf(dst *byte, dstMaxSize common.Size, fmt *byte, args unsafe.Pointer) int32

func Vsnprintf(dst *byte, dstMaxSize common.Size, fmt *byte, args unsafe.Pointer) int32 {
	return sceClibVsnprintf(dst, dstMaxSize, fmt, args)
}

//go:linkname sceClibStrncpy sceClibStrncpy
func sceClibStrncpy(dst *byte, src *byte, len common.Size) *byte

func Strncpy(dst *byte, src *byte, len common.Size) *byte { return sceClibStrncpy(dst, src, len) }

//go:linkname sceClibStrncat sceClibStrncat
func sceClibStrncat(dst *byte, src *byte, len common.Size) *byte

func Strncat(dst *byte, src *byte, len common.Size) *byte { return sceClibStrncat(dst, src, len) }

//go:linkname sceClibStrchr sceClibStrchr
func sceClibStrchr(s *byte, ch int32) *byte

func Strchr(s *byte, ch int32) *byte { return sceClibStrchr(s, ch) }

//go:linkname sceClibStrrchr sceClibStrrchr
func sceClibStrrchr(src *byte, ch int32) *byte

func Strrchr(src *byte, ch int32) *byte { return sceClibStrrchr(src, ch) }

//go:linkname sceClibStrstr sceClibStrstr
func sceClibStrstr(s1 *byte, s2 *byte) *byte

func Strstr(s1 *byte, s2 *byte) *byte { return sceClibStrstr(s1, s2) }

//go:linkname sceClibStrcmp sceClibStrcmp
func sceClibStrcmp(s1 *byte, s2 *byte) int32

func Strcmp(s1 *byte, s2 *byte) int32 { return sceClibStrcmp(s1, s2) }

//go:linkname sceClibStrncmp sceClibStrncmp
func sceClibStrncmp(s1 *byte, s2 *byte, len common.Size) int32

func Strncmp(s1 *byte, s2 *byte, len common.Size) int32 { return sceClibStrncmp(s1, s2, len) }

//go:linkname sceClibStrncasecmp sceClibStrncasecmp
func sceClibStrncasecmp(s1 *byte, s2 *byte, len common.Size) int32

func Strncasecmp(s1 *byte, s2 *byte, len common.Size) int32 { return sceClibStrncasecmp(s1, s2, len) }

//go:linkname sceClibStrnlen sceClibStrnlen
func sceClibStrnlen(s1 *byte, maxLen common.Size) common.Size

func Strnlen(s1 *byte, maxLen common.Size) common.Size { return sceClibStrnlen(s1, maxLen) }

//go:linkname sceClibMemset sceClibMemset
func sceClibMemset(dst unsafe.Pointer, ch int32, len common.Size) unsafe.Pointer

func Memset(dst unsafe.Pointer, ch int32, len common.Size) unsafe.Pointer {
	return sceClibMemset(dst, ch, len)
}

//go:linkname sceClibMemcpy sceClibMemcpy
func sceClibMemcpy(dst unsafe.Pointer, src unsafe.Pointer, len common.Size) unsafe.Pointer

func Memcpy(dst unsafe.Pointer, src unsafe.Pointer, len common.Size) unsafe.Pointer {
	return sceClibMemcpy(dst, src, len)
}

//go:linkname sceClibMemcpy_safe sceClibMemcpy_safe
func sceClibMemcpy_safe(dst unsafe.Pointer, src unsafe.Pointer, len common.Size) unsafe.Pointer

func MemcpySafe(dst unsafe.Pointer, src unsafe.Pointer, len common.Size) unsafe.Pointer {
	return sceClibMemcpy_safe(dst, src, len)
}

//go:linkname sceClibMemmove sceClibMemmove
func sceClibMemmove(dst unsafe.Pointer, src unsafe.Pointer, len common.Size) unsafe.Pointer

func Memmove(dst unsafe.Pointer, src unsafe.Pointer, len common.Size) unsafe.Pointer {
	return sceClibMemmove(dst, src, len)
}

//go:linkname sceClibMemcmp sceClibMemcmp
func sceClibMemcmp(s1 unsafe.Pointer, s2 unsafe.Pointer, len common.Size) int32

func Memcmp(s1 unsafe.Pointer, s2 unsafe.Pointer, len common.Size) int32 {
	return sceClibMemcmp(s1, s2, len)
}

//go:linkname sceClibMemchr sceClibMemchr
func sceClibMemchr(src unsafe.Pointer, ch int32, len common.Size) unsafe.Pointer

func Memchr(src unsafe.Pointer, ch int32, len common.Size) unsafe.Pointer {
	return sceClibMemchr(src, ch, len)
}

//go:linkname sceClibMspaceCreate sceClibMspaceCreate
func sceClibMspaceCreate(memblock unsafe.Pointer, size common.Size) Mspace

func MspaceCreate(memblock unsafe.Pointer, size common.Size) Mspace {
	return sceClibMspaceCreate(memblock, size)
}

//go:linkname sceClibMspaceDestroy sceClibMspaceDestroy
func sceClibMspaceDestroy(mspace Mspace)

func MspaceDestroy(mspace Mspace) { sceClibMspaceDestroy(mspace) }

//go:linkname sceClibMspaceMallocUsableSize sceClibMspaceMallocUsableSize
func sceClibMspaceMallocUsableSize(ptr unsafe.Pointer) common.Size

func MspaceMallocUsableSize(ptr unsafe.Pointer) common.Size {
	return sceClibMspaceMallocUsableSize(ptr)
}

//go:linkname sceClibMspaceIsHeapEmpty sceClibMspaceIsHeapEmpty
func sceClibMspaceIsHeapEmpty(mspace Mspace) int32

func MspaceIsHeapEmpty(mspace Mspace) int32 { return sceClibMspaceIsHeapEmpty(mspace) }

//go:linkname sceClibMspaceMallocStats sceClibMspaceMallocStats
func sceClibMspaceMallocStats(mspace Mspace, stats *MspaceStats)

func MspaceMallocStats(mspace Mspace, stats *MspaceStats) { sceClibMspaceMallocStats(mspace, stats) }

//go:linkname sceClibMspaceMallocStatsFast sceClibMspaceMallocStatsFast
func sceClibMspaceMallocStatsFast(mspace Mspace, stats *MspaceStats)

func MspaceMallocStatsFast(mspace Mspace, stats *MspaceStats) {
	sceClibMspaceMallocStatsFast(mspace, stats)
}

//go:linkname sceClibMspaceMalloc sceClibMspaceMalloc
func sceClibMspaceMalloc(mspace Mspace, size common.Size) unsafe.Pointer

func MspaceMalloc(mspace Mspace, size common.Size) unsafe.Pointer {
	return sceClibMspaceMalloc(mspace, size)
}

//go:linkname sceClibMspaceCalloc sceClibMspaceCalloc
func sceClibMspaceCalloc(mspace Mspace, num common.Size, size common.Size) unsafe.Pointer

func MspaceCalloc(mspace Mspace, num common.Size, size common.Size) unsafe.Pointer {
	return sceClibMspaceCalloc(mspace, num, size)
}

//go:linkname sceClibMspaceRealloc sceClibMspaceRealloc
func sceClibMspaceRealloc(mspace Mspace, ptr unsafe.Pointer, size common.Size) unsafe.Pointer

func MspaceRealloc(mspace Mspace, ptr unsafe.Pointer, size common.Size) unsafe.Pointer {
	return sceClibMspaceRealloc(mspace, ptr, size)
}

//go:linkname sceClibMspaceReallocalign sceClibMspaceReallocalign
func sceClibMspaceReallocalign(mspace Mspace, ptr unsafe.Pointer, size common.Size, alignment common.Size) unsafe.Pointer

func MspaceReallocalign(mspace Mspace, ptr unsafe.Pointer, size common.Size, alignment common.Size) unsafe.Pointer {
	return sceClibMspaceReallocalign(mspace, ptr, size, alignment)
}

//go:linkname sceClibMspaceMemalign sceClibMspaceMemalign
func sceClibMspaceMemalign(mspace Mspace, alignment common.Size, size common.Size) unsafe.Pointer

func MspaceMemalign(mspace Mspace, alignment common.Size, size common.Size) unsafe.Pointer {
	return sceClibMspaceMemalign(mspace, alignment, size)
}

//go:linkname sceClibMspaceFree sceClibMspaceFree
func sceClibMspaceFree(mspace Mspace, ptr unsafe.Pointer)

func MspaceFree(mspace Mspace, ptr unsafe.Pointer) { sceClibMspaceFree(mspace, ptr) }
