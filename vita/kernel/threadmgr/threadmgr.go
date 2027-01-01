//go:build vita

// Generated from psp2/kernel/threadmgr.h.
package threadmgr

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// ScekernelgetthreadinfoOpt matches _sceKernelGetThreadInfo_opt from psp2/kernel/threadmgr.h.
type ScekernelgetthreadinfoOpt struct {
	InfoSize common.Size
	Unused   uint32
}

// ScekernelgetmutexinfoOpt matches _sceKernelGetMutexInfo_opt from psp2/kernel/threadmgr.h.
type ScekernelgetmutexinfoOpt struct {
	InfoSize common.Size
	Unused   uint32
}

// ScekernelcreatelwmutexOpt matches sceKernelCreateLwMutex_opt from psp2/kernel/threadmgr.h.
type ScekernelcreatelwmutexOpt struct {
	InitCount int32
	OptParam  *LwMutexOptParam
	Unused    [2]uint32
}

// SceKernelRegisterThreadEventHandlerOpt matches sceKernelRegisterThreadEventHandlerOpt from psp2/kernel/threadmgr.h.
type SceKernelRegisterThreadEventHandlerOpt struct {
	Handler ThreadEventHandler
	Common  unsafe.Pointer
	Unused  [2]uint32
}

// ScekernelcreatethreadforuserOpt matches sceKernelCreateThreadForUser_opt from psp2/kernel/threadmgr.h.
type ScekernelcreatethreadforuserOpt struct {
	Size            common.Size
	StackSize       common.Size
	Attr            uint32
	CPUAffinityMask int32
	OptParam        *ThreadOptParam
	CallerAddress   uintptr
}

//go:linkname __sceKernelCreateLwMutex __sceKernelCreateLwMutex
func __sceKernelCreateLwMutex(work *LwMutexWork, name *byte, attr uint32, opt *ScekernelcreatelwmutexOpt) int32

func CreateLwMutexRaw(work *LwMutexWork, name *byte, attr uint32, opt *ScekernelcreatelwmutexOpt) int32 {
	return __sceKernelCreateLwMutex(work, name, attr, opt)
}

//go:linkname _sceKernelGetMutexInfo _sceKernelGetMutexInfo
func _sceKernelGetMutexInfo(mutexID common.UID, info *MutexInfo, opt *ScekernelgetmutexinfoOpt) int32

func GetMutexInfoRaw(mutexID common.UID, info *MutexInfo, opt *ScekernelgetmutexinfoOpt) int32 {
	return _sceKernelGetMutexInfo(mutexID, info, opt)
}

//go:linkname _sceKernelGetThreadInfo _sceKernelGetThreadInfo
func _sceKernelGetThreadInfo(threadID common.UID, info *ThreadInfo, opt *ScekernelgetthreadinfoOpt) int32

func GetThreadInfoRaw(threadID common.UID, info *ThreadInfo, opt *ScekernelgetthreadinfoOpt) int32 {
	return _sceKernelGetThreadInfo(threadID, info, opt)
}

//go:linkname _sceKernelRegisterThreadEventHandler _sceKernelRegisterThreadEventHandler
func _sceKernelRegisterThreadEventHandler(name *byte, threadID common.UID, mask uint32, opt *SceKernelRegisterThreadEventHandlerOpt) common.UID

func RegisterThreadEventHandlerRaw(name *byte, threadID common.UID, mask uint32, opt *SceKernelRegisterThreadEventHandlerOpt) common.UID {
	return _sceKernelRegisterThreadEventHandler(name, threadID, mask, opt)
}

//go:linkname sceKernelCreateThreadForUser sceKernelCreateThreadForUser
func sceKernelCreateThreadForUser(name *byte, entry ThreadEntry, initPriority int32, opt *ScekernelcreatethreadforuserOpt) common.UID

func CreateThreadForUser(name *byte, entry ThreadEntry, initPriority int32, opt *ScekernelcreatethreadforuserOpt) common.UID {
	return sceKernelCreateThreadForUser(name, entry, initPriority, opt)
}
