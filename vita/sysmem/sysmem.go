//go:build vita

// Package sysmem provides Go bindings for Vita user memory-block APIs.
package sysmem

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

type UID = common.UID

const MemBlockTypeUserCdramRW uint32 = 0x09408060

//go:linkname sceKernelAllocMemBlock sceKernelAllocMemBlock
func sceKernelAllocMemBlock(name *byte, blockType uint32, size common.Size, options unsafe.Pointer) UID

//go:linkname sceKernelGetMemBlockBase sceKernelGetMemBlockBase
//go:noescape
func sceKernelGetMemBlockBase(uid UID, base *unsafe.Pointer) int32

//go:linkname sceKernelFreeMemBlock sceKernelFreeMemBlock
func sceKernelFreeMemBlock(uid UID) int32

// AllocMemBlock allocates a Vita memory block.
func AllocMemBlock(name *byte, blockType uint32, size common.Size, options unsafe.Pointer) UID {
	return sceKernelAllocMemBlock(name, blockType, size, options)
}

// GetMemBlockBase returns the address of an allocated memory block.
func GetMemBlockBase(uid UID, base *unsafe.Pointer) int32 {
	return sceKernelGetMemBlockBase(uid, base)
}

// FreeMemBlock frees an allocated memory block.
func FreeMemBlock(uid UID) int32 {
	return sceKernelFreeMemBlock(uid)
}
