//go:build vita

// Package io provides Go bindings for VitaSDK I/O APIs.
package io

import (
	"unsafe"
)

// DevctlOpt matches SceIoDevctlOpt from psp2/io/fcntl.h.
type DevctlOpt struct {
	ArgLen    Size
	Buffer    unsafe.Pointer
	BufferLen Size
	Reserved  [3]uint32
}

type ChstatOpt struct{ Reserved [2]uint32 }
type DopenOpt struct{ Reserved [2]uint32 }
type GetstatOpt struct{ Reserved [2]uint32 }
type MkdirOpt struct{ Reserved [2]uint32 }
type OpenOpt struct{ Reserved [2]uint32 }
type RemoveOpt struct{ Reserved [2]uint32 }
type RenameOpt struct{ Reserved [4]uint32 }
type RmdirOpt struct{ Reserved [2]uint32 }
type SyncOpt struct{ Reserved [2]uint32 }

const (
	OpenReadOnly    int32 = 0x0001
	OpenWriteOnly   int32 = 0x0002
	OpenReadWrite   int32 = OpenReadOnly | OpenWriteOnly
	OpenNonBlock    int32 = 0x0004
	OpenDir         int32 = 0x0008
	OpenReadLock    int32 = 0x0010
	OpenWriteLock   int32 = 0x0020
	OpenAppend      int32 = 0x0100
	OpenCreate      int32 = 0x0200
	OpenTruncate    int32 = 0x0400
	OpenExclusive   int32 = 0x0800
	OpenScan        int32 = 0x1000
	OpenRemote      int32 = 0x2000
	OpenNoBuffer    int32 = 0x4000
	OpenNoWait      int32 = 0x8000
	OpenExclusiveFD int32 = 0x01000000
	OpenPowerLock   int32 = 0x02000000
	OpenGameData    int32 = 0x40000000
)

const (
	DeviceTypeNull       DeviceType = 0x00
	DeviceTypeCharacter  DeviceType = 0x01
	DeviceTypeBlock      DeviceType = 0x04
	DeviceTypeFileSystem DeviceType = 0x10
	DeviceTypeAlias      DeviceType = 0x20
	DeviceTypeMountPoint DeviceType = 0x40
)

const (
	SeekSet int32 = iota
	SeekCurrent
	SeekEnd
)

//go:linkname rawOpen _sceIoOpen
//go:noescape
func rawOpen(file *byte, flags int32, mode Mode, options *OpenOpt) UID

//go:linkname sceIoClose sceIoClose
func sceIoClose(fd UID) int32

//go:linkname sceIoRead sceIoRead
//go:noescape
func sceIoRead(fd UID, buffer unsafe.Pointer, size Size) SSize

//go:linkname sceIoWrite sceIoWrite
//go:noescape
func sceIoWrite(fd UID, buffer unsafe.Pointer, size Size) SSize

//go:linkname sceIoPread _sceIoPread
//go:noescape
func sceIoPread(fd UID, buffer unsafe.Pointer, size Size, offset Offset) int32

//go:linkname sceIoPwrite _sceIoPwrite
//go:noescape
func sceIoPwrite(fd UID, buffer unsafe.Pointer, size Size, offset Offset) int32

//go:linkname sceIoLseek _sceIoLseek
func sceIoLseek(fd UID, offset Offset, whence int32) Offset

//go:linkname sceIoLseek32 sceIoLseek32
func sceIoLseek32(fd UID, offset int32, whence int32) int32

//go:linkname rawRemove _sceIoRemove
//go:noescape
func rawRemove(path *byte, options *RemoveOpt) int32

//go:linkname rawRename _sceIoRename
//go:noescape
func rawRename(oldPath *byte, newPath *byte, options *RenameOpt) int32

//go:linkname rawSync _sceIoSync
//go:noescape
func rawSync(device *byte, flags uint32, options *SyncOpt) int32

//go:linkname sceIoSyncByFd sceIoSyncByFd
func sceIoSyncByFd(fd UID, flag int32) int32

//go:linkname sceIoCancel sceIoCancel
func sceIoCancel(fd UID) int32

//go:linkname sceIoGetPriority sceIoGetPriority
func sceIoGetPriority(fd UID) int32

//go:linkname sceIoGetProcessDefaultPriority sceIoGetProcessDefaultPriority
func sceIoGetProcessDefaultPriority() int32

//go:linkname sceIoGetThreadDefaultPriority sceIoGetThreadDefaultPriority
func sceIoGetThreadDefaultPriority() int32

//go:linkname sceIoSetPriority sceIoSetPriority
func sceIoSetPriority(fd UID, priority int32) int32

//go:linkname sceIoSetProcessDefaultPriority sceIoSetProcessDefaultPriority
func sceIoSetProcessDefaultPriority(priority int32) int32

//go:linkname sceIoSetThreadDefaultPriority sceIoSetThreadDefaultPriority
func sceIoSetThreadDefaultPriority(priority int32) int32

func Open(path *byte, flags int32, mode Mode) UID {
	options := OpenOpt{}
	return rawOpen(path, flags, mode, &options)
}

func Close(fd UID) int32 { return sceIoClose(fd) }
func Read(fd UID, buffer unsafe.Pointer, size Size) SSize {
	return sceIoRead(fd, buffer, size)
}
func Write(fd UID, buffer unsafe.Pointer, size Size) SSize {
	return sceIoWrite(fd, buffer, size)
}
func Pread(fd UID, buffer unsafe.Pointer, size Size, offset Offset) int32 {
	return sceIoPread(fd, buffer, size, offset)
}
func Pwrite(fd UID, buffer unsafe.Pointer, size Size, offset Offset) int32 {
	return sceIoPwrite(fd, buffer, size, offset)
}
func Lseek(fd UID, offset Offset, whence int32) Offset {
	return sceIoLseek(fd, offset, whence)
}
func Lseek32(fd UID, offset int32, whence int32) int32 {
	return sceIoLseek32(fd, offset, whence)
}
func Remove(path *byte) int32 {
	options := RemoveOpt{}
	return rawRemove(path, &options)
}
func Rename(oldPath, newPath *byte) int32 {
	options := RenameOpt{}
	return rawRename(oldPath, newPath, &options)
}
func Sync(device *byte, flags uint32) int32 {
	options := SyncOpt{}
	return rawSync(device, flags, &options)
}
func SyncByFd(fd UID, flag int32) int32              { return sceIoSyncByFd(fd, flag) }
func Cancel(fd UID) int32                            { return sceIoCancel(fd) }
func GetPriority(fd UID) int32                       { return sceIoGetPriority(fd) }
func GetProcessDefaultPriority() int32               { return sceIoGetProcessDefaultPriority() }
func GetThreadDefaultPriority() int32                { return sceIoGetThreadDefaultPriority() }
func SetPriority(fd UID, priority int32) int32       { return sceIoSetPriority(fd, priority) }
func SetProcessDefaultPriority(priority int32) int32 { return sceIoSetProcessDefaultPriority(priority) }
func SetThreadDefaultPriority(priority int32) int32  { return sceIoSetThreadDefaultPriority(priority) }
