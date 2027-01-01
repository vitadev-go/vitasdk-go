//go:build vita

// Generated from psp2/pamgr.h.
package pamgr

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// KernelPaTraceBufferParam is an opaque type matching struct SceKernelPaTraceBufferParam from psp2/pamgr.h.
type KernelPaTraceBufferParam struct{}

// KernelPaGpuSampledData is an opaque type matching struct SceKernelPaGpuSampledData from psp2/pamgr.h.
type KernelPaGpuSampledData struct{}

// KernelPaGpuTraceParam is an opaque type matching struct SceKernelPaGpuTraceParam from psp2/pamgr.h.
type KernelPaGpuTraceParam struct{}

// KernelPaCounterTraceParam is an opaque type matching struct SceKernelPaCounterTraceParam from psp2/pamgr.h.
type KernelPaCounterTraceParam struct{}

// KernelPaArmTraceParam is an opaque type matching struct SceKernelPaArmTraceParam from psp2/pamgr.h.
type KernelPaArmTraceParam struct{}

//go:linkname sceKernelPaGetTraceBufferSize sceKernelPaGetTraceBufferSize
func sceKernelPaGetTraceBufferSize(type_ uint32) common.Size

func KernelPaGetTraceBufferSize(type_ uint32) common.Size {
	return sceKernelPaGetTraceBufferSize(type_)
}

//go:linkname sceKernelPaGetIoBaseAddress sceKernelPaGetIoBaseAddress
func sceKernelPaGetIoBaseAddress() uint32

func KernelPaGetIoBaseAddress() uint32 { return sceKernelPaGetIoBaseAddress() }

//go:linkname sceKernelPaGetTimebaseFrequency sceKernelPaGetTimebaseFrequency
func sceKernelPaGetTimebaseFrequency() uint32

func KernelPaGetTimebaseFrequency() uint32 { return sceKernelPaGetTimebaseFrequency() }

//go:linkname sceKernelPaGetTraceBufferStatus sceKernelPaGetTraceBufferStatus
func sceKernelPaGetTraceBufferStatus() uint32

func KernelPaGetTraceBufferStatus() uint32 { return sceKernelPaGetTraceBufferStatus() }

//go:linkname sceKernelPaGetWritePointer sceKernelPaGetWritePointer
func sceKernelPaGetWritePointer() uint32

func KernelPaGetWritePointer() uint32 { return sceKernelPaGetWritePointer() }

//go:linkname sceKernelPaGetTimebaseValue sceKernelPaGetTimebaseValue
func sceKernelPaGetTimebaseValue() uint64

func KernelPaGetTimebaseValue() uint64 { return sceKernelPaGetTimebaseValue() }

//go:linkname _sceKernelPaAddArmTraceByKey _sceKernelPaAddArmTraceByKey
func _sceKernelPaAddArmTraceByKey(key int32, param *KernelPaArmTraceParam) int32

func KernelPaAddArmTraceByKeyRaw(key int32, param *KernelPaArmTraceParam) int32 {
	return _sceKernelPaAddArmTraceByKey(key, param)
}

//go:linkname _sceKernelPaAddCounterTraceByKey _sceKernelPaAddCounterTraceByKey
func _sceKernelPaAddCounterTraceByKey(key int32, param *KernelPaCounterTraceParam) int32

func KernelPaAddCounterTraceByKeyRaw(key int32, param *KernelPaCounterTraceParam) int32 {
	return _sceKernelPaAddCounterTraceByKey(key, param)
}

//go:linkname _sceKernelPaAddGpuTraceByKey _sceKernelPaAddGpuTraceByKey
func _sceKernelPaAddGpuTraceByKey(key int32, param *KernelPaGpuTraceParam) int32

func KernelPaAddGpuTraceByKeyRaw(key int32, param *KernelPaGpuTraceParam) int32 {
	return _sceKernelPaAddGpuTraceByKey(key, param)
}

//go:linkname _sceKernelPaGetGpuSampledData _sceKernelPaGetGpuSampledData
func _sceKernelPaGetGpuSampledData(data *KernelPaGpuSampledData) int32

func KernelPaGetGpuSampledDataRaw(data *KernelPaGpuSampledData) int32 {
	return _sceKernelPaGetGpuSampledData(data)
}

//go:linkname _sceKernelPaSetupTraceBufferByKey _sceKernelPaSetupTraceBufferByKey
func _sceKernelPaSetupTraceBufferByKey(key int32, param *KernelPaTraceBufferParam) int32

func KernelPaSetupTraceBufferByKeyRaw(key int32, param *KernelPaTraceBufferParam) int32 {
	return _sceKernelPaSetupTraceBufferByKey(key, param)
}

//go:linkname sceKernelPaInsertBookmark sceKernelPaInsertBookmark
func sceKernelPaInsertBookmark(fifo uint32, channel uint32, data uint32) int32

func KernelPaInsertBookmark(fifo uint32, channel uint32, data uint32) int32 {
	return sceKernelPaInsertBookmark(fifo, channel, data)
}

//go:linkname sceKernelPaRegister sceKernelPaRegister
func sceKernelPaRegister() int32

func KernelPaRegister() int32 { return sceKernelPaRegister() }

//go:linkname sceKernelPaRemoveArmTraceByKey sceKernelPaRemoveArmTraceByKey
func sceKernelPaRemoveArmTraceByKey(key int32) int32

func KernelPaRemoveArmTraceByKey(key int32) int32 { return sceKernelPaRemoveArmTraceByKey(key) }

//go:linkname sceKernelPaRemoveCounterTraceByKey sceKernelPaRemoveCounterTraceByKey
func sceKernelPaRemoveCounterTraceByKey(key int32) int32

func KernelPaRemoveCounterTraceByKey(key int32) int32 { return sceKernelPaRemoveCounterTraceByKey(key) }

//go:linkname sceKernelPaRemoveGpuTraceByKey sceKernelPaRemoveGpuTraceByKey
func sceKernelPaRemoveGpuTraceByKey(key int32) int32

func KernelPaRemoveGpuTraceByKey(key int32) int32 { return sceKernelPaRemoveGpuTraceByKey(key) }

//go:linkname sceKernelPaSetBookmarkChannelEnableByKey sceKernelPaSetBookmarkChannelEnableByKey
func sceKernelPaSetBookmarkChannelEnableByKey(key int32, fifo uint32, mask uint32) int32

func KernelPaSetBookmarkChannelEnableByKey(key int32, fifo uint32, mask uint32) int32 {
	return sceKernelPaSetBookmarkChannelEnableByKey(key, fifo, mask)
}

//go:linkname sceKernelPaStartByKey sceKernelPaStartByKey
func sceKernelPaStartByKey(key int32) int32

func KernelPaStartByKey(key int32) int32 { return sceKernelPaStartByKey(key) }

//go:linkname sceKernelPaStopByKey sceKernelPaStopByKey
func sceKernelPaStopByKey(key int32) int32

func KernelPaStopByKey(key int32) int32 { return sceKernelPaStopByKey(key) }

//go:linkname sceKernelPaUnregister sceKernelPaUnregister
func sceKernelPaUnregister(key int32) int32

func KernelPaUnregister(key int32) int32 { return sceKernelPaUnregister(key) }

//go:linkname sceKernelPerfArmPmonClose sceKernelPerfArmPmonClose
func sceKernelPerfArmPmonClose() int32

func KernelPerfArmPmonClose() int32 { return sceKernelPerfArmPmonClose() }

//go:linkname sceKernelPerfArmPmonOpen sceKernelPerfArmPmonOpen
func sceKernelPerfArmPmonOpen() int32

func KernelPerfArmPmonOpen() int32 { return sceKernelPerfArmPmonOpen() }

//go:linkname sceKernelPerfArmPmonReset sceKernelPerfArmPmonReset
func sceKernelPerfArmPmonReset(threadId common.UID) int32

func KernelPerfArmPmonReset(threadId common.UID) int32 { return sceKernelPerfArmPmonReset(threadId) }

//go:linkname sceKernelPerfArmPmonSelectEvent sceKernelPerfArmPmonSelectEvent
func sceKernelPerfArmPmonSelectEvent(threadId common.UID, counter uint32, eventCode uint8) int32

func KernelPerfArmPmonSelectEvent(threadId common.UID, counter uint32, eventCode uint8) int32 {
	return sceKernelPerfArmPmonSelectEvent(threadId, counter, eventCode)
}

//go:linkname sceKernelPerfArmPmonSetCounterValue sceKernelPerfArmPmonSetCounterValue
func sceKernelPerfArmPmonSetCounterValue(threadId common.UID, counter uint32, value uint32) int32

func KernelPerfArmPmonSetCounterValue(threadId common.UID, counter uint32, value uint32) int32 {
	return sceKernelPerfArmPmonSetCounterValue(threadId, counter, value)
}

//go:linkname sceKernelPerfArmPmonStart sceKernelPerfArmPmonStart
func sceKernelPerfArmPmonStart(threadId common.UID) int32

func KernelPerfArmPmonStart(threadId common.UID) int32 { return sceKernelPerfArmPmonStart(threadId) }

//go:linkname sceKernelPerfArmPmonStop sceKernelPerfArmPmonStop
func sceKernelPerfArmPmonStop(threadId common.UID) int32

func KernelPerfArmPmonStop(threadId common.UID) int32 { return sceKernelPerfArmPmonStop(threadId) }
