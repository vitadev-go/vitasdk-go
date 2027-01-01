//go:build vita

// Generated from psp2/kernel/threadmgr/msgpipe.h.
package threadmgr

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// MppInfo matches SceKernelMppInfo from psp2/kernel/threadmgr/msgpipe.h.
type MppInfo struct {
	Size                  common.Size
	MppId                 common.UID
	Name                  [32]byte
	Attr                  uint32
	BufSize               int32
	FreeSize              int32
	NumSendWaitThreads    int32
	NumReceiveWaitThreads int32
}

//go:linkname sceKernelCreateMsgPipe sceKernelCreateMsgPipe
func sceKernelCreateMsgPipe(name *byte, type_ int32, attr int32, bufSize uint32, opt unsafe.Pointer) common.UID

func CreateMsgPipe(name *byte, type_ int32, attr int32, bufSize uint32, opt unsafe.Pointer) common.UID {
	return sceKernelCreateMsgPipe(name, type_, attr, bufSize, opt)
}

//go:linkname sceKernelDeleteMsgPipe sceKernelDeleteMsgPipe
func sceKernelDeleteMsgPipe(uid common.UID) int32

func DeleteMsgPipe(uid common.UID) int32 { return sceKernelDeleteMsgPipe(uid) }

//go:linkname sceKernelSendMsgPipe sceKernelSendMsgPipe
func sceKernelSendMsgPipe(uid common.UID, message unsafe.Pointer, size uint32, unk1 int32, unk2 unsafe.Pointer, timeout *uint32) int32

func SendMsgPipe(uid common.UID, message unsafe.Pointer, size uint32, unk1 int32, unk2 unsafe.Pointer, timeout *uint32) int32 {
	return sceKernelSendMsgPipe(uid, message, size, unk1, unk2, timeout)
}

//go:linkname sceKernelSendMsgPipeCB sceKernelSendMsgPipeCB
func sceKernelSendMsgPipeCB(uid common.UID, message unsafe.Pointer, size uint32, unk1 int32, unk2 unsafe.Pointer, timeout *uint32) int32

func SendMsgPipeCB(uid common.UID, message unsafe.Pointer, size uint32, unk1 int32, unk2 unsafe.Pointer, timeout *uint32) int32 {
	return sceKernelSendMsgPipeCB(uid, message, size, unk1, unk2, timeout)
}

//go:linkname sceKernelTrySendMsgPipe sceKernelTrySendMsgPipe
func sceKernelTrySendMsgPipe(uid common.UID, message unsafe.Pointer, size common.Size, unk1 int32, unk2 unsafe.Pointer) int32

func TrySendMsgPipe(uid common.UID, message unsafe.Pointer, size common.Size, unk1 int32, unk2 unsafe.Pointer) int32 {
	return sceKernelTrySendMsgPipe(uid, message, size, unk1, unk2)
}

//go:linkname sceKernelReceiveMsgPipe sceKernelReceiveMsgPipe
func sceKernelReceiveMsgPipe(uid common.UID, message unsafe.Pointer, size common.Size, unk1 int32, unk2 unsafe.Pointer, timeout *uint32) int32

func ReceiveMsgPipe(uid common.UID, message unsafe.Pointer, size common.Size, unk1 int32, unk2 unsafe.Pointer, timeout *uint32) int32 {
	return sceKernelReceiveMsgPipe(uid, message, size, unk1, unk2, timeout)
}

//go:linkname sceKernelReceiveMsgPipeCB sceKernelReceiveMsgPipeCB
func sceKernelReceiveMsgPipeCB(uid common.UID, message unsafe.Pointer, size common.Size, unk1 int32, unk2 unsafe.Pointer, timeout *uint32) int32

func ReceiveMsgPipeCB(uid common.UID, message unsafe.Pointer, size common.Size, unk1 int32, unk2 unsafe.Pointer, timeout *uint32) int32 {
	return sceKernelReceiveMsgPipeCB(uid, message, size, unk1, unk2, timeout)
}

//go:linkname sceKernelTryReceiveMsgPipe sceKernelTryReceiveMsgPipe
func sceKernelTryReceiveMsgPipe(uid common.UID, message unsafe.Pointer, size common.Size, unk1 int32, unk2 unsafe.Pointer) int32

func TryReceiveMsgPipe(uid common.UID, message unsafe.Pointer, size common.Size, unk1 int32, unk2 unsafe.Pointer) int32 {
	return sceKernelTryReceiveMsgPipe(uid, message, size, unk1, unk2)
}

//go:linkname sceKernelCancelMsgPipe sceKernelCancelMsgPipe
func sceKernelCancelMsgPipe(uid common.UID, psend *int32, precv *int32) int32

func CancelMsgPipe(uid common.UID, psend *int32, precv *int32) int32 {
	return sceKernelCancelMsgPipe(uid, psend, precv)
}

//go:linkname sceKernelGetMsgPipeInfo sceKernelGetMsgPipeInfo
func sceKernelGetMsgPipeInfo(uid common.UID, info *MppInfo) int32

func GetMsgPipeInfo(uid common.UID, info *MppInfo) int32 { return sceKernelGetMsgPipeInfo(uid, info) }
