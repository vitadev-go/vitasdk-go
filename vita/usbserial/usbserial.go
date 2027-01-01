//go:build vita

// Generated from psp2/usbserial.h.
package usbserial

import (
	"unsafe"
)

//go:linkname sceUsbSerialStart sceUsbSerialStart
func sceUsbSerialStart() int32

func Start() int32 { return sceUsbSerialStart() }

//go:linkname sceUsbSerialSetup sceUsbSerialSetup
func sceUsbSerialSetup(unk int32) int32

func Setup(unk int32) int32 { return sceUsbSerialSetup(unk) }

//go:linkname sceUsbSerialClose sceUsbSerialClose
func sceUsbSerialClose() int32

func Close() int32 { return sceUsbSerialClose() }

//go:linkname sceUsbSerialStatus sceUsbSerialStatus
func sceUsbSerialStatus() int32

func Status() int32 { return sceUsbSerialStatus() }

//go:linkname sceUsbSerialGetRecvBufferSize sceUsbSerialGetRecvBufferSize
func sceUsbSerialGetRecvBufferSize() uint32

func GetRecvBufferSize() uint32 { return sceUsbSerialGetRecvBufferSize() }

//go:linkname sceUsbSerialSend sceUsbSerialSend
func sceUsbSerialSend(buffer unsafe.Pointer, len uint32, unk1 int32, unk2 int32) uint32

func Send(buffer unsafe.Pointer, len uint32, unk1 int32, unk2 int32) uint32 {
	return sceUsbSerialSend(buffer, len, unk1, unk2)
}

//go:linkname sceUsbSerialRecv sceUsbSerialRecv
func sceUsbSerialRecv(buffer unsafe.Pointer, maxLen uint32, unk1 int32, unk2 int32) uint32

func Recv(buffer unsafe.Pointer, maxLen uint32, unk1 int32, unk2 int32) uint32 {
	return sceUsbSerialRecv(buffer, maxLen, unk1, unk2)
}
