//go:build vita

// Generated from psp2/psmdrm.h.
package psmdrm

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/rtc"
)

// GetActInfoOpt matches ScePsmDrmGetActInfoOpt from psp2/psmdrm.h.
type GetActInfoOpt struct {
	ActStartTime *rtc.Tick
	ActExpTime   *rtc.Tick
	Reserved     [2]uint32
}

// GetRifInfoOpt matches ScePsmDrmGetRifInfoOpt from psp2/psmdrm.h.
type GetRifInfoOpt struct {
	LicStartTime *rtc.Tick
	LicExpTime   *rtc.Tick
	Reserved     [2]uint32
}

//go:linkname scePsmDrmGetRifKey scePsmDrmGetRifKey
func scePsmDrmGetRifKey(licenseBuf *PsmDrmLicense, keydata *PsmDrmKeySet, versionFlag *int32, expTime *PsmDrmExpireTime) int32

func GetRifKey(licenseBuf *PsmDrmLicense, keydata *PsmDrmKeySet, versionFlag *int32, expTime *PsmDrmExpireTime) int32 {
	return scePsmDrmGetRifKey(licenseBuf, keydata, versionFlag, expTime)
}

//go:linkname scePsmDrmGetActInfo scePsmDrmGetActInfo
func scePsmDrmGetActInfo(actType *uint32, versionFlag *uint32, accountID *uint64, opt *GetActInfoOpt) int32

func GetActInfo(actType *uint32, versionFlag *uint32, accountID *uint64, opt *GetActInfoOpt) int32 {
	return scePsmDrmGetActInfo(actType, versionFlag, accountID, opt)
}

//go:linkname scePsmDrmGetRifInfo scePsmDrmGetRifInfo
func scePsmDrmGetRifInfo(license *PsmDrmLicense, contentID *byte, accountID *uint64, opt *GetRifInfoOpt) int32

func GetRifInfo(license *PsmDrmLicense, contentID *byte, accountID *uint64, opt *GetRifInfoOpt) int32 {
	return scePsmDrmGetRifInfo(license, contentID, accountID, opt)
}

//go:linkname scePsmDrmGetRifName scePsmDrmGetRifName
func scePsmDrmGetRifName(rifName *byte) int32

func GetRifName(rifName *byte) int32 { return scePsmDrmGetRifName(rifName) }

//go:linkname scePsmDrmGetRifNameForInstall scePsmDrmGetRifNameForInstall
func scePsmDrmGetRifNameForInstall(rifName *byte, license *PsmDrmLicense) int32

func GetRifNameForInstall(rifName *byte, license *PsmDrmLicense) int32 {
	return scePsmDrmGetRifNameForInstall(rifName, license)
}

//go:linkname scePsmDrmRemoveActData scePsmDrmRemoveActData
func scePsmDrmRemoveActData(accountID *uint64) int32

func RemoveActData(accountID *uint64) int32 { return scePsmDrmRemoveActData(accountID) }
