//go:build vita

// Generated from psp2common/sblpostssmgr.h.
package common

import (
	"unsafe"
)

const (
	ProductModeNormal        ProductMode = 0
	ProductModeManufacturing ProductMode = 1
)

const (
	LicenseStatusUninitialized        LicenseStatus = -1
	LicenseStatusActivated            LicenseStatus = 0
	LicenseStatusExpired              LicenseStatus = 1
	LicenseStatusBackupBatteryFailure LicenseStatus = 2
)

// ProductMode matches SceSblProductMode from psp2common/sblpostssmgr.h.
type ProductMode uint8

// LicenseStatus matches SceSblLicenseStatus from psp2common/sblpostssmgr.h.
type LicenseStatus int8

// ActivationKey matches SceSblActivationKey from psp2common/sblpostssmgr.h.
type ActivationKey struct {
	OpenPsid [16]uint8
	VaddHash uint32
}

// SpsfoContext matches SceSblSpsfoContext from psp2common/sblpostssmgr.h.
type SpsfoContext struct {
	MemUID       UID
	MemBlockBase unsafe.Pointer
	FileSize     Size
}

// SpfsoContext matches SceSblSpfsoContext from psp2common/sblpostssmgr.h.
type SpfsoContext = SpsfoContext

// AppKey matches SceSblAppKey from psp2common/sblpostssmgr.h.
type AppKey struct {
	Size Size
	Key  [32]uint8
}

// Utoken matches SceUtoken from psp2common/sblpostssmgr.h.
type Utoken struct {
	EncryptedData [2048]uint8
}

// UtokenSelfAuthInfo matches SceUtokenSelfAuthInfo from psp2common/sblpostssmgr.h.
type UtokenSelfAuthInfo struct {
	ProgramAuthorityID uint64
	Capability         [32]uint8
	Attribute          [32]uint8
	SharedSecret       [16]uint8
}
