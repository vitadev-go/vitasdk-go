//go:build vita

// Generated from psp2/kernel/backtrace.h.
package backtrace

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// Args matches SceBacktraceArgs from psp2/kernel/backtrace.h.
type Args struct {
	NumFrames *uint32
	Mode      int32
	Reserved  [2]uint32
}

//go:linkname _sceKernelBacktrace _sceKernelBacktrace
func _sceKernelBacktrace(threadID common.UID, callFrameBuffer *CallFrame, numBytesBuffer common.Size, args *Args) int32

func BacktraceRaw(threadID common.UID, callFrameBuffer *CallFrame, numBytesBuffer common.Size, args *Args) int32 {
	return _sceKernelBacktrace(threadID, callFrameBuffer, numBytesBuffer, args)
}
