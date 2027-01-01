//go:build vita

// Generated from psp2common/kernel/msif.h.
package common

// MsInfo matches SceMsInfo from psp2common/kernel/msif.h.
type MsInfo struct {
	Unk0x00    int32
	Unk0x04    int32
	Nbytes     uint64
	Nbytes2    uint64
	SectorSize uint32
	Unk0x1c    int32
	FsOffset   uint32
	Unk0x24    uint32
	Unk0x28    uint32
	Unk0x2c    uint32
	ID         [16]uint8
}
