//go:build vita

// Generated from psp2/paf/stdc.h.
package paf

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

//go:linkname sce_paf_malloc sce_paf_malloc
func sce_paf_malloc(size common.Size) unsafe.Pointer

func PafMalloc(size common.Size) unsafe.Pointer { return sce_paf_malloc(size) }

//go:linkname sce_paf_free sce_paf_free
func sce_paf_free(ptr unsafe.Pointer)

func PafFree(ptr unsafe.Pointer) { sce_paf_free(ptr) }

//go:linkname sce_paf_memalign sce_paf_memalign
func sce_paf_memalign(align common.Size, length common.Size) unsafe.Pointer

func PafMemalign(align common.Size, length common.Size) unsafe.Pointer {
	return sce_paf_memalign(align, length)
}

//go:linkname sce_paf_memchr sce_paf_memchr
func sce_paf_memchr(src unsafe.Pointer, ch int32, length common.Size) unsafe.Pointer

func PafMemchr(src unsafe.Pointer, ch int32, length common.Size) unsafe.Pointer {
	return sce_paf_memchr(src, ch, length)
}

//go:linkname sce_paf_memcmp sce_paf_memcmp
func sce_paf_memcmp(s1 unsafe.Pointer, s2 unsafe.Pointer, n common.Size) int32

func PafMemcmp(s1 unsafe.Pointer, s2 unsafe.Pointer, n common.Size) int32 {
	return sce_paf_memcmp(s1, s2, n)
}

//go:linkname sce_paf_memcpy sce_paf_memcpy
func sce_paf_memcpy(dst unsafe.Pointer, src unsafe.Pointer, len common.Size) unsafe.Pointer

func PafMemcpy(dst unsafe.Pointer, src unsafe.Pointer, len common.Size) unsafe.Pointer {
	return sce_paf_memcpy(dst, src, len)
}

//go:linkname sce_paf_memset sce_paf_memset
func sce_paf_memset(dst unsafe.Pointer, ch int32, len common.Size) unsafe.Pointer

func PafMemset(dst unsafe.Pointer, ch int32, len common.Size) unsafe.Pointer {
	return sce_paf_memset(dst, ch, len)
}

//go:linkname sce_paf_memmove sce_paf_memmove
func sce_paf_memmove(dst unsafe.Pointer, src unsafe.Pointer, len common.Size) unsafe.Pointer

func PafMemmove(dst unsafe.Pointer, src unsafe.Pointer, len common.Size) unsafe.Pointer {
	return sce_paf_memmove(dst, src, len)
}

//go:linkname sce_paf_vsnprintf sce_paf_vsnprintf
func sce_paf_vsnprintf(dst *byte, max uint32, fmt *byte, arg unsafe.Pointer) int32

func PafVsnprintf(dst *byte, max uint32, fmt *byte, arg unsafe.Pointer) int32 {
	return sce_paf_vsnprintf(dst, max, fmt, arg)
}

//go:linkname sce_paf_bcmp sce_paf_bcmp
func sce_paf_bcmp(ptr1 unsafe.Pointer, ptr2 unsafe.Pointer, num common.Size) int32

func PafBcmp(ptr1 unsafe.Pointer, ptr2 unsafe.Pointer, num common.Size) int32 {
	return sce_paf_bcmp(ptr1, ptr2, num)
}

//go:linkname sce_paf_bcopy sce_paf_bcopy
func sce_paf_bcopy(dst unsafe.Pointer, src unsafe.Pointer, n common.Size) unsafe.Pointer

func PafBcopy(dst unsafe.Pointer, src unsafe.Pointer, n common.Size) unsafe.Pointer {
	return sce_paf_bcopy(dst, src, n)
}

//go:linkname sce_paf_bzero sce_paf_bzero
func sce_paf_bzero(dst unsafe.Pointer, n common.Size) unsafe.Pointer

func PafBzero(dst unsafe.Pointer, n common.Size) unsafe.Pointer { return sce_paf_bzero(dst, n) }

//go:linkname sce_paf_strchr sce_paf_strchr
func sce_paf_strchr(s *byte, ch int32) *byte

func PafStrchr(s *byte, ch int32) *byte { return sce_paf_strchr(s, ch) }

//go:linkname sce_paf_strcmp sce_paf_strcmp
func sce_paf_strcmp(s1 *byte, s2 *byte) int32

func PafStrcmp(s1 *byte, s2 *byte) int32 { return sce_paf_strcmp(s1, s2) }

//go:linkname sce_paf_strlen sce_paf_strlen
func sce_paf_strlen(s *byte) uint32

func PafStrlen(s *byte) uint32 { return sce_paf_strlen(s) }

//go:linkname sce_paf_strcasecmp sce_paf_strcasecmp
func sce_paf_strcasecmp(s1 *byte, s2 *byte) int32

func PafStrcasecmp(s1 *byte, s2 *byte) int32 { return sce_paf_strcasecmp(s1, s2) }

//go:linkname sce_paf_strncasecmp sce_paf_strncasecmp
func sce_paf_strncasecmp(s1 *byte, s2 *byte, len common.Size) int32

func PafStrncasecmp(s1 *byte, s2 *byte, len common.Size) int32 {
	return sce_paf_strncasecmp(s1, s2, len)
}

//go:linkname sce_paf_strncmp sce_paf_strncmp
func sce_paf_strncmp(s1 *byte, s2 *byte, len common.Size) int32

func PafStrncmp(s1 *byte, s2 *byte, len common.Size) int32 { return sce_paf_strncmp(s1, s2, len) }

//go:linkname sce_paf_strncpy sce_paf_strncpy
func sce_paf_strncpy(dst *byte, src *byte, len common.Size) *byte

func PafStrncpy(dst *byte, src *byte, len common.Size) *byte { return sce_paf_strncpy(dst, src, len) }

//go:linkname sce_paf_strrchr sce_paf_strrchr
func sce_paf_strrchr(s *byte, ch int32) *byte

func PafStrrchr(s *byte, ch int32) *byte { return sce_paf_strrchr(s, ch) }

//go:linkname sce_paf_strtod sce_paf_strtod
func sce_paf_strtod(nptr *byte, endptr **byte) float64

func PafStrtod(nptr *byte, endptr **byte) float64 { return sce_paf_strtod(nptr, endptr) }
