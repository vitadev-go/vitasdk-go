//go:build vita

// Generated from psp2/npdrm.h.
package npdrm

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
	"github.com/vitadev-go/vitasdk-go/vita/psmdrm"
	"github.com/vitadev-go/vitasdk-go/vita/rtc"
)

// CheckActDataOpt matches SceNpDrmCheckActDataOpt from psp2/npdrm.h.
type CheckActDataOpt struct {
	ActStartTime *rtc.Tick
	ActExpTime   *rtc.Tick
	Reserved     [2]uint32
}

// CheckDrmResetOpt matches SceNpDrmCheckDrmResetOpt from psp2/npdrm.h.
type CheckDrmResetOpt struct {
	AccountID     uint64
	Reset         *int32
	InputCopySize common.Size
	Reserved      [2]uint32
}

// GetRifInfoOpt matches SceNpDrmGetRifInfoOpt from psp2/npdrm.h.
type GetRifInfoOpt struct {
	ContentID      *byte
	AccountID      *uint64
	LicenseVersion *uint32
	DRMType        *uint32
	Flags          *uint32
	SkuFlags       *uint32
	LicStartTime   *rtc.Tick
	LicExpTime     *rtc.Tick
	RIFData0x98    *uint64
	Reserved       uint32
}

//go:linkname _sceNpDrmGetRifName _sceNpDrmGetRifName
func _sceNpDrmGetRifName(rifName *byte, aid uint64) int32

func GetRifNameRaw(rifName *byte, aid uint64) int32 { return _sceNpDrmGetRifName(rifName, aid) }

//go:linkname _sceNpDrmGetFixedRifName _sceNpDrmGetFixedRifName
func _sceNpDrmGetFixedRifName(rifName *byte, aid uint64) int32

func GetFixedRifNameRaw(rifName *byte, aid uint64) int32 {
	return _sceNpDrmGetFixedRifName(rifName, aid)
}

//go:linkname _sceNpDrmCheckActData _sceNpDrmCheckActData
func _sceNpDrmCheckActData(actType *int32, versionFlag *int32, accountID *uint64, opt *uint64) int32

func CheckActDataRaw(actType *int32, versionFlag *int32, accountID *uint64, opt *uint64) int32 {
	return _sceNpDrmCheckActData(actType, versionFlag, accountID, opt)
}

//go:linkname _sceNpDrmGetRifNameForInstall _sceNpDrmGetRifNameForInstall
func _sceNpDrmGetRifNameForInstall(rifName *byte, rifData *psmdrm.License, isFixed int32) int32

func GetRifNameForInstallRaw(rifName *byte, rifData *psmdrm.License, isFixed int32) int32 {
	return _sceNpDrmGetRifNameForInstall(rifName, rifData, isFixed)
}

//go:linkname _sceNpDrmCheckDrmReset _sceNpDrmCheckDrmReset
func _sceNpDrmCheckDrmReset(input unsafe.Pointer, inputSize common.Size, opt *CheckDrmResetOpt) int32

func CheckDrmResetRaw(input unsafe.Pointer, inputSize common.Size, opt *CheckDrmResetOpt) int32 {
	return _sceNpDrmCheckDrmReset(input, inputSize, opt)
}

//go:linkname _sceNpDrmGetRifInfo _sceNpDrmGetRifInfo
func _sceNpDrmGetRifInfo(license *psmdrm.License, licenseSize common.Size, checkSign int32, opt *GetRifInfoOpt) int32

func GetRifInfoRaw(license *psmdrm.License, licenseSize common.Size, checkSign int32, opt *GetRifInfoOpt) int32 {
	return _sceNpDrmGetRifInfo(license, licenseSize, checkSign, opt)
}

//go:linkname _sceNpDrmPresetRifProvisionalFlag _sceNpDrmPresetRifProvisionalFlag
func _sceNpDrmPresetRifProvisionalFlag(license *psmdrm.License) int32

func PresetRifProvisionalFlagRaw(license *psmdrm.License) int32 {
	return _sceNpDrmPresetRifProvisionalFlag(license)
}

//go:linkname _sceNpDrmRemoveActData _sceNpDrmRemoveActData
func _sceNpDrmRemoveActData(accountID *uint64) int32

func RemoveActDataRaw(accountID *uint64) int32 { return _sceNpDrmRemoveActData(accountID) }
