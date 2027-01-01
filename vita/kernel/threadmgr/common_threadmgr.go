//go:build vita

// Generated from psp2common/kernel/threadmgr.h.
package threadmgr

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	TmidThread             IdListType = 1
	TmidSemaphore          IdListType = 2
	TmidEventflag          IdListType = 3
	TmidMbox               IdListType = 4
	TmidVpl                IdListType = 5
	TmidFpl                IdListType = 6
	TmidMpipe              IdListType = 7
	TmidCallback           IdListType = 8
	TmidThreadeventhandler IdListType = 9
	TmidAlarm              IdListType = 10
	TmidVtimer             IdListType = 11
	TmidSleepthread        IdListType = 0x40
	TmidDelaythread        IdListType = 0x41
	TmidSuspendthread      IdListType = 0x42
	TmidDormantthread      IdListType = 0x43
)

const (
	ThreadRunning   ThreadStatus = 1
	ThreadReady     ThreadStatus = 2
	ThreadStandby   ThreadStatus = 4
	ThreadWaiting   ThreadStatus = 8
	ThreadSuspend   ThreadStatus = 8
	ThreadDormant   ThreadStatus = 0x10
	ThreadStopped   ThreadStatus = 0x10
	ThreadDeleted   ThreadStatus = 0x20
	ThreadKilled    ThreadStatus = 0x20
	ThreadDead      ThreadStatus = 0x40
	ThreadStagnant  ThreadStatus = 0x80
	ThreadSuspended ThreadStatus = 0x100
)

const (
	ThreadEventTypeStart ThreadEventType = 4
	ThreadEventTypeExit  ThreadEventType = 8
)

const (
	TimerTypeSetEvent   TimerType = 0
	TimerTypePulseEvent TimerType = 1
)

const (
	AttrThreadFIFO WaitableAttribute = 0
	AttrThreadPrio WaitableAttribute = 0x2000
	AttrOpenable   WaitableAttribute = 0x80
)

const (
	EventThreadFIFO   EventFlagAttributes = 0
	EventThreadPrio   EventFlagAttributes = 0x2000
	EventWaitsingle   EventFlagAttributes = 0
	EventWaitmultiple EventFlagAttributes = 0x1000
	EventOpenable     EventFlagAttributes = 0x80
)

const (
	EventWaitand      EventFlagWaitTypes = 0
	EventWaitor       EventFlagWaitTypes = 1
	EventWaitclear    EventFlagWaitTypes = 2
	EventWaitclearPat EventFlagWaitTypes = 4
)

const (
	MutexAttrRecursive MutexAttribute = 2
	MutexAttrCeiling   MutexAttribute = 4
)

// IdListType matches SceKernelIdListType from psp2common/kernel/threadmgr.h.
type IdListType uint8

// ThreadStatus matches SceThreadStatus from psp2common/kernel/threadmgr.h.
type ThreadStatus uint16

// ThreadEventType matches SceKernelThreadEventType from psp2common/kernel/threadmgr.h.
type ThreadEventType uint8

// TimerType matches SceKernelTimerType from psp2common/kernel/threadmgr.h.
type TimerType uint8

// TimerInfo matches SceKernelTimerInfo from psp2common/kernel/threadmgr.h.
type TimerInfo struct {
	Size           common.Size
	TimerID        common.UID
	Name           [32]byte
	Attr           uint32
	Active         int32
	BaseTime       common.KernelSysClock
	CurrentTime    common.KernelSysClock
	Schedule       common.KernelSysClock
	Interval       common.KernelSysClock
	Type           TimerType
	Repeat         int32
	NumWaitThreads uint32
	Reserved       [1]int32
}

// ThreadRunStatus matches SceKernelThreadRunStatus from psp2common/kernel/threadmgr.h.
type ThreadRunStatus struct {
	Size    common.Size
	CpuInfo [4]struct {
		ProcessId common.PID
		ThreadId  common.UID
		Priority  int32
	}
}

// ThreadEntry matches SceKernelThreadEntry from psp2common/kernel/threadmgr.h.
type ThreadEntry = unsafe.Pointer

// ThreadEventHandler matches SceKernelThreadEventHandler from psp2common/kernel/threadmgr.h.
type ThreadEventHandler = unsafe.Pointer

// ThreadOptParam matches SceKernelThreadOptParam from psp2common/kernel/threadmgr.h.
type ThreadOptParam struct {
	Size          common.Size
	Attr          uint32
	KStackMemType uint32
	UStackMemType uint32
	UTLSMemType   uint32
	UStackMemid   uint32
	Data0x18      uint32
}

// ThreadInfo matches SceKernelThreadInfo from psp2common/kernel/threadmgr.h.
type ThreadInfo struct {
	Size                   common.Size
	ProcessId              common.UID
	Name                   [32]byte
	Attr                   uint32
	Status                 uint32
	Entry                  ThreadEntry
	Stack                  unsafe.Pointer
	StackSize              int32
	InitPriority           int32
	CurrentPriority        int32
	InitCpuAffinityMask    int32
	CurrentCpuAffinityMask int32
	CurrentCpuId           int32
	LastExecutedCpuId      int32
	WaitType               uint32
	WaitId                 common.UID
	ExitStatus             int32
	RunClocks              common.KernelSysClock
	IntrPreemptCount       uint32
	ThreadPreemptCount     uint32
	ThreadReleaseCount     uint32
	ChangeCpuCount         int32
	FNotifyCallback        int32
	Reserved               int32
}

// CallbackFunction matches SceKernelCallbackFunction from psp2common/kernel/threadmgr.h.
type CallbackFunction = unsafe.Pointer

// CallbackInfo matches SceKernelCallbackInfo from psp2common/kernel/threadmgr.h.
type CallbackInfo struct {
	Size        common.Size
	CallbackId  common.UID
	Name        [32]byte
	ThreadId    common.UID
	Callback    CallbackFunction
	Common      unsafe.Pointer
	NotifyCount int32
	NotifyArg   int32
}

// SemaOptParam matches SceKernelSemaOptParam from psp2common/kernel/threadmgr.h.
type SemaOptParam struct {
	Size common.Size
}

// SemaInfo matches SceKernelSemaInfo from psp2common/kernel/threadmgr.h.
type SemaInfo struct {
	Size           common.Size
	SemaId         common.UID
	Name           [32]byte
	Attr           uint32
	InitCount      int32
	CurrentCount   int32
	MaxCount       int32
	NumWaitThreads int32
}

// WaitableAttribute matches SceKernelWaitableAttribute from psp2common/kernel/threadmgr.h.
type WaitableAttribute uint16

// EventFlagAttributes matches SceEventFlagAttributes from psp2common/kernel/threadmgr.h.
type EventFlagAttributes uint16

// EventFlagOptParam matches SceKernelEventFlagOptParam from psp2common/kernel/threadmgr.h.
type EventFlagOptParam struct {
	Size common.Size
}

// EventFlagInfo matches SceKernelEventFlagInfo from psp2common/kernel/threadmgr.h.
type EventFlagInfo struct {
	Size           common.Size
	EvfId          common.UID
	Name           [32]byte
	Attr           uint32
	InitPattern    uint32
	CurrentPattern uint32
	NumWaitThreads int32
}

// EventFlagWaitTypes matches SceEventFlagWaitTypes from psp2common/kernel/threadmgr.h.
type EventFlagWaitTypes uint8

// LwCondWork matches SceKernelLwCondWork from psp2common/kernel/threadmgr.h.
type LwCondWork struct {
	Data [4]int32
}

// LwCondOptParam matches SceKernelLwCondOptParam from psp2common/kernel/threadmgr.h.
type LwCondOptParam struct {
	Size common.Size
}

// LwMutexWork matches SceKernelLwMutexWork from psp2common/kernel/threadmgr.h.
type LwMutexWork struct {
	Data [4]int64
}

// LwMutexOptParam matches SceKernelLwMutexOptParam from psp2common/kernel/threadmgr.h.
type LwMutexOptParam struct {
	Size common.Size
}

// MutexAttribute matches SceKernelMutexAttribute from psp2common/kernel/threadmgr.h.
type MutexAttribute uint8

// MutexOptParam matches SceKernelMutexOptParam from psp2common/kernel/threadmgr.h.
type MutexOptParam struct {
	Size            common.Size
	CeilingPriority int32
}

// MutexInfo matches SceKernelMutexInfo from psp2common/kernel/threadmgr.h.
type MutexInfo struct {
	Size           common.Size
	MutexId        common.UID
	Name           [32]byte
	Attr           uint32
	InitCount      int32
	CurrentCount   int32
	CurrentOwnerId common.UID
	NumWaitThreads int32
}

// CondOptParam matches SceKernelCondOptParam from psp2common/kernel/threadmgr.h.
type CondOptParam struct {
	Size common.Size
}

// CondInfo matches SceKernelCondInfo from psp2common/kernel/threadmgr.h.
type CondInfo struct {
	Size           common.Size
	CondId         common.UID
	Name           [32]byte
	Attr           uint32
	MutexId        common.UID
	NumWaitThreads int32
}
