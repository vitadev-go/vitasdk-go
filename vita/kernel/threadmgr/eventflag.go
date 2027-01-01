//go:build vita

// Generated from psp2/kernel/threadmgr/eventflag.h.
package threadmgr

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

//go:linkname sceKernelCreateEventFlag sceKernelCreateEventFlag
func sceKernelCreateEventFlag(name *byte, attr int32, bits int32, opt *EventFlagOptParam) common.UID

func CreateEventFlag(name *byte, attr int32, bits int32, opt *EventFlagOptParam) common.UID {
	return sceKernelCreateEventFlag(name, attr, bits, opt)
}

//go:linkname sceKernelSetEventFlag sceKernelSetEventFlag
func sceKernelSetEventFlag(evid common.UID, bits uint32) int32

func SetEventFlag(evid common.UID, bits uint32) int32 { return sceKernelSetEventFlag(evid, bits) }

//go:linkname sceKernelClearEventFlag sceKernelClearEventFlag
func sceKernelClearEventFlag(evid common.UID, bits uint32) int32

func ClearEventFlag(evid common.UID, bits uint32) int32 { return sceKernelClearEventFlag(evid, bits) }

//go:linkname sceKernelPollEventFlag sceKernelPollEventFlag
func sceKernelPollEventFlag(evid int32, bits uint32, wait uint32, outBits *uint32) int32

func PollEventFlag(evid int32, bits uint32, wait uint32, outBits *uint32) int32 {
	return sceKernelPollEventFlag(evid, bits, wait, outBits)
}

//go:linkname sceKernelWaitEventFlag sceKernelWaitEventFlag
func sceKernelWaitEventFlag(evid int32, bits uint32, wait uint32, outBits *uint32, timeout *uint32) int32

func WaitEventFlag(evid int32, bits uint32, wait uint32, outBits *uint32, timeout *uint32) int32 {
	return sceKernelWaitEventFlag(evid, bits, wait, outBits, timeout)
}

//go:linkname sceKernelWaitEventFlagCB sceKernelWaitEventFlagCB
func sceKernelWaitEventFlagCB(evid int32, bits uint32, wait uint32, outBits *uint32, timeout *uint32) int32

func WaitEventFlagCB(evid int32, bits uint32, wait uint32, outBits *uint32, timeout *uint32) int32 {
	return sceKernelWaitEventFlagCB(evid, bits, wait, outBits, timeout)
}

//go:linkname sceKernelDeleteEventFlag sceKernelDeleteEventFlag
func sceKernelDeleteEventFlag(evid int32) int32

func DeleteEventFlag(evid int32) int32 { return sceKernelDeleteEventFlag(evid) }

//go:linkname sceKernelGetEventFlagInfo sceKernelGetEventFlagInfo
func sceKernelGetEventFlagInfo(event common.UID, info *EventFlagInfo) int32

func GetEventFlagInfo(event common.UID, info *EventFlagInfo) int32 {
	return sceKernelGetEventFlagInfo(event, info)
}
