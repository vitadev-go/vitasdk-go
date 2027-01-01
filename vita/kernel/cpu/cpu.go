//go:build vita

// Generated from psp2/kernel/cpu.h.
package cpu

import (
	_ "unsafe"
)

const (
	CPUMaskUser0  int32 = 0x10000
	CPUMaskUser1  int32 = 0x20000
	CPUMaskUser2  int32 = 0x40000
	CPUMaskSystem int32 = 0x80000
)

//go:linkname sceKernelGetCpuId sceKernelGetCpuId
func sceKernelGetCpuId() int32

func GetCpuId() int32 { return sceKernelGetCpuId() }

//go:linkname sceKernelAtomicSet8 sceKernelAtomicSet8
func sceKernelAtomicSet8(store *int8, value int8)

func AtomicSet8(store *int8, value int8) { sceKernelAtomicSet8(store, value) }

//go:linkname sceKernelAtomicSet16 sceKernelAtomicSet16
func sceKernelAtomicSet16(store *int16, value int16)

func AtomicSet16(store *int16, value int16) { sceKernelAtomicSet16(store, value) }

//go:linkname sceKernelAtomicSet32 sceKernelAtomicSet32
func sceKernelAtomicSet32(store *int32, value int32)

func AtomicSet32(store *int32, value int32) { sceKernelAtomicSet32(store, value) }

//go:linkname sceKernelAtomicSet64 sceKernelAtomicSet64
func sceKernelAtomicSet64(store *int64, value int64)

func AtomicSet64(store *int64, value int64) { sceKernelAtomicSet64(store, value) }

//go:linkname sceKernelAtomicCompareAndSet8 sceKernelAtomicCompareAndSet8
func sceKernelAtomicCompareAndSet8(store *int8, value int8, newValue int8) int8

func AtomicCompareAndSet8(store *int8, value int8, newValue int8) int8 {
	return sceKernelAtomicCompareAndSet8(store, value, newValue)
}

//go:linkname sceKernelAtomicCompareAndSet16 sceKernelAtomicCompareAndSet16
func sceKernelAtomicCompareAndSet16(store *int16, value int16, newValue int16) int16

func AtomicCompareAndSet16(store *int16, value int16, newValue int16) int16 {
	return sceKernelAtomicCompareAndSet16(store, value, newValue)
}

//go:linkname sceKernelAtomicCompareAndSet32 sceKernelAtomicCompareAndSet32
func sceKernelAtomicCompareAndSet32(store *int32, value int32, newValue int32) int32

func AtomicCompareAndSet32(store *int32, value int32, newValue int32) int32 {
	return sceKernelAtomicCompareAndSet32(store, value, newValue)
}

//go:linkname sceKernelAtomicCompareAndSet64 sceKernelAtomicCompareAndSet64
func sceKernelAtomicCompareAndSet64(store *int64, value int64, newValue int64) int64

func AtomicCompareAndSet64(store *int64, value int64, newValue int64) int64 {
	return sceKernelAtomicCompareAndSet64(store, value, newValue)
}

//go:linkname sceKernelAtomicAddAndGet8 sceKernelAtomicAddAndGet8
func sceKernelAtomicAddAndGet8(store *int8, value int8) int8

func AtomicAddAndGet8(store *int8, value int8) int8 { return sceKernelAtomicAddAndGet8(store, value) }

//go:linkname sceKernelAtomicAddAndGet16 sceKernelAtomicAddAndGet16
func sceKernelAtomicAddAndGet16(store *int16, value int16) int16

func AtomicAddAndGet16(store *int16, value int16) int16 {
	return sceKernelAtomicAddAndGet16(store, value)
}

//go:linkname sceKernelAtomicAddAndGet32 sceKernelAtomicAddAndGet32
func sceKernelAtomicAddAndGet32(store *int32, value int32) int32

func AtomicAddAndGet32(store *int32, value int32) int32 {
	return sceKernelAtomicAddAndGet32(store, value)
}

//go:linkname sceKernelAtomicAddAndGet64 sceKernelAtomicAddAndGet64
func sceKernelAtomicAddAndGet64(store *int64, value int64) int64

func AtomicAddAndGet64(store *int64, value int64) int64 {
	return sceKernelAtomicAddAndGet64(store, value)
}

//go:linkname sceKernelAtomicAddUnless8 sceKernelAtomicAddUnless8
func sceKernelAtomicAddUnless8(store *int8, value int8, cmpv int8) int32

func AtomicAddUnless8(store *int8, value int8, cmpv int8) int32 {
	return sceKernelAtomicAddUnless8(store, value, cmpv)
}

//go:linkname sceKernelAtomicAddUnless16 sceKernelAtomicAddUnless16
func sceKernelAtomicAddUnless16(store *int16, value int16, cmpv int16) int32

func AtomicAddUnless16(store *int16, value int16, cmpv int16) int32 {
	return sceKernelAtomicAddUnless16(store, value, cmpv)
}

//go:linkname sceKernelAtomicAddUnless32 sceKernelAtomicAddUnless32
func sceKernelAtomicAddUnless32(store *int32, value int32, cmpv int32) int32

func AtomicAddUnless32(store *int32, value int32, cmpv int32) int32 {
	return sceKernelAtomicAddUnless32(store, value, cmpv)
}

//go:linkname sceKernelAtomicAddUnless64 sceKernelAtomicAddUnless64
func sceKernelAtomicAddUnless64(store *int64, value int64, cmpv int64) int32

func AtomicAddUnless64(store *int64, value int64, cmpv int64) int32 {
	return sceKernelAtomicAddUnless64(store, value, cmpv)
}

//go:linkname sceKernelAtomicSubAndGet8 sceKernelAtomicSubAndGet8
func sceKernelAtomicSubAndGet8(store *int8, value int8) int8

func AtomicSubAndGet8(store *int8, value int8) int8 { return sceKernelAtomicSubAndGet8(store, value) }

//go:linkname sceKernelAtomicSubAndGet16 sceKernelAtomicSubAndGet16
func sceKernelAtomicSubAndGet16(store *int16, value int16) int16

func AtomicSubAndGet16(store *int16, value int16) int16 {
	return sceKernelAtomicSubAndGet16(store, value)
}

//go:linkname sceKernelAtomicSubAndGet32 sceKernelAtomicSubAndGet32
func sceKernelAtomicSubAndGet32(store *int32, value int32) int32

func AtomicSubAndGet32(store *int32, value int32) int32 {
	return sceKernelAtomicSubAndGet32(store, value)
}

//go:linkname sceKernelAtomicSubAndGet64 sceKernelAtomicSubAndGet64
func sceKernelAtomicSubAndGet64(store *int64, value int64) int64

func AtomicSubAndGet64(store *int64, value int64) int64 {
	return sceKernelAtomicSubAndGet64(store, value)
}

//go:linkname sceKernelAtomicAndAndGet8 sceKernelAtomicAndAndGet8
func sceKernelAtomicAndAndGet8(store *int8, value int8) int8

func AtomicAndAndGet8(store *int8, value int8) int8 { return sceKernelAtomicAndAndGet8(store, value) }

//go:linkname sceKernelAtomicAndAndGet16 sceKernelAtomicAndAndGet16
func sceKernelAtomicAndAndGet16(store *int16, value int16) int16

func AtomicAndAndGet16(store *int16, value int16) int16 {
	return sceKernelAtomicAndAndGet16(store, value)
}

//go:linkname sceKernelAtomicAndAndGet32 sceKernelAtomicAndAndGet32
func sceKernelAtomicAndAndGet32(store *int32, value int32) int32

func AtomicAndAndGet32(store *int32, value int32) int32 {
	return sceKernelAtomicAndAndGet32(store, value)
}

//go:linkname sceKernelAtomicAndAndGet64 sceKernelAtomicAndAndGet64
func sceKernelAtomicAndAndGet64(store *int64, value int64) int64

func AtomicAndAndGet64(store *int64, value int64) int64 {
	return sceKernelAtomicAndAndGet64(store, value)
}

//go:linkname sceKernelAtomicOrAndGet8 sceKernelAtomicOrAndGet8
func sceKernelAtomicOrAndGet8(store *int8, value int8) int8

func AtomicOrAndGet8(store *int8, value int8) int8 { return sceKernelAtomicOrAndGet8(store, value) }

//go:linkname sceKernelAtomicOrAndGet16 sceKernelAtomicOrAndGet16
func sceKernelAtomicOrAndGet16(store *int16, value int16) int16

func AtomicOrAndGet16(store *int16, value int16) int16 {
	return sceKernelAtomicOrAndGet16(store, value)
}

//go:linkname sceKernelAtomicOrAndGet32 sceKernelAtomicOrAndGet32
func sceKernelAtomicOrAndGet32(store *int32, value int32) int32

func AtomicOrAndGet32(store *int32, value int32) int32 {
	return sceKernelAtomicOrAndGet32(store, value)
}

//go:linkname sceKernelAtomicOrAndGet64 sceKernelAtomicOrAndGet64
func sceKernelAtomicOrAndGet64(store *int64, value int64) int64

func AtomicOrAndGet64(store *int64, value int64) int64 {
	return sceKernelAtomicOrAndGet64(store, value)
}

//go:linkname sceKernelAtomicXorAndGet8 sceKernelAtomicXorAndGet8
func sceKernelAtomicXorAndGet8(store *int8, value int8) int8

func AtomicXorAndGet8(store *int8, value int8) int8 { return sceKernelAtomicXorAndGet8(store, value) }

//go:linkname sceKernelAtomicXorAndGet16 sceKernelAtomicXorAndGet16
func sceKernelAtomicXorAndGet16(store *int16, value int16) int16

func AtomicXorAndGet16(store *int16, value int16) int16 {
	return sceKernelAtomicXorAndGet16(store, value)
}

//go:linkname sceKernelAtomicXorAndGet32 sceKernelAtomicXorAndGet32
func sceKernelAtomicXorAndGet32(store *int32, value int32) int32

func AtomicXorAndGet32(store *int32, value int32) int32 {
	return sceKernelAtomicXorAndGet32(store, value)
}

//go:linkname sceKernelAtomicXorAndGet64 sceKernelAtomicXorAndGet64
func sceKernelAtomicXorAndGet64(store *int64, value int64) int64

func AtomicXorAndGet64(store *int64, value int64) int64 {
	return sceKernelAtomicXorAndGet64(store, value)
}

//go:linkname sceKernelAtomicClearAndGet8 sceKernelAtomicClearAndGet8
func sceKernelAtomicClearAndGet8(store *int8, value int8) int8

func AtomicClearAndGet8(store *int8, value int8) int8 {
	return sceKernelAtomicClearAndGet8(store, value)
}

//go:linkname sceKernelAtomicClearAndGet16 sceKernelAtomicClearAndGet16
func sceKernelAtomicClearAndGet16(store *int16, value int16) int16

func AtomicClearAndGet16(store *int16, value int16) int16 {
	return sceKernelAtomicClearAndGet16(store, value)
}

//go:linkname sceKernelAtomicClearAndGet32 sceKernelAtomicClearAndGet32
func sceKernelAtomicClearAndGet32(store *int32, value int32) int32

func AtomicClearAndGet32(store *int32, value int32) int32 {
	return sceKernelAtomicClearAndGet32(store, value)
}

//go:linkname sceKernelAtomicClearAndGet64 sceKernelAtomicClearAndGet64
func sceKernelAtomicClearAndGet64(store *int64, value int64) int64

func AtomicClearAndGet64(store *int64, value int64) int64 {
	return sceKernelAtomicClearAndGet64(store, value)
}

//go:linkname sceKernelAtomicGetAndSet8 sceKernelAtomicGetAndSet8
func sceKernelAtomicGetAndSet8(store *int8, value int8) int8

func AtomicGetAndSet8(store *int8, value int8) int8 { return sceKernelAtomicGetAndSet8(store, value) }

//go:linkname sceKernelAtomicGetAndSet16 sceKernelAtomicGetAndSet16
func sceKernelAtomicGetAndSet16(store *int16, value int16) int16

func AtomicGetAndSet16(store *int16, value int16) int16 {
	return sceKernelAtomicGetAndSet16(store, value)
}

//go:linkname sceKernelAtomicGetAndSet32 sceKernelAtomicGetAndSet32
func sceKernelAtomicGetAndSet32(store *int32, value int32) int32

func AtomicGetAndSet32(store *int32, value int32) int32 {
	return sceKernelAtomicGetAndSet32(store, value)
}

//go:linkname sceKernelAtomicGetAndSet64 sceKernelAtomicGetAndSet64
func sceKernelAtomicGetAndSet64(store *int64, value int64) int64

func AtomicGetAndSet64(store *int64, value int64) int64 {
	return sceKernelAtomicGetAndSet64(store, value)
}

//go:linkname sceKernelAtomicGetAndAdd8 sceKernelAtomicGetAndAdd8
func sceKernelAtomicGetAndAdd8(store *int8, value int8) int8

func AtomicGetAndAdd8(store *int8, value int8) int8 { return sceKernelAtomicGetAndAdd8(store, value) }

//go:linkname sceKernelAtomicGetAndAdd16 sceKernelAtomicGetAndAdd16
func sceKernelAtomicGetAndAdd16(store *int16, value int16) int16

func AtomicGetAndAdd16(store *int16, value int16) int16 {
	return sceKernelAtomicGetAndAdd16(store, value)
}

//go:linkname sceKernelAtomicGetAndAdd32 sceKernelAtomicGetAndAdd32
func sceKernelAtomicGetAndAdd32(store *int32, value int32) int32

func AtomicGetAndAdd32(store *int32, value int32) int32 {
	return sceKernelAtomicGetAndAdd32(store, value)
}

//go:linkname sceKernelAtomicGetAndAdd64 sceKernelAtomicGetAndAdd64
func sceKernelAtomicGetAndAdd64(store *int64, value int64) int64

func AtomicGetAndAdd64(store *int64, value int64) int64 {
	return sceKernelAtomicGetAndAdd64(store, value)
}

//go:linkname sceKernelAtomicGetAndSub8 sceKernelAtomicGetAndSub8
func sceKernelAtomicGetAndSub8(store *int8, value int8) int8

func AtomicGetAndSub8(store *int8, value int8) int8 { return sceKernelAtomicGetAndSub8(store, value) }

//go:linkname sceKernelAtomicGetAndSub16 sceKernelAtomicGetAndSub16
func sceKernelAtomicGetAndSub16(store *int16, value int16) int16

func AtomicGetAndSub16(store *int16, value int16) int16 {
	return sceKernelAtomicGetAndSub16(store, value)
}

//go:linkname sceKernelAtomicGetAndSub32 sceKernelAtomicGetAndSub32
func sceKernelAtomicGetAndSub32(store *int32, value int32) int32

func AtomicGetAndSub32(store *int32, value int32) int32 {
	return sceKernelAtomicGetAndSub32(store, value)
}

//go:linkname sceKernelAtomicGetAndSub64 sceKernelAtomicGetAndSub64
func sceKernelAtomicGetAndSub64(store *int64, value int64) int64

func AtomicGetAndSub64(store *int64, value int64) int64 {
	return sceKernelAtomicGetAndSub64(store, value)
}

//go:linkname sceKernelAtomicGetAndAnd8 sceKernelAtomicGetAndAnd8
func sceKernelAtomicGetAndAnd8(store *int8, value int8) int8

func AtomicGetAndAnd8(store *int8, value int8) int8 { return sceKernelAtomicGetAndAnd8(store, value) }

//go:linkname sceKernelAtomicGetAndAnd16 sceKernelAtomicGetAndAnd16
func sceKernelAtomicGetAndAnd16(store *int16, value int16) int16

func AtomicGetAndAnd16(store *int16, value int16) int16 {
	return sceKernelAtomicGetAndAnd16(store, value)
}

//go:linkname sceKernelAtomicGetAndAnd32 sceKernelAtomicGetAndAnd32
func sceKernelAtomicGetAndAnd32(store *int32, value int32) int32

func AtomicGetAndAnd32(store *int32, value int32) int32 {
	return sceKernelAtomicGetAndAnd32(store, value)
}

//go:linkname sceKernelAtomicGetAndAnd64 sceKernelAtomicGetAndAnd64
func sceKernelAtomicGetAndAnd64(store *int64, value int64) int64

func AtomicGetAndAnd64(store *int64, value int64) int64 {
	return sceKernelAtomicGetAndAnd64(store, value)
}

//go:linkname sceKernelAtomicGetAndOr8 sceKernelAtomicGetAndOr8
func sceKernelAtomicGetAndOr8(store *int8, value int8) int8

func AtomicGetAndOr8(store *int8, value int8) int8 { return sceKernelAtomicGetAndOr8(store, value) }

//go:linkname sceKernelAtomicGetAndOr16 sceKernelAtomicGetAndOr16
func sceKernelAtomicGetAndOr16(store *int16, value int16) int16

func AtomicGetAndOr16(store *int16, value int16) int16 {
	return sceKernelAtomicGetAndOr16(store, value)
}

//go:linkname sceKernelAtomicGetAndOr32 sceKernelAtomicGetAndOr32
func sceKernelAtomicGetAndOr32(store *int32, value int32) int32

func AtomicGetAndOr32(store *int32, value int32) int32 {
	return sceKernelAtomicGetAndOr32(store, value)
}

//go:linkname sceKernelAtomicGetAndOr64 sceKernelAtomicGetAndOr64
func sceKernelAtomicGetAndOr64(store *int64, value int64) int64

func AtomicGetAndOr64(store *int64, value int64) int64 {
	return sceKernelAtomicGetAndOr64(store, value)
}

//go:linkname sceKernelAtomicGetAndXor8 sceKernelAtomicGetAndXor8
func sceKernelAtomicGetAndXor8(store *int8, value int8) int8

func AtomicGetAndXor8(store *int8, value int8) int8 { return sceKernelAtomicGetAndXor8(store, value) }

//go:linkname sceKernelAtomicGetAndXor16 sceKernelAtomicGetAndXor16
func sceKernelAtomicGetAndXor16(store *int16, value int16) int16

func AtomicGetAndXor16(store *int16, value int16) int16 {
	return sceKernelAtomicGetAndXor16(store, value)
}

//go:linkname sceKernelAtomicGetAndXor32 sceKernelAtomicGetAndXor32
func sceKernelAtomicGetAndXor32(store *int32, value int32) int32

func AtomicGetAndXor32(store *int32, value int32) int32 {
	return sceKernelAtomicGetAndXor32(store, value)
}

//go:linkname sceKernelAtomicGetAndXor64 sceKernelAtomicGetAndXor64
func sceKernelAtomicGetAndXor64(store *int64, value int64) int64

func AtomicGetAndXor64(store *int64, value int64) int64 {
	return sceKernelAtomicGetAndXor64(store, value)
}

//go:linkname sceKernelAtomicGetAndClear8 sceKernelAtomicGetAndClear8
func sceKernelAtomicGetAndClear8(store *int8, value int8) int8

func AtomicGetAndClear8(store *int8, value int8) int8 {
	return sceKernelAtomicGetAndClear8(store, value)
}

//go:linkname sceKernelAtomicGetAndClear16 sceKernelAtomicGetAndClear16
func sceKernelAtomicGetAndClear16(store *int16, value int16) int16

func AtomicGetAndClear16(store *int16, value int16) int16 {
	return sceKernelAtomicGetAndClear16(store, value)
}

//go:linkname sceKernelAtomicGetAndClear32 sceKernelAtomicGetAndClear32
func sceKernelAtomicGetAndClear32(store *int32, value int32) int32

func AtomicGetAndClear32(store *int32, value int32) int32 {
	return sceKernelAtomicGetAndClear32(store, value)
}

//go:linkname sceKernelAtomicGetAndClear64 sceKernelAtomicGetAndClear64
func sceKernelAtomicGetAndClear64(store *int64, value int64) int64

func AtomicGetAndClear64(store *int64, value int64) int64 {
	return sceKernelAtomicGetAndClear64(store, value)
}

//go:linkname sceKernelAtomicClearMask8 sceKernelAtomicClearMask8
func sceKernelAtomicClearMask8(store *int8, value int8)

func AtomicClearMask8(store *int8, value int8) { sceKernelAtomicClearMask8(store, value) }

//go:linkname sceKernelAtomicClearMask16 sceKernelAtomicClearMask16
func sceKernelAtomicClearMask16(store *int16, value int16)

func AtomicClearMask16(store *int16, value int16) { sceKernelAtomicClearMask16(store, value) }

//go:linkname sceKernelAtomicClearMask32 sceKernelAtomicClearMask32
func sceKernelAtomicClearMask32(store *int32, value int32)

func AtomicClearMask32(store *int32, value int32) { sceKernelAtomicClearMask32(store, value) }

//go:linkname sceKernelAtomicClearMask64 sceKernelAtomicClearMask64
func sceKernelAtomicClearMask64(store *int64, value int64)

func AtomicClearMask64(store *int64, value int64) { sceKernelAtomicClearMask64(store, value) }

//go:linkname sceKernelAtomicDecIfPositive8 sceKernelAtomicDecIfPositive8
func sceKernelAtomicDecIfPositive8(store *int8) int8

func AtomicDecIfPositive8(store *int8) int8 { return sceKernelAtomicDecIfPositive8(store) }

//go:linkname sceKernelAtomicDecIfPositive16 sceKernelAtomicDecIfPositive16
func sceKernelAtomicDecIfPositive16(store *int16) int16

func AtomicDecIfPositive16(store *int16) int16 { return sceKernelAtomicDecIfPositive16(store) }

//go:linkname sceKernelAtomicDecIfPositive32 sceKernelAtomicDecIfPositive32
func sceKernelAtomicDecIfPositive32(store *int32) int32

func AtomicDecIfPositive32(store *int32) int32 { return sceKernelAtomicDecIfPositive32(store) }

//go:linkname sceKernelAtomicDecIfPositive64 sceKernelAtomicDecIfPositive64
func sceKernelAtomicDecIfPositive64(store *int64) int64

func AtomicDecIfPositive64(store *int64) int64 { return sceKernelAtomicDecIfPositive64(store) }
