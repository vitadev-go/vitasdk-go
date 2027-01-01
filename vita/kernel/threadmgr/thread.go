//go:build vita

// Generated from psp2/kernel/threadmgr/thread.h.
package threadmgr

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// ChangeStackFunc matches SceKernelChangeStackFunc from psp2/kernel/threadmgr/thread.h.
type ChangeStackFunc = unsafe.Pointer

// SystemInfo matches SceKernelSystemInfo from psp2/kernel/threadmgr/thread.h.
type SystemInfo struct {
	Size          common.Size
	ActiveCpuMask uint32
	CpuInfo       [4]struct {
		IdleClock           common.KernelSysClock
		ComesOutOfIdleCount uint32
		ThreadSwitchCount   uint32
	}
}

//go:linkname sceKernelCreateThread sceKernelCreateThread
func sceKernelCreateThread(name *byte, entry ThreadEntry, initPriority int32, stackSize common.Size, attr uint32, cpuAffinityMask int32, option *ThreadOptParam) common.UID

func CreateThread(name *byte, entry ThreadEntry, initPriority int32, stackSize common.Size, attr uint32, cpuAffinityMask int32, option *ThreadOptParam) common.UID {
	return sceKernelCreateThread(name, entry, initPriority, stackSize, attr, cpuAffinityMask, option)
}

//go:linkname sceKernelDeleteThread sceKernelDeleteThread
func sceKernelDeleteThread(thid common.UID) int32

func DeleteThread(thid common.UID) int32 { return sceKernelDeleteThread(thid) }

//go:linkname sceKernelStartThread sceKernelStartThread
func sceKernelStartThread(thid common.UID, arglen common.Size, argp unsafe.Pointer) int32

func StartThread(thid common.UID, arglen common.Size, argp unsafe.Pointer) int32 {
	return sceKernelStartThread(thid, arglen, argp)
}

//go:linkname sceKernelExitThread sceKernelExitThread
func sceKernelExitThread(status int32) int32

func ExitThread(status int32) int32 { return sceKernelExitThread(status) }

//go:linkname sceKernelExitDeleteThread sceKernelExitDeleteThread
func sceKernelExitDeleteThread(status int32) int32

func ExitDeleteThread(status int32) int32 { return sceKernelExitDeleteThread(status) }

//go:linkname sceKernelWaitThreadEnd sceKernelWaitThreadEnd
func sceKernelWaitThreadEnd(thid common.UID, stat *int32, timeout *uint32) int32

func WaitThreadEnd(thid common.UID, stat *int32, timeout *uint32) int32 {
	return sceKernelWaitThreadEnd(thid, stat, timeout)
}

//go:linkname sceKernelWaitThreadEndCB sceKernelWaitThreadEndCB
func sceKernelWaitThreadEndCB(thid common.UID, stat *int32, timeout *uint32) int32

func WaitThreadEndCB(thid common.UID, stat *int32, timeout *uint32) int32 {
	return sceKernelWaitThreadEndCB(thid, stat, timeout)
}

//go:linkname sceKernelDelayThread sceKernelDelayThread
func sceKernelDelayThread(delay uint32) int32

func DelayThread(delay uint32) int32 { return sceKernelDelayThread(delay) }

//go:linkname sceKernelDelayThreadCB sceKernelDelayThreadCB
func sceKernelDelayThreadCB(delay uint32) int32

func DelayThreadCB(delay uint32) int32 { return sceKernelDelayThreadCB(delay) }

//go:linkname sceKernelChangeCurrentThreadAttr sceKernelChangeCurrentThreadAttr
func sceKernelChangeCurrentThreadAttr(clearAttr uint32, setAttr uint32) int32

func ChangeCurrentThreadAttr(clearAttr uint32, setAttr uint32) int32 {
	return sceKernelChangeCurrentThreadAttr(clearAttr, setAttr)
}

//go:linkname sceKernelChangeThreadPriority sceKernelChangeThreadPriority
func sceKernelChangeThreadPriority(thid common.UID, priority int32) int32

func ChangeThreadPriority(thid common.UID, priority int32) int32 {
	return sceKernelChangeThreadPriority(thid, priority)
}

//go:linkname sceKernelGetThreadCurrentPriority sceKernelGetThreadCurrentPriority
func sceKernelGetThreadCurrentPriority() int32

func GetThreadCurrentPriority() int32 { return sceKernelGetThreadCurrentPriority() }

//go:linkname sceKernelGetThreadExitStatus sceKernelGetThreadExitStatus
func sceKernelGetThreadExitStatus(thid common.UID, status *int32) int32

func GetThreadExitStatus(thid common.UID, status *int32) int32 {
	return sceKernelGetThreadExitStatus(thid, status)
}

//go:linkname sceKernelCheckThreadStack sceKernelCheckThreadStack
func sceKernelCheckThreadStack() int32

func CheckThreadStack() int32 { return sceKernelCheckThreadStack() }

//go:linkname sceKernelGetThreadStackFreeSize sceKernelGetThreadStackFreeSize
func sceKernelGetThreadStackFreeSize(thid common.UID) int32

func GetThreadStackFreeSize(thid common.UID) int32 { return sceKernelGetThreadStackFreeSize(thid) }

//go:linkname sceKernelCallWithChangeStack sceKernelCallWithChangeStack
func sceKernelCallWithChangeStack(base unsafe.Pointer, size common.Size, func_ ChangeStackFunc, arg int32) int32

func CallWithChangeStack(base unsafe.Pointer, size common.Size, func_ ChangeStackFunc, arg int32) int32 {
	return sceKernelCallWithChangeStack(base, size, func_, arg)
}

//go:linkname sceKernelGetThreadInfo sceKernelGetThreadInfo
func sceKernelGetThreadInfo(thid common.UID, info *ThreadInfo) int32

func GetThreadInfo(thid common.UID, info *ThreadInfo) int32 {
	return sceKernelGetThreadInfo(thid, info)
}

//go:linkname sceKernelGetThreadRunStatus sceKernelGetThreadRunStatus
func sceKernelGetThreadRunStatus(thid common.UID, status *ThreadRunStatus) int32

func GetThreadRunStatus(thid common.UID, status *ThreadRunStatus) int32 {
	return sceKernelGetThreadRunStatus(thid, status)
}

//go:linkname sceKernelGetThreadCpuAffinityMask sceKernelGetThreadCpuAffinityMask
func sceKernelGetThreadCpuAffinityMask(thid common.UID) int32

func GetThreadCpuAffinityMask(thid common.UID) int32 { return sceKernelGetThreadCpuAffinityMask(thid) }

//go:linkname sceKernelChangeThreadCpuAffinityMask sceKernelChangeThreadCpuAffinityMask
func sceKernelChangeThreadCpuAffinityMask(thid common.UID, mask int32) int32

func ChangeThreadCpuAffinityMask(thid common.UID, mask int32) int32 {
	return sceKernelChangeThreadCpuAffinityMask(thid, mask)
}

//go:linkname sceKernelGetThreadId sceKernelGetThreadId
func sceKernelGetThreadId() int32

func GetThreadId() int32 { return sceKernelGetThreadId() }

//go:linkname sceKernelGetProcessId sceKernelGetProcessId
func sceKernelGetProcessId() common.UID

func GetProcessId() common.UID { return sceKernelGetProcessId() }

//go:linkname sceKernelRegisterThreadEventHandler sceKernelRegisterThreadEventHandler
func sceKernelRegisterThreadEventHandler(name *byte, thid common.UID, eventMask int32, handler ThreadEventHandler, common unsafe.Pointer) common.UID

func RegisterThreadEventHandler(name *byte, thid common.UID, eventMask int32, handler ThreadEventHandler, common unsafe.Pointer) common.UID {
	return sceKernelRegisterThreadEventHandler(name, thid, eventMask, handler, common)
}

//go:linkname sceKernelUnregisterThreadEventHandler sceKernelUnregisterThreadEventHandler
func sceKernelUnregisterThreadEventHandler(id common.UID) common.UID

func UnregisterThreadEventHandler(id common.UID) common.UID {
	return sceKernelUnregisterThreadEventHandler(id)
}

//go:linkname sceKernelGetSystemInfo sceKernelGetSystemInfo
func sceKernelGetSystemInfo(info *SystemInfo) int32

func GetSystemInfo(info *SystemInfo) int32 { return sceKernelGetSystemInfo(info) }

//go:linkname sceKernelGetThreadmgrUIDClass sceKernelGetThreadmgrUIDClass
func sceKernelGetThreadmgrUIDClass(uid common.UID) IdListType

func GetThreadmgrUIDClass(uid common.UID) IdListType { return sceKernelGetThreadmgrUIDClass(uid) }

//go:linkname sceKernelGetThreadTLSAddr sceKernelGetThreadTLSAddr
func sceKernelGetThreadTLSAddr(thid common.UID, key int32) unsafe.Pointer

func GetThreadTLSAddr(thid common.UID, key int32) unsafe.Pointer {
	return sceKernelGetThreadTLSAddr(thid, key)
}

//go:linkname sceKernelGetTLSAddr sceKernelGetTLSAddr
func sceKernelGetTLSAddr(key int32) unsafe.Pointer

func GetTLSAddr(key int32) unsafe.Pointer { return sceKernelGetTLSAddr(key) }

//go:linkname sceKernelGetSystemTimeWide sceKernelGetSystemTimeWide
func sceKernelGetSystemTimeWide() int64

func GetSystemTimeWide() int64 { return sceKernelGetSystemTimeWide() }
