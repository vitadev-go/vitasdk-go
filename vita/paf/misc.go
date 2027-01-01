//go:build vita

// Generated from psp2/paf/misc.h.
package paf

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
	"github.com/vitadev-go/vitasdk-go/vita/kernel/threadmgr"
)

// DateTime matches ScePafDateTime from psp2/paf/misc.h.
type DateTime struct {
	Data     common.DateTime
	Data0x10 int32
	Data0x14 int32
}

// Sha1Context matches ScePafSha1Context from psp2/paf/misc.h.
type Sha1Context struct {
	H   [5]uint32
	Unk [84]byte
}

// HeapContext matches ScePafHeapContext from psp2/paf/misc.h.
type HeapContext struct {
	Vtable          unsafe.Pointer
	Heap            unsafe.Pointer
	Membase         unsafe.Pointer
	Size            common.Size
	Name            [32]byte
	IsImportMembase int8
	IsSkipDebugMsg  int8
	Data0x32        byte
	Data0x33        byte
	Data0x34        int32
	LwMtx           threadmgr.LwMutexWork
	MemblkID        common.UID
	Mode            int32
}

// HeapOpt matches ScePafHeapOpt from psp2/paf/misc.h.
type HeapOpt struct {
	A1             int32
	A2             int32
	IsSkipDebugMsg int8
	A3             [3]byte
	Mode           int32
	A5             int32
}

//go:linkname scePafGetCurrentClockLocalTime scePafGetCurrentClockLocalTime
func scePafGetCurrentClockLocalTime(data *DateTime) int32

func GetCurrentClockLocalTime(data *DateTime) int32 { return scePafGetCurrentClockLocalTime(data) }

//go:linkname scePafSha1Init scePafSha1Init
func scePafSha1Init(context *Sha1Context) int32

func Sha1Init(context *Sha1Context) int32 { return scePafSha1Init(context) }

//go:linkname scePafSha1Update scePafSha1Update
func scePafSha1Update(context *Sha1Context, data unsafe.Pointer, length common.Size) int32

func Sha1Update(context *Sha1Context, data unsafe.Pointer, length common.Size) int32 {
	return scePafSha1Update(context, data, length)
}

//go:linkname scePafSha1Result scePafSha1Result
func scePafSha1Result(context *Sha1Context, dst unsafe.Pointer) int32

func Sha1Result(context *Sha1Context, dst unsafe.Pointer) int32 {
	return scePafSha1Result(context, dst)
}

//go:linkname scePafCreateHeap scePafCreateHeap
func scePafCreateHeap(context *HeapContext, membase unsafe.Pointer, size common.Size, name *byte, opt *HeapOpt)

func CreateHeap(context *HeapContext, membase unsafe.Pointer, size common.Size, name *byte, opt *HeapOpt) {
	scePafCreateHeap(context, membase, size, name, opt)
}

//go:linkname scePafDeleteHeap scePafDeleteHeap
func scePafDeleteHeap(context *HeapContext)

func DeleteHeap(context *HeapContext) { scePafDeleteHeap(context) }

//go:linkname scePafMallocWithContext scePafMallocWithContext
func scePafMallocWithContext(context *HeapContext, len common.Size) unsafe.Pointer

func MallocWithContext(context *HeapContext, len common.Size) unsafe.Pointer {
	return scePafMallocWithContext(context, len)
}

//go:linkname scePafFreeWithContext scePafFreeWithContext
func scePafFreeWithContext(context *HeapContext, ptr unsafe.Pointer)

func FreeWithContext(context *HeapContext, ptr unsafe.Pointer) { scePafFreeWithContext(context, ptr) }

//go:linkname scePafMallocAlignWithContext scePafMallocAlignWithContext
func scePafMallocAlignWithContext(context *HeapContext, align uint32, len common.Size) unsafe.Pointer

func MallocAlignWithContext(context *HeapContext, align uint32, len common.Size) unsafe.Pointer {
	return scePafMallocAlignWithContext(context, align, len)
}

//go:linkname scePafReallocWithContext scePafReallocWithContext
func scePafReallocWithContext(context *HeapContext, ptr unsafe.Pointer, len common.Size) unsafe.Pointer

func ReallocWithContext(context *HeapContext, ptr unsafe.Pointer, len common.Size) unsafe.Pointer {
	return scePafReallocWithContext(context, ptr, len)
}
