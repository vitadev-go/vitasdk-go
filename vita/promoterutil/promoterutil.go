//go:build vita

// Generated from psp2/promoterutil.h.
package promoterutil

import (
	_ "unsafe"
)

const (
	PkgTypeVita ItyPackageType = 1
	PkgTypePSP  ItyPackageType = 1
	PkgTypePSM  ItyPackageType = 3
)

// ItyPackageType matches ScePromoterUtilityPackageType from psp2/promoterutil.h.
type ItyPackageType uint8

// ItyLAUpdate matches ScePromoterUtilityLAUpdate from psp2/promoterutil.h.
type ItyLAUpdate struct {
	Titleid [12]byte
	Path    [128]byte
}

// ItyImportParams matches ScePromoterUtilityImportParams from psp2/promoterutil.h.
type ItyImportParams struct {
	Path      [128]byte
	Titleid   [12]byte
	Type      ItyPackageType
	Attribute uint32
	Reserved  [28]byte
}

//go:linkname scePromoterUtilityInit scePromoterUtilityInit
func scePromoterUtilityInit() int32

func ItyInit() int32 { return scePromoterUtilityInit() }

//go:linkname scePromoterUtilityExit scePromoterUtilityExit
func scePromoterUtilityExit() int32

func ItyExit() int32 { return scePromoterUtilityExit() }

//go:linkname scePromoterUtilityDeletePkg scePromoterUtilityDeletePkg
func scePromoterUtilityDeletePkg(titleid *byte) int32

func ItyDeletePkg(titleid *byte) int32 { return scePromoterUtilityDeletePkg(titleid) }

//go:linkname scePromoterUtilityUpdateLiveArea scePromoterUtilityUpdateLiveArea
func scePromoterUtilityUpdateLiveArea(args *ItyLAUpdate) int32

func ItyUpdateLiveArea(args *ItyLAUpdate) int32 { return scePromoterUtilityUpdateLiveArea(args) }

//go:linkname scePromoterUtilityPromoteImport scePromoterUtilityPromoteImport
func scePromoterUtilityPromoteImport(params *ItyImportParams) int32

func ItyPromoteImport(params *ItyImportParams) int32 { return scePromoterUtilityPromoteImport(params) }

//go:linkname scePromoterUtilityPromotePkg scePromoterUtilityPromotePkg
func scePromoterUtilityPromotePkg(path *byte, sync int32) int32

func ItyPromotePkg(path *byte, sync int32) int32 { return scePromoterUtilityPromotePkg(path, sync) }

//go:linkname scePromoterUtilityPromotePkgWithRif scePromoterUtilityPromotePkgWithRif
func scePromoterUtilityPromotePkgWithRif(path *byte, sync int32) int32

func ItyPromotePkgWithRif(path *byte, sync int32) int32 {
	return scePromoterUtilityPromotePkgWithRif(path, sync)
}

//go:linkname scePromoterUtilityGetState scePromoterUtilityGetState
func scePromoterUtilityGetState(state *int32) int32

func ItyGetState(state *int32) int32 { return scePromoterUtilityGetState(state) }

//go:linkname scePromoterUtilityGetResult scePromoterUtilityGetResult
func scePromoterUtilityGetResult(res *int32) int32

func ItyGetResult(res *int32) int32 { return scePromoterUtilityGetResult(res) }

//go:linkname scePromoterUtilityCheckExist scePromoterUtilityCheckExist
func scePromoterUtilityCheckExist(titleid *byte, res *int32) int32

func ItyCheckExist(titleid *byte, res *int32) int32 {
	return scePromoterUtilityCheckExist(titleid, res)
}
