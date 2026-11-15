//go:build vita

package io

import (
	"unsafe"
)

//go:linkname rawDevctl _sceIoDevctl
//go:noescape
func rawDevctl(device *byte, command int32, inData unsafe.Pointer, options *DevctlOpt) int32

//go:linkname rawIoctl _sceIoIoctl
//go:noescape
func rawIoctl(fd UID, command int32, inData unsafe.Pointer, options *DevctlOpt) int32

//go:linkname rawIoctlAsync _sceIoIoctlAsync
func rawIoctlAsync(fd UID, command int32, inData unsafe.Pointer, options *DevctlOpt) int32

func Devctl(device *byte, command uint32, inData unsafe.Pointer, inLen int32, outData unsafe.Pointer, outLen int32) int32 {
	options := DevctlOpt{ArgLen: Size(inLen), Buffer: outData, BufferLen: Size(outLen)}
	return rawDevctl(device, int32(command), inData, &options)
}
func Ioctl(fd UID, command uint32, inData unsafe.Pointer, inLen int32, outData unsafe.Pointer, outLen int32) int32 {
	options := DevctlOpt{ArgLen: Size(inLen), Buffer: outData, BufferLen: Size(outLen)}
	return rawIoctl(fd, int32(command), inData, &options)
}
func IoctlAsync(fd UID, command uint32, inData unsafe.Pointer, inLen int32, outData unsafe.Pointer, outLen int32) int32 {
	options := DevctlOpt{ArgLen: Size(inLen), Buffer: outData, BufferLen: Size(outLen)}
	return rawIoctlAsync(fd, int32(command), inData, &options)
}
