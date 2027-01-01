//go:build vita

// Generated from psp2/io/devctl.h, psp2/io/dirent.h, psp2/io/fcntl.h, psp2/io/stat.h, psp2common/kernel/iofilemgr.h.
package io

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	ORdonly    ModeType = 1
	OWronly    ModeType = 2
	ORdwr      ModeType = 3
	ONblock    ModeType = 4
	ODiropen   ModeType = 8
	ORdlock    ModeType = 0x10
	OWrlock    ModeType = 0x20
	OAppend    ModeType = 0x100
	OCreat     ModeType = 0x200
	OTrunc     ModeType = 0x400
	OExcl      ModeType = 0x800
	OScan      ModeType = 0x1000
	ORcom      ModeType = 0x2000
	ONobuf     ModeType = 0x4000
	ONowait    ModeType = 0x8000
	OFdexcl    ModeType = 0x1000000
	OPwlock    ModeType = 0x2000000
	OFgamedata ModeType = 0x40000000
)

const (
	SeekCur SeekMode = 1
)

const (
	DevTypeNull    DevType = 0
	DevTypeChar    DevType = 1
	DevTypeBlock   DevType = 4
	DevTypeFs      DevType = 0x10
	DevTypeAlias   DevType = 0x20
	DevTypeMountpt DevType = 0x40
)

const (
	SIxusr AccessMode = 0x40
	SIwusr AccessMode = 0x80
	SIrusr AccessMode = 0x100
	SIrwxu AccessMode = 0x1c0
	SIxgrp AccessMode = 0
	SIwgrp AccessMode = 0
	SIrgrp AccessMode = 0
	SIrwxg AccessMode = 0
	SIxsys AccessMode = 1
	SIwsys AccessMode = 2
	SIrsys AccessMode = 4
	SIrwxs AccessMode = 7
	SIxoth AccessMode = 1
	SIwoth AccessMode = 2
	SIroth AccessMode = 4
	SIrwxo AccessMode = 7
	SIsvtx AccessMode = 0
	SIsgid AccessMode = 0
	SIsuid AccessMode = 0
	SIfdir AccessMode = 0x1000
	SIfreg AccessMode = 0x2000
	SIflnk AccessMode = 0x4000
	SIfmt  AccessMode = 0xf000
)

const (
	SoIxoth FileMode = 1
	SoIwoth FileMode = 2
	SoIroth FileMode = 4
	SoIflnk FileMode = 8
	SoIfdir FileMode = 0x10
	SoIfreg FileMode = 0x20
	SoIfmt  FileMode = 0x38
)

const (
	CstMode int32 = 1
	CstSize int32 = 4
	CstCt   int32 = 8
	CstAt   int32 = 0x10
	CstMt   int32 = 0x20
)

// ModeType matches SceIoMode from psp2common/kernel/iofilemgr.h.
type ModeType uint32

// SeekMode matches SceIoSeekMode from psp2common/kernel/iofilemgr.h.
type SeekMode uint8

// DevType matches SceIoDevType from psp2common/kernel/iofilemgr.h.
type DevType uint8

// AccessMode matches SceIoAccessMode from psp2common/kernel/iofilemgr.h.
type AccessMode uint16

// FileMode matches SceIoFileMode from psp2common/kernel/iofilemgr.h.
type FileMode uint8

// SceIoChstatOpt matches sceIoChstatOpt from psp2/io/fcntl.h.
type SceIoChstatOpt struct {
	Reserved [2]uint32
}

// SceIoDopenOpt matches sceIoDopenOpt from psp2/io/fcntl.h.
type SceIoDopenOpt struct {
	Reserved [2]uint32
}

// SceIoGetstatOpt matches sceIoGetstatOpt from psp2/io/fcntl.h.
type SceIoGetstatOpt struct {
	Reserved [2]uint32
}

// SceIoMkdirOpt matches sceIoMkdirOpt from psp2/io/fcntl.h.
type SceIoMkdirOpt struct {
	Reserved [2]uint32
}

// SceIoOpenOpt matches sceIoOpenOpt from psp2/io/fcntl.h.
type SceIoOpenOpt struct {
	Reserved [2]uint32
}

// SceIoRemoveOpt matches sceIoRemoveOpt from psp2/io/fcntl.h.
type SceIoRemoveOpt struct {
	Reserved [2]uint32
}

// SceIoRenameOpt matches sceIoRenameOpt from psp2/io/fcntl.h.
type SceIoRenameOpt struct {
	Reserved [4]uint32
}

// SceIoRmdirOpt matches sceIoRmdirOpt from psp2/io/fcntl.h.
type SceIoRmdirOpt struct {
	Reserved [2]uint32
}

// SceIoSyncOpt matches sceIoSyncOpt from psp2/io/fcntl.h.
type SceIoSyncOpt struct {
	Reserved [2]uint32
}

//go:linkname sceIoDevctlAsync sceIoDevctlAsync
func sceIoDevctlAsync(dev *byte, cmd uint32, indata unsafe.Pointer, inlen int32, outdata unsafe.Pointer, outlen int32) int32

func DevctlAsync(dev *byte, cmd uint32, indata unsafe.Pointer, inlen int32, outdata unsafe.Pointer, outlen int32) int32 {
	return sceIoDevctlAsync(dev, cmd, indata, inlen, outdata, outlen)
}

//go:linkname sceIoDopenAsync sceIoDopenAsync
func sceIoDopenAsync(dirname *byte, param unsafe.Pointer) common.UID

func DopenAsync(dirname *byte, param unsafe.Pointer) common.UID {
	return sceIoDopenAsync(dirname, param)
}

//go:linkname sceIoDreadAsync sceIoDreadAsync
func sceIoDreadAsync(fd common.UID, dir *Dirent, param unsafe.Pointer) common.UID

func DreadAsync(fd common.UID, dir *Dirent, param unsafe.Pointer) common.UID {
	return sceIoDreadAsync(fd, dir, param)
}

//go:linkname sceIoDcloseAsync sceIoDcloseAsync
func sceIoDcloseAsync(fd common.UID, param unsafe.Pointer) common.UID

func DcloseAsync(fd common.UID, param unsafe.Pointer) common.UID { return sceIoDcloseAsync(fd, param) }

//go:linkname sceIoOpenAsync sceIoOpenAsync
func sceIoOpenAsync(file *byte, flags int32, mode common.Mode, param unsafe.Pointer) common.UID

func OpenAsync(file *byte, flags int32, mode common.Mode, param unsafe.Pointer) common.UID {
	return sceIoOpenAsync(file, flags, mode, param)
}

//go:linkname sceIoCloseAsync sceIoCloseAsync
func sceIoCloseAsync(fd common.UID, param unsafe.Pointer) common.UID

func CloseAsync(fd common.UID, param unsafe.Pointer) common.UID { return sceIoCloseAsync(fd, param) }

//go:linkname sceIoReadAsync sceIoReadAsync
func sceIoReadAsync(fd common.UID, data unsafe.Pointer, size common.Size, param unsafe.Pointer) common.UID

func ReadAsync(fd common.UID, data unsafe.Pointer, size common.Size, param unsafe.Pointer) common.UID {
	return sceIoReadAsync(fd, data, size, param)
}

//go:linkname sceIoWriteAsync sceIoWriteAsync
func sceIoWriteAsync(fd common.UID, data unsafe.Pointer, size common.Size, param unsafe.Pointer) common.UID

func WriteAsync(fd common.UID, data unsafe.Pointer, size common.Size, param unsafe.Pointer) common.UID {
	return sceIoWriteAsync(fd, data, size, param)
}

//go:linkname sceIoComplete sceIoComplete
func sceIoComplete(uid common.UID) int32

func Complete(uid common.UID) int32 { return sceIoComplete(uid) }
