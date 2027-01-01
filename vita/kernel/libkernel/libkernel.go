//go:build vita

// Generated from psp2/kernel/libkernel.h.
package libkernel

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
	"github.com/vitadev-go/vitasdk-go/vita/kernel/backtrace"
	"github.com/vitadev-go/vitasdk-go/vita/kernel/threadmgr"
	"github.com/vitadev-go/vitasdk-go/vita/sblgcauthmgr"
)

//go:linkname sceKernelBacktrace sceKernelBacktrace
func sceKernelBacktrace(threadID common.UID, callFrameBuffer *backtrace.CallFrame, numBytesBuffer common.Size, numFrames *uint32, mode int32) int32

func Backtrace(threadID common.UID, callFrameBuffer *backtrace.CallFrame, numBytesBuffer common.Size, numFrames *uint32, mode int32) int32 {
	return sceKernelBacktrace(threadID, callFrameBuffer, numBytesBuffer, numFrames, mode)
}

//go:linkname sceKernelBacktraceSelf sceKernelBacktraceSelf
func sceKernelBacktraceSelf(callFrameBuffer *backtrace.CallFrame, numBytesBuffer common.Size, numFrames *uint32, mode int32) int32

func BacktraceSelf(callFrameBuffer *backtrace.CallFrame, numBytesBuffer common.Size, numFrames *uint32, mode int32) int32 {
	return sceKernelBacktraceSelf(callFrameBuffer, numBytesBuffer, numFrames, mode)
}

//go:linkname sceKernelCancelTimer sceKernelCancelTimer
func sceKernelCancelTimer(timerID common.UID, numWaitThreads *uint32) int32

func CancelTimer(timerID common.UID, numWaitThreads *uint32) int32 {
	return sceKernelCancelTimer(timerID, numWaitThreads)
}

//go:linkname sceKernelGetTimerBase sceKernelGetTimerBase
func sceKernelGetTimerBase(timerID common.UID, baseTime *common.KernelSysClock) int32

func GetTimerBase(timerID common.UID, baseTime *common.KernelSysClock) int32 {
	return sceKernelGetTimerBase(timerID, baseTime)
}

//go:linkname sceKernelGetTimerEventRemainingTime sceKernelGetTimerEventRemainingTime
func sceKernelGetTimerEventRemainingTime(timerID common.UID, remainingTime *common.KernelSysClock) int32

func GetTimerEventRemainingTime(timerID common.UID, remainingTime *common.KernelSysClock) int32 {
	return sceKernelGetTimerEventRemainingTime(timerID, remainingTime)
}

//go:linkname sceKernelGetTimerInfo sceKernelGetTimerInfo
func sceKernelGetTimerInfo(timerID common.UID, info *threadmgr.TimerInfo) int32

func GetTimerInfo(timerID common.UID, info *threadmgr.TimerInfo) int32 {
	return sceKernelGetTimerInfo(timerID, info)
}

//go:linkname sceKernelGetTimerTime sceKernelGetTimerTime
func sceKernelGetTimerTime(timerID common.UID, timerTime *common.KernelSysClock) int32

func GetTimerTime(timerID common.UID, timerTime *common.KernelSysClock) int32 {
	return sceKernelGetTimerTime(timerID, timerTime)
}

//go:linkname sceKernelPrintBacktrace sceKernelPrintBacktrace
func sceKernelPrintBacktrace(callFrame *backtrace.CallFrame, numFrames uint32) int32

func PrintBacktrace(callFrame *backtrace.CallFrame, numFrames uint32) int32 {
	return sceKernelPrintBacktrace(callFrame, numFrames)
}

//go:linkname sceKernelSetTimerEvent sceKernelSetTimerEvent
func sceKernelSetTimerEvent(timerID common.UID, type_ threadmgr.TimerType, interval *common.KernelSysClock, repeat int32) int32

func SetTimerEvent(timerID common.UID, type_ threadmgr.TimerType, interval *common.KernelSysClock, repeat int32) int32 {
	return sceKernelSetTimerEvent(timerID, type_, interval, repeat)
}

//go:linkname sceKernelSetTimerTime sceKernelSetTimerTime
func sceKernelSetTimerTime(timerID common.UID, timerTime *common.KernelSysClock) int32

func SetTimerTime(timerID common.UID, timerTime *common.KernelSysClock) int32 {
	return sceKernelSetTimerTime(timerID, timerTime)
}

//go:linkname sceSblGcAuthMgrGetMediaIdType01 sceSblGcAuthMgrGetMediaIdType01
func sceSblGcAuthMgrGetMediaIdType01(mediaID *sblgcauthmgr.MediaIdType01) int32

func SblGcAuthMgrGetMediaIdType01(mediaID *sblgcauthmgr.MediaIdType01) int32 {
	return sceSblGcAuthMgrGetMediaIdType01(mediaID)
}

//go:linkname sceSblGcAuthMgrPcactActivation sceSblGcAuthMgrPcactActivation
func sceSblGcAuthMgrPcactActivation(actData *sblgcauthmgr.PcactActivationData, actDataSize common.Size) int32

func SblGcAuthMgrPcactActivation(actData *sblgcauthmgr.PcactActivationData, actDataSize common.Size) int32 {
	return sceSblGcAuthMgrPcactActivation(actData, actDataSize)
}

//go:linkname sceSblGcAuthMgrPcactGetChallenge sceSblGcAuthMgrPcactGetChallenge
func sceSblGcAuthMgrPcactGetChallenge(mode uint32, epassword *uint8, challenge *sblgcauthmgr.PcactChallenge) int32

func SblGcAuthMgrPcactGetChallenge(mode uint32, epassword *uint8, challenge *sblgcauthmgr.PcactChallenge) int32 {
	return sceSblGcAuthMgrPcactGetChallenge(mode, epassword, challenge)
}

//go:linkname sceSblGcAuthMgrPkgVry sceSblGcAuthMgrPkgVry
func sceSblGcAuthMgrPkgVry(hash *uint8, signature *uint8) int32

func SblGcAuthMgrPkgVry(hash *uint8, signature *uint8) int32 {
	return sceSblGcAuthMgrPkgVry(hash, signature)
}

//go:linkname sceKernelWaitEvent sceKernelWaitEvent
func sceKernelWaitEvent(eventID common.UID, waitPattern uint32, resultPattern *uint32, userData *uint64, timeout *uint32) int32

func WaitEvent(eventID common.UID, waitPattern uint32, resultPattern *uint32, userData *uint64, timeout *uint32) int32 {
	return sceKernelWaitEvent(eventID, waitPattern, resultPattern, userData, timeout)
}
