//go:build vita

// Generated from psp2common/npdrm.h.
package psmdrm

import (
	"github.com/vitadev-go/vitasdk-go/vita/rtc"
)

// PsmDrmKeySet matches ScePsmDrmKeySet from psp2common/npdrm.h.
type PsmDrmKeySet struct {
	HMACKey   [32]uint8
	Key       [16]uint8
	Signature [464]uint8
}

// PsmDrmExpireTime matches ScePsmDrmExpireTime from psp2common/npdrm.h.
type PsmDrmExpireTime struct {
	StartDate *rtc.Tick
	EndDate   *rtc.Tick
	Pad       [2]int32
}

// ActivationData matches SceNpDrmActivationData from psp2common/npdrm.h.
type ActivationData struct {
	ActType           int16
	VersionFlag       int16
	Version           int32
	AccountID         uint64
	PrimaryKeyTable   [128][16]uint8
	Unk1              [64]uint8
	Openpsid          [16]uint8
	Unk2              [16]uint8
	Unk3              [16]uint8
	SecondaryKeyTable [101][16]uint8
	RSASignature      [256]uint8
	UnkSigmature      [64]uint8
	ECDSASignature    [40]uint8
}

// License matches SceNpDrmLicense from psp2common/npdrm.h.
type License struct {
	Version            int16
	VersionFlags       int16
	LicenseType        int16
	LicenseFlags       int16
	AccountID          uint64
	ContentID          [48]byte
	KeyTable           [16]byte
	Key1               [16]byte
	StartTime          rtc.Tick
	ExpirationTime     rtc.Tick
	ECDSASignature     [40]byte
	Flags              int64
	Key2               [16]byte
	Unk0xb0            [16]byte
	OpenPsid           [16]byte
	Unk0xd0            [16]byte
	Cmd56HandshakePart [20]byte
	DebugUpgradable    int32
	Unk0xf8            int32
	SkuFlag            int32
	RSASignature       [256]byte
}

// PsmDrmLicense matches ScePsmDrmLicense from psp2common/npdrm.h.
type PsmDrmLicense struct {
	Magic              [8]byte
	Unk1               uint32
	Unk2               uint32
	AccountID          uint64
	Unk3               uint32
	Unk4               uint32
	StartTime          rtc.Tick
	ExpirationTime     rtc.Tick
	ActivationChecksum [32]uint8
	ContentID          [48]byte
	Unk5               [128]uint8
	Keyset             PsmDrmKeySet
	RSASignature       [256]uint8
}
