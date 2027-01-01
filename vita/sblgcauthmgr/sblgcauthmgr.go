//go:build vita

// Generated from psp2/sblgcauthmgr.h.
package sblgcauthmgr

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	PcactMode0 PcactMode = 0
	PcactMode1 PcactMode = 1
	PcactMode2 PcactMode = 2
)

// MediaIdType01 matches SceMediaIdType01 from psp2/sblgcauthmgr.h.
type MediaIdType01 struct {
	Data [32]uint8
}

// GetMediaIdType01Opt matches SceSblGcAuthMgrGetMediaIdType01Opt from psp2/sblgcauthmgr.h.
type GetMediaIdType01Opt struct {
	MediaIDSize common.Size
	Reserved    uint32
}

// PcactMode matches ScePcactMode from psp2/sblgcauthmgr.h.
type PcactMode uint8

// PcactActivationKeyData matches ScePcactActivationKeyData from psp2/sblgcauthmgr.h.
type PcactActivationKeyData struct {
	Magic           uint16
	Mode            PcactMode
	Reserved        [13]uint8
	ProtectedData   [48]uint8
	VerificationTag [16]uint8
}

// PcactActivationData matches ScePcactActivationData from psp2/sblgcauthmgr.h.
type PcactActivationData struct {
	KeyData        PcactActivationKeyData
	ActivationData [4160]uint8
}

// PcactChallenge matches ScePcactChallenge from psp2/sblgcauthmgr.h.
type PcactChallenge struct {
	PacketType        uint8
	Phase             uint8
	Mode              PcactMode
	Reserved          [13]uint8
	ProtectedData     [96]uint8
	AuthenticationTag [16]uint8
}

// PcactGetChallengeOpt matches ScePcactGetChallengeOpt from psp2/sblgcauthmgr.h.
type PcactGetChallengeOpt struct {
	EpasswordSize common.Size
	ChallengeSize common.Size
	Reserved      [2]uint32
}

// PkgVryInfo matches SceSblGcAuthMgrPkgVryInfo from psp2/sblgcauthmgr.h.
type PkgVryInfo struct {
	HashSize common.Size
	SigSize  common.Size
	Reserved uint64
}

//go:linkname _sceSblGcAuthMgrGetMediaIdType01 _sceSblGcAuthMgrGetMediaIdType01
func _sceSblGcAuthMgrGetMediaIdType01(mediaID *MediaIdType01, opt *GetMediaIdType01Opt) int32

func GetMediaIdType01Raw(mediaID *MediaIdType01, opt *GetMediaIdType01Opt) int32 {
	return _sceSblGcAuthMgrGetMediaIdType01(mediaID, opt)
}

//go:linkname _sceSblGcAuthMgrPcactActivation _sceSblGcAuthMgrPcactActivation
func _sceSblGcAuthMgrPcactActivation(activationData *PcactActivationData, activationDataSize common.Size) int32

func PcactActivationRaw(activationData *PcactActivationData, activationDataSize common.Size) int32 {
	return _sceSblGcAuthMgrPcactActivation(activationData, activationDataSize)
}

//go:linkname _sceSblGcAuthMgrPcactGetChallenge _sceSblGcAuthMgrPcactGetChallenge
func _sceSblGcAuthMgrPcactGetChallenge(mode uint32, ePassword *uint8, challenge *PcactChallenge, opt *PcactGetChallengeOpt) int32

func PcactGetChallengeRaw(mode uint32, ePassword *uint8, challenge *PcactChallenge, opt *PcactGetChallengeOpt) int32 {
	return _sceSblGcAuthMgrPcactGetChallenge(mode, ePassword, challenge, opt)
}

//go:linkname _sceSblGcAuthMgrPkgVry _sceSblGcAuthMgrPkgVry
func _sceSblGcAuthMgrPkgVry(hash *uint8, signature *uint8, info *PkgVryInfo) int32

func PkgVryRaw(hash *uint8, signature *uint8, info *PkgVryInfo) int32 {
	return _sceSblGcAuthMgrPkgVry(hash, signature, info)
}
