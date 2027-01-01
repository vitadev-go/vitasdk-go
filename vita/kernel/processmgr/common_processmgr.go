//go:build vita

// Generated from psp2common/kernel/processmgr.h.
package processmgr

const (
	ProcessPrioritySystemHigh      ProcessPrioritySystem = 0x20
	ProcessPrioritySystemDefault   ProcessPrioritySystem = 0x60
	ProcessPrioritySystemLow       ProcessPrioritySystem = 0x9f
	SceKernelProcessPrioritySystem ProcessPrioritySystem = 0xffffffff
)

const (
	ProcessPriorityUserHigh      ProcessPriorityUser = 0x40
	ProcessPriorityUserDefault   ProcessPriorityUser = 0x60
	ProcessPriorityUserLow       ProcessPriorityUser = 0x7f
	SceKernelProcessPriorityUser ProcessPriorityUser = 0xffffffff
)

const (
	PowerTickDefault            PowerTickType = 0
	PowerTickDisableAutoSuspend PowerTickType = 1
	PowerTickDisableOLEDOff     PowerTickType = 4
	PowerTickDisableOLEDDimming PowerTickType = 6
	SceKernelPowerTickDisable   PowerTickType = 0xffffffff
)

// ProcessType matches SceKernelProcessType from psp2common/kernel/processmgr.h.
type ProcessType = uint32

// Clock matches SceKernelClock from psp2common/kernel/processmgr.h.
type Clock = uint64

// Time matches SceKernelTime from psp2common/kernel/processmgr.h.
type Time = uint32

// Timeval matches SceKernelTimeval from psp2common/kernel/processmgr.h.
type Timeval struct {
	Sec  int32
	Usec int32
}

// Timezone matches SceKernelTimezone from psp2common/kernel/processmgr.h.
type Timezone struct {
	Value uint64
}

// ProcessPrioritySystem matches SceKernelProcessPrioritySystem from psp2common/kernel/processmgr.h.
type ProcessPrioritySystem uint32

// ProcessPriorityUser matches SceKernelProcessPriorityUser from psp2common/kernel/processmgr.h.
type ProcessPriorityUser uint32

// PowerTickType matches SceKernelPowerTickType from psp2common/kernel/processmgr.h.
type PowerTickType uint32
