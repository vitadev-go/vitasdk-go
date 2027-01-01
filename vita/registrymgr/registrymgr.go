//go:build vita

// Generated from psp2/registrymgr.h.
package registrymgr

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	RegmgrSystemParamIDButtonAssign                SystemParam = 0x229142
	RegmgrSystemParamIDLanguage                    SystemParam = 0x37502
	RegmgrSystemParamIDDateFormat                  SystemParam = 0x88776
	RegmgrSystemParamIDTimeFormat                  SystemParam = 0x668503
	RegmgrSystemParamIDTimeZone                    SystemParam = 0x100591
	RegmgrSystemParamIDSummerTime                  SystemParam = 0x760538
	RegmgrSystemParamIDParentalPasscode            SystemParam = 0x186122
	RegmgrSystemParamIDUsername                    SystemParam = 0x598438
	RegmgrSystemParamIDNPAccountID                 SystemParam = 0x450f32
	RegmgrSystemParamIDTrendmicroService           SystemParam = 0x81649f
	RegmgrSystemParamIDTrendmicroEcTTL             SystemParam = 0x68303
	RegmgrSystemParamIDTrendmicroEcTTLUpdateTime   SystemParam = 0x1b2292
	RegmgrSystemParamIDTrendmicroServiceSubStatus  SystemParam = 0x872621
	RegmgrSystemParamIDNPDebugIngameCommerce2      SystemParam = 0x156489
	RegmgrSystemParamIDNPEnv                       SystemParam = 0x33818
	RegmgrSystemParamIDDevenvGpiSwitch             SystemParam = 0x3cb6a4
	RegmgrSystemParamIDNPDebug                     SystemParam = 0xb73cd
	RegmgrSystemParamIDNPNavOnly                   SystemParam = 0xa0495
	RegmgrSystemParamIDNPAdClockDiff               SystemParam = 0xb6ecd
	RegmgrSystemParamIDNPGeoFiltering              SystemParam = 0xd18e5
	RegmgrSystemParamIDNp2TestPatch                SystemParam = 0x313905
	RegmgrSystemParamIDNp2TppsProxyServer          SystemParam = 0x646a8e
	RegmgrSystemParamIDNp2TppsProxyPort            SystemParam = 0x22b191
	RegmgrSystemParamIDNp2TppsProxyUserName        SystemParam = 0x8eb468
	RegmgrSystemParamIDNp2TppsProxyPassword        SystemParam = 0x168b9b
	RegmgrSystemParamIDNp2TppsProxyFlag            SystemParam = 0x6ff829
	RegmgrSystemParamIDBrowserWebSecurityStatus    SystemParam = 0x612b3e
	RegmgrSystemParamIDNp2TrophySetupDialogDebug   SystemParam = 0x3317a1
	RegmgrSystemParamIDNPCountry                   SystemParam = 0x8f94f9
	RegmgrSystemParamIDNetPspnetAdhocSSIDPrefix    SystemParam = 0x134c03
	RegmgrSystemParamIDKeyPad                      SystemParam = 0x683dcd
	RegmgrSystemParamIDMusicImposeAudioBalance     SystemParam = 0x8e3939
	RegmgrSystemParamIDGameShowDebugInfo           SystemParam = 0x146e23
	RegmgrSystemParamIDGameFakeSdslotBroken        SystemParam = 0x424500
	RegmgrSystemParamIDSpecificIduMode             SystemParam = 0x51f6ae
	RegmgrSystemParamIDGameFakeFreeSpace           SystemParam = 0x154a2c
	RegmgrSystemParamIDGameFakeFreeSpaceQuota      SystemParam = 0x25ce9a
	RegmgrSystemParamIDTwitterAccessToken          SystemParam = 0x5f6737
	RegmgrSystemParamIDTwitterAccessTokenSecret    SystemParam = 0x91f34f
	RegmgrSystemParamIDPSMRevocationCheckReq       SystemParam = 0x93c981
	RegmgrSystemParamIDNp2FakePlus                 SystemParam = 0x7c9764
	RegmgrSystemParamIDShellVoicePriority          SystemParam = 0x971fa1
	RegmgrSystemParamIDNetSSLCertIgnorable         SystemParam = 0x563bfe
	RegmgrSystemParamIDTeleportWolTargetMACAddress SystemParam = 0x8d89eb
	RegmgrSystemParamIDTeleportTargetName          SystemParam = 0x4e7a16
	RegmgrSystemParamIDTeleportInitialTarget       SystemParam = 0x987180
	RegmgrSystemParamIDTeleportPasscodeClient      SystemParam = 0x504e4
	RegmgrSystemParamIDTeleportEnableMediaTransfer SystemParam = 0x36f14e
	RegmgrSystemParamIDDisplayHdmiOutScalingRatio  SystemParam = 0x2fdfb4
	RegmgrSystemParamIDPs4linkCounter              SystemParam = 0x4f7e60
	RegmgrSystemParamIDPs4linkKeys                 SystemParam = 0x94e320
	RegmgrSystemParamIDGameFakeNoMemoryCard        SystemParam = 0x9623d0
	RegmgrSystemParamIDGameFakeContentsMax         SystemParam = 0x7d12c4
	RegmgrSystemParamIDParentalStoreStartControl   SystemParam = 0x89c9cf
	RegmgrSystemParamIDDateIsSummerTime            SystemParam = 0x7f9315
	RegmgrSystemParamIDPsnowAppCachedURL           SystemParam = 0x988b81
	RegmgrSystemParamIDBrowserDebugNetDbgConfig    SystemParam = 0x8c3860
	RegmgrSystemParamIDNp2FakeRatelimit            SystemParam = 0x505bce
	RegmgrSystemParamIDNp2IgnoreTitleid            SystemParam = 0x528c0d
	RegmgrSystemParamIDAccessibilityLargeText      SystemParam = 0x23fc2
	RegmgrSystemParamIDAccessibilityBoldText       SystemParam = 0x611dc9
	RegmgrSystemParamIDAccessibilityContrast       SystemParam = 0x8a2ad7
	RegmgrSystemParamIDParentalContentStartControl SystemParam = 0x711659
)

// SystemParam matches SceRegMgrSystemParam from psp2/registrymgr.h.
type SystemParam uint32

//go:linkname sceRegMgrGetKeyBin sceRegMgrGetKeyBin
func sceRegMgrGetKeyBin(category *byte, name *byte, buf unsafe.Pointer, size int32) int32

func GetKeyBin(category *byte, name *byte, buf unsafe.Pointer, size int32) int32 {
	return sceRegMgrGetKeyBin(category, name, buf, size)
}

//go:linkname sceRegMgrGetKeyInt sceRegMgrGetKeyInt
func sceRegMgrGetKeyInt(category *byte, name *byte, buf *int32) int32

func GetKeyInt(category *byte, name *byte, buf *int32) int32 {
	return sceRegMgrGetKeyInt(category, name, buf)
}

//go:linkname sceRegMgrGetKeyStr sceRegMgrGetKeyStr
func sceRegMgrGetKeyStr(category *byte, name *byte, buf *byte, size int32) int32

func GetKeyStr(category *byte, name *byte, buf *byte, size int32) int32 {
	return sceRegMgrGetKeyStr(category, name, buf, size)
}

//go:linkname sceRegMgrSetKeyBin sceRegMgrSetKeyBin
func sceRegMgrSetKeyBin(category *byte, name *byte, buf unsafe.Pointer, size int32) int32

func SetKeyBin(category *byte, name *byte, buf unsafe.Pointer, size int32) int32 {
	return sceRegMgrSetKeyBin(category, name, buf, size)
}

//go:linkname sceRegMgrSetKeyInt sceRegMgrSetKeyInt
func sceRegMgrSetKeyInt(category *byte, name *byte, buf int32) int32

func SetKeyInt(category *byte, name *byte, buf int32) int32 {
	return sceRegMgrSetKeyInt(category, name, buf)
}

//go:linkname sceRegMgrSetKeyStr sceRegMgrSetKeyStr
func sceRegMgrSetKeyStr(category *byte, name *byte, buf *byte, size int32) int32

func SetKeyStr(category *byte, name *byte, buf *byte, size int32) int32 {
	return sceRegMgrSetKeyStr(category, name, buf, size)
}

//go:linkname sceRegMgrGetInitVals sceRegMgrGetInitVals
func sceRegMgrGetInitVals(category *byte, buf *byte, elementsNumber int32) int32

func GetInitVals(category *byte, buf *byte, elementsNumber int32) int32 {
	return sceRegMgrGetInitVals(category, buf, elementsNumber)
}

//go:linkname sceRegMgrGetKeys sceRegMgrGetKeys
func sceRegMgrGetKeys(category *byte, buf *byte, elementsNumber int32) int32

func GetKeys(category *byte, buf *byte, elementsNumber int32) int32 {
	return sceRegMgrGetKeys(category, buf, elementsNumber)
}

//go:linkname sceRegMgrSetKeys sceRegMgrSetKeys
func sceRegMgrSetKeys(category *byte, buf *byte, elementsNumber int32) int32

func SetKeys(category *byte, buf *byte, elementsNumber int32) int32 {
	return sceRegMgrSetKeys(category, buf, elementsNumber)
}

//go:linkname sceRegMgrSystemParamGetInt sceRegMgrSystemParamGetInt
func sceRegMgrSystemParamGetInt(id int32, buf *int32) int32

func SystemParamGetInt(id int32, buf *int32) int32 { return sceRegMgrSystemParamGetInt(id, buf) }

//go:linkname sceRegMgrSystemParamGetStr sceRegMgrSystemParamGetStr
func sceRegMgrSystemParamGetStr(id int32, buf *byte, size int32) int32

func SystemParamGetStr(id int32, buf *byte, size int32) int32 {
	return sceRegMgrSystemParamGetStr(id, buf, size)
}

//go:linkname sceRegMgrGetRegVersion sceRegMgrGetRegVersion
func sceRegMgrGetRegVersion(version int32, buf *byte) int32

func GetRegVersion(version int32, buf *byte) int32 { return sceRegMgrGetRegVersion(version, buf) }

//go:linkname sceRegMgrSystemParamGetBin sceRegMgrSystemParamGetBin
func sceRegMgrSystemParamGetBin(id SystemParam, buf unsafe.Pointer, bufSize common.Size) int32

func SystemParamGetBin(id SystemParam, buf unsafe.Pointer, bufSize common.Size) int32 {
	return sceRegMgrSystemParamGetBin(id, buf, bufSize)
}

//go:linkname sceRegMgrSystemParamSetBin sceRegMgrSystemParamSetBin
func sceRegMgrSystemParamSetBin(id SystemParam, buf unsafe.Pointer, bufSize common.Size) int32

func SystemParamSetBin(id SystemParam, buf unsafe.Pointer, bufSize common.Size) int32 {
	return sceRegMgrSystemParamSetBin(id, buf, bufSize)
}

//go:linkname sceRegMgrSystemParamSetInt sceRegMgrSystemParamSetInt
func sceRegMgrSystemParamSetInt(id SystemParam, value int32) int32

func SystemParamSetInt(id SystemParam, value int32) int32 {
	return sceRegMgrSystemParamSetInt(id, value)
}

//go:linkname sceRegMgrSystemParamSetStr sceRegMgrSystemParamSetStr
func sceRegMgrSystemParamSetStr(id SystemParam, buf *byte, bufSize common.Size) int32

func SystemParamSetStr(id SystemParam, buf *byte, bufSize common.Size) int32 {
	return sceRegMgrSystemParamSetStr(id, buf, bufSize)
}
