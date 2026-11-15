//go:build vita

package io

import _ "unsafe"

// Stat matches SceIoStat from psp2common/kernel/iofilemgr.h.
type Stat struct {
	Mode    Mode
	Attr    uint32
	Size    Offset
	CTime   DateTime
	ATime   DateTime
	MTime   DateTime
	Private [6]uint32
}

const (
	ModeUserExecute   Mode = 000100
	ModeUserWrite     Mode = 000200
	ModeUserRead      Mode = 000400
	ModeUserAll            = ModeUserExecute | ModeUserWrite | ModeUserRead
	ModeGroupExecute  Mode = 0
	ModeGroupWrite    Mode = 0
	ModeGroupRead     Mode = 0
	ModeGroupAll      Mode = 0
	ModeSystemExecute Mode = 000001
	ModeSystemWrite   Mode = 000002
	ModeSystemRead    Mode = 000004
	ModeSystemAll          = ModeSystemExecute | ModeSystemWrite | ModeSystemRead
	ModeOtherExecute  Mode = ModeSystemExecute
	ModeOtherWrite    Mode = ModeSystemWrite
	ModeOtherRead     Mode = ModeSystemRead
	ModeOtherAll      Mode = ModeSystemAll
	ModeSticky        Mode = 0
	ModeSetGID        Mode = 0
	ModeSetUID        Mode = 0
	ModeDirectory     Mode = 0010000
	ModeRegularFile   Mode = 0020000
	ModeSymbolicLink  Mode = 0040000
	ModeTypeMask      Mode = 0170000
)

const (
	AttrSymbolicLink uint32 = 0x0008
	AttrDirectory    uint32 = 0x0010
	AttrRegularFile  uint32 = 0x0020
	AttrTypeMask     uint32 = 0x0038
)

const (
	ChangeMode  uint32 = 0x0001
	ChangeSize  uint32 = 0x0004
	ChangeCTime uint32 = 0x0008
	ChangeATime uint32 = 0x0010
	ChangeMTime uint32 = 0x0020
)

func IsDirectory(mode Mode) bool    { return mode&ModeTypeMask == ModeDirectory }
func IsRegularFile(mode Mode) bool  { return mode&ModeTypeMask == ModeRegularFile }
func IsSymbolicLink(mode Mode) bool { return mode&ModeTypeMask == ModeSymbolicLink }

//go:linkname rawMkdir _sceIoMkdir
//go:noescape
func rawMkdir(path *byte, mode Mode, options *MkdirOpt) int32

//go:linkname rawRmdir _sceIoRmdir
//go:noescape
func rawRmdir(path *byte, options *RmdirOpt) int32

//go:linkname rawGetstat _sceIoGetstat
//go:noescape
func rawGetstat(path *byte, stat *Stat, options *GetstatOpt) int32

//go:linkname rawGetstatByFd _sceIoGetstatByFd
//go:noescape
func rawGetstatByFd(fd UID, stat *Stat) int32

//go:linkname rawChstat _sceIoChstat
//go:noescape
func rawChstat(path *byte, stat *Stat, bits uint32, options *ChstatOpt) int32

//go:linkname sceIoChstatByFd _sceIoChstatByFd
//go:noescape
func sceIoChstatByFd(fd UID, stat *Stat, bits uint32) int32

func Mkdir(path *byte, mode Mode) int32 {
	options := MkdirOpt{}
	return rawMkdir(path, mode, &options)
}
func Rmdir(path *byte) int32 {
	options := RmdirOpt{}
	return rawRmdir(path, &options)
}
func Getstat(path *byte, stat *Stat) int32 {
	options := GetstatOpt{}
	return rawGetstat(path, stat, &options)
}
func GetstatByFd(fd UID, stat *Stat) int32 { return rawGetstatByFd(fd, stat) }
func Chstat(path *byte, stat *Stat, bits uint32) int32 {
	options := ChstatOpt{}
	return rawChstat(path, stat, bits, &options)
}
func ChstatByFd(fd UID, stat *Stat, bits uint32) int32 { return sceIoChstatByFd(fd, stat, bits) }
