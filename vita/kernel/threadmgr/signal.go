//go:build vita

// Generated from psp2/kernel/threadmgr/signal.h.
package threadmgr

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

//go:linkname sceKernelWaitSignal sceKernelWaitSignal
func sceKernelWaitSignal(unk0 uint32, delay uint32, timeout *uint32) int32

func WaitSignal(unk0 uint32, delay uint32, timeout *uint32) int32 {
	return sceKernelWaitSignal(unk0, delay, timeout)
}

//go:linkname sceKernelSendSignal sceKernelSendSignal
func sceKernelSendSignal(thid common.UID) int32

func SendSignal(thid common.UID) int32 { return sceKernelSendSignal(thid) }
