//go:build vita

// Generated from psp2/kernel/processmgr.h.
package processmgr

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
	"github.com/vitadev-go/vitasdk-go/vita/kernel/threadmgr"
)

// LibkernelAddresses matches SceLibkernelAddresses from psp2/kernel/processmgr.h.
type LibkernelAddresses struct {
	Size                      common.Size
	SceKernelExitThread       unsafe.Pointer
	SceKernelExitDeleteThread unsafe.Pointer
	SceKernelExitCallback     unsafe.Pointer
	CoredumpHandler           threadmgr.ThreadEntry
	ProcessTime               *common.KernelSysClock
	Pmuserenr                 *uint32
}

//go:linkname sceKernelExitProcess sceKernelExitProcess
func sceKernelExitProcess(res int32) int32

func ExitProcess(res int32) int32 { return sceKernelExitProcess(res) }

//go:linkname sceKernelPowerTick sceKernelPowerTick
func sceKernelPowerTick(type_ PowerTickType) int32

func PowerTick(type_ PowerTickType) int32 { return sceKernelPowerTick(type_) }

//go:linkname sceKernelPowerLock sceKernelPowerLock
func sceKernelPowerLock(type_ PowerTickType) int32

func PowerLock(type_ PowerTickType) int32 { return sceKernelPowerLock(type_) }

//go:linkname sceKernelPowerUnlock sceKernelPowerUnlock
func sceKernelPowerUnlock(type_ PowerTickType) int32

func PowerUnlock(type_ PowerTickType) int32 { return sceKernelPowerUnlock(type_) }

//go:linkname sceKernelGetProcessTime sceKernelGetProcessTime
func sceKernelGetProcessTime(pSysClock *common.KernelSysClock) int32

func GetProcessTime(pSysClock *common.KernelSysClock) int32 {
	return sceKernelGetProcessTime(pSysClock)
}

//go:linkname sceKernelGetProcessTimeLow sceKernelGetProcessTimeLow
func sceKernelGetProcessTimeLow() uint32

func GetProcessTimeLow() uint32 { return sceKernelGetProcessTimeLow() }

//go:linkname sceKernelGetProcessTimeWide sceKernelGetProcessTimeWide
func sceKernelGetProcessTimeWide() uint64

func GetProcessTimeWide() uint64 { return sceKernelGetProcessTimeWide() }

//go:linkname sceKernelGetCurrentProcess sceKernelGetCurrentProcess
func sceKernelGetCurrentProcess() common.UID

func GetCurrentProcess() common.UID { return sceKernelGetCurrentProcess() }

//go:linkname sceKernelGetRemoteProcessTime sceKernelGetRemoteProcessTime
func sceKernelGetRemoteProcessTime(processId common.UID, pClock *common.KernelSysClock) int32

func GetRemoteProcessTime(processId common.UID, pClock *common.KernelSysClock) int32 {
	return sceKernelGetRemoteProcessTime(processId, pClock)
}

//go:linkname sceKernelGetStderr sceKernelGetStderr
func sceKernelGetStderr() common.UID

func GetStderr() common.UID { return sceKernelGetStderr() }

//go:linkname sceKernelGetStdin sceKernelGetStdin
func sceKernelGetStdin() common.UID

func GetStdin() common.UID { return sceKernelGetStdin() }

//go:linkname sceKernelGetStdout sceKernelGetStdout
func sceKernelGetStdout() common.UID

func GetStdout() common.UID { return sceKernelGetStdout() }

//go:linkname sceKernelGetProcessParam sceKernelGetProcessParam
func sceKernelGetProcessParam() unsafe.Pointer

func GetProcessParam() unsafe.Pointer { return sceKernelGetProcessParam() }

//go:linkname sceKernelLibcClock sceKernelLibcClock
func sceKernelLibcClock() Clock

func LibcClock() Clock { return sceKernelLibcClock() }

//go:linkname sceKernelLibcTime sceKernelLibcTime
func sceKernelLibcTime(tloc *Time) Time

func LibcTime(tloc *Time) Time { return sceKernelLibcTime(tloc) }

//go:linkname sceKernelLibcGettimeofday sceKernelLibcGettimeofday
func sceKernelLibcGettimeofday(tv *Timeval, tz *Timezone) int32

func LibcGettimeofday(tv *Timeval, tz *Timezone) int32 { return sceKernelLibcGettimeofday(tv, tz) }

//go:linkname _sceKernelExitProcessForUser _sceKernelExitProcessForUser
func _sceKernelExitProcessForUser(exitStatus int32) int32

func ExitProcessForUserRaw(exitStatus int32) int32 { return _sceKernelExitProcessForUser(exitStatus) }

//go:linkname _sceKernelRegisterLibkernelAddresses _sceKernelRegisterLibkernelAddresses
func _sceKernelRegisterLibkernelAddresses(addresses *LibkernelAddresses) int32

func RegisterLibkernelAddressesRaw(addresses *LibkernelAddresses) int32 {
	return _sceKernelRegisterLibkernelAddresses(addresses)
}

//go:linkname sceKernelGetProcessTimeCore sceKernelGetProcessTimeCore
func sceKernelGetProcessTimeCore(time *common.KernelSysClock) int32

func GetProcessTimeCore(time *common.KernelSysClock) int32 { return sceKernelGetProcessTimeCore(time) }

//go:linkname sceKernelGetProcessTimeLowCore sceKernelGetProcessTimeLowCore
func sceKernelGetProcessTimeLowCore() uint32

func GetProcessTimeLowCore() uint32 { return sceKernelGetProcessTimeLowCore() }

//go:linkname sceKernelGetProcessTimeWideCore sceKernelGetProcessTimeWideCore
func sceKernelGetProcessTimeWideCore() common.KernelSysClock

func GetProcessTimeWideCore() common.KernelSysClock { return sceKernelGetProcessTimeWideCore() }

//go:linkname sceKernelIsCDialogAvailable sceKernelIsCDialogAvailable
func sceKernelIsCDialogAvailable() int32

func IsCDialogAvailable() int32 { return sceKernelIsCDialogAvailable() }

//go:linkname sceKernelIsGameBudget sceKernelIsGameBudget
func sceKernelIsGameBudget() int32

func IsGameBudget() int32 { return sceKernelIsGameBudget() }

//go:linkname sceKernelRegisterProcessTerminationCallback sceKernelRegisterProcessTerminationCallback
func sceKernelRegisterProcessTerminationCallback(pid common.PID, callbackID common.UID) int32

func RegisterProcessTerminationCallback(pid common.PID, callbackID common.UID) int32 {
	return sceKernelRegisterProcessTerminationCallback(pid, callbackID)
}

//go:linkname sceKernelUnregisterProcessTerminationCallback sceKernelUnregisterProcessTerminationCallback
func sceKernelUnregisterProcessTerminationCallback(pid common.PID, callbackID common.UID) int32

func UnregisterProcessTerminationCallback(pid common.PID, callbackID common.UID) int32 {
	return sceKernelUnregisterProcessTerminationCallback(pid, callbackID)
}
