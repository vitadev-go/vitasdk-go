//go:build vita

// Generated from psp2/razor_hud.h.
package razor_hud

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	RazorGPULiveMetricsGroupPbufferUsage RazorGpuLiveMetricsGroup = 0
	RazorGPULiveMetricsGroupOverview1    RazorGpuLiveMetricsGroup = 1
	RazorGPULiveMetricsGroupOverview2    RazorGpuLiveMetricsGroup = 2
	RazorGPULiveMetricsGroupOverview3    RazorGpuLiveMetricsGroup = 3
	RazorGPULiveMetricsGroupNum          RazorGpuLiveMetricsGroup = 4
)

const (
	RazorLiveTraceMetricEntryTypeJob             RazorLiveTraceMetricEntryType = 0
	RazorLiveTraceMetricEntryTypeParameterBuffer RazorLiveTraceMetricEntryType = 1
	RazorLiveTraceMetricEntryTypeFrame           RazorLiveTraceMetricEntryType = 2
)

const (
	RazorLiveTraceMetricJobTypeFirmware  RazorLiveTraceMetricJobType = 0
	RazorLiveTraceMetricJobTypeVertex1   RazorLiveTraceMetricJobType = 1
	RazorLiveTraceMetricJobTypeFragment1 RazorLiveTraceMetricJobType = 2
	RazorLiveTraceMetricJobTypeVertex2   RazorLiveTraceMetricJobType = 3
	RazorLiveTraceMetricJobTypeFragment2 RazorLiveTraceMetricJobType = 4
	RazorLiveTraceMetricJobTypeVertex3   RazorLiveTraceMetricJobType = 5
	RazorLiveTraceMetricJobTypeFragment3 RazorLiveTraceMetricJobType = 6
	RazorLiveTraceMetricJobTypeVertex0   RazorLiveTraceMetricJobType = 7
	RazorLiveTraceMetricJobTypeFragment0 RazorLiveTraceMetricJobType = 8
)

// RazorGpuLiveMetricsGroup matches SceRazorGpuLiveMetricsGroup from psp2/razor_hud.h.
type RazorGpuLiveMetricsGroup uint8

// RazorLiveTraceMetricEntryType matches SceRazorLiveTraceMetricEntryType from psp2/razor_hud.h.
type RazorLiveTraceMetricEntryType uint8

// RazorLiveTraceMetricJobType matches SceRazorLiveTraceMetricJobType from psp2/razor_hud.h.
type RazorLiveTraceMetricJobType uint8

// RazorGpuLiveResultInfo matches SceRazorGpuLiveResultInfo from psp2/razor_hud.h.
type RazorGpuLiveResultInfo struct {
	ResultData    unsafe.Pointer
	EntryCount    common.Size
	OverflowCount common.Size
	BufferSize    common.Size
	StartTime     uint64
	EndTime       uint64
	MetricGroup   uint32
	Reserved      int32
}

// RazorGpuLiveEntryHeader matches SceRazorGpuLiveEntryHeader from psp2/razor_hud.h.
type RazorGpuLiveEntryHeader struct {
	EntrySize uint16
	EntryType uint16
	Reserved  int32
}

// RazorGpuLiveEntryJobVertexValues1 matches SceRazorGpuLiveEntryJobVertexValues1 from psp2/razor_hud.h.
type RazorGpuLiveEntryJobVertexValues1 struct {
	UsseVertexProcessingPercent float32
}

// RazorGpuLiveEntryJobFragmentValues1 matches SceRazorGpuLiveEntryJobFragmentValues1 from psp2/razor_hud.h.
type RazorGpuLiveEntryJobFragmentValues1 struct {
	UsseFragmentProcessingPercent       float32
	UsseDependentTextureReadsPercent    float32
	UsseNonDependentTextureReadsPercent float32
}

// RazorGpuLiveEntryJobVertexValues2 matches SceRazorGpuLiveEntryJobVertexValues2 from psp2/razor_hud.h.
type RazorGpuLiveEntryJobVertexValues2 struct {
	VdmPrimitivesInputNum  uint32
	MtePrimitivesOutputNum uint32
	VdmVerticesInputNum    uint32
	MteVerticesOutputNum   uint32
}

// RazorGpuLiveEntryJobFragmentValues2 matches SceRazorGpuLiveEntryJobFragmentValues2 from psp2/razor_hud.h.
type RazorGpuLiveEntryJobFragmentValues2 struct {
	RasterizedPixelsBeforeHsrNum uint32
	RasterizedOutputPixelsNum    uint32
	RasterizedOutputSamplesNum   uint32
}

// RazorGpuLiveEntryJobVertexValues3 matches SceRazorGpuLiveEntryJobVertexValues3 from psp2/razor_hud.h.
type RazorGpuLiveEntryJobVertexValues3 struct {
	TilingAcceleratedMemWrites uint32
}

// RazorGpuLiveEntryJobFragmentValues3 matches SceRazorGpuLiveEntryJobFragmentValues3 from psp2/razor_hud.h.
type RazorGpuLiveEntryJobFragmentValues3 struct {
	IspParameterFetchesMemReads uint32
}

// RazorGpuLiveEntryJobGeneric matches SceRazorGpuLiveEntryJobGeneric from psp2/razor_hud.h.
type RazorGpuLiveEntryJobGeneric struct {
	Reserved [8]int32
}

// RazorGpuLiveEntryJobValues matches union SceRazorGpuLiveEntryJobValues from psp2/razor_hud.h.
type RazorGpuLiveEntryJobValues [8]uint32

// RazorGpuLiveEntryJob matches SceRazorGpuLiveEntryJob from psp2/razor_hud.h.
type RazorGpuLiveEntryJob struct {
	Header      RazorGpuLiveEntryHeader
	StartTime   uint64
	EndTime     uint64
	Type        uint8
	Core        int8
	SceneIndex  uint16
	FrameNumber uint32
	JobValues   RazorGpuLiveEntryJobValues
	ProcessID   uint32
	Unk         int32
}

// RazorGpuLiveEntryParameterBuffer matches SceRazorGpuLiveEntryParameterBuffer from psp2/razor_hud.h.
type RazorGpuLiveEntryParameterBuffer struct {
	Header             RazorGpuLiveEntryHeader
	PeakUsageTimestamp uint64
	PeakUsageValue     uint32
	PartialRender      uint8
	VertexJobPaused    uint8
	Reserved           uint16
}

// RazorGpuLiveEntryFrame matches SceRazorGpuLiveEntryFrame from psp2/razor_hud.h.
type RazorGpuLiveEntryFrame struct {
	Header                  RazorGpuLiveEntryHeader
	StartTime               uint64
	Duration                uint32
	FrameNumber             uint32
	GPUActivityDurationTime uint32
	Reserved                int32
}

//go:linkname sceRazorGpuLiveSetMetricsGroup sceRazorGpuLiveSetMetricsGroup
func sceRazorGpuLiveSetMetricsGroup(metrics uint32) int32

func RazorGpuLiveSetMetricsGroup(metrics uint32) int32 {
	return sceRazorGpuLiveSetMetricsGroup(metrics)
}

//go:linkname sceRazorGpuLiveSetBuffer sceRazorGpuLiveSetBuffer
func sceRazorGpuLiveSetBuffer(buffer unsafe.Pointer, bufSize common.Size, results *RazorGpuLiveResultInfo) int32

func RazorGpuLiveSetBuffer(buffer unsafe.Pointer, bufSize common.Size, results *RazorGpuLiveResultInfo) int32 {
	return sceRazorGpuLiveSetBuffer(buffer, bufSize, results)
}

//go:linkname sceRazorGpuLiveStart sceRazorGpuLiveStart
func sceRazorGpuLiveStart() int32

func RazorGpuLiveStart() int32 { return sceRazorGpuLiveStart() }

//go:linkname sceRazorGpuLiveStop sceRazorGpuLiveStop
func sceRazorGpuLiveStop() int32

func RazorGpuLiveStop() int32 { return sceRazorGpuLiveStop() }
