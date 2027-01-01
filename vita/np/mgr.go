//go:build vita

// Generated from psp2/np/mgr.h.
package np

import (
	_ "unsafe"
)

//go:linkname sceNpInit sceNpInit
func sceNpInit(config *CommunicationConfig, opt *OptParam) int32

func Init(config *CommunicationConfig, opt *OptParam) int32 { return sceNpInit(config, opt) }

//go:linkname sceNpTerm sceNpTerm
func sceNpTerm()

func Term() { sceNpTerm() }

//go:linkname sceNpManagerGetNpId sceNpManagerGetNpId
func sceNpManagerGetNpId(npid *Id) int32

func GetNpId(npid *Id) int32 { return sceNpManagerGetNpId(npid) }

//go:linkname sceNpManagerGetAccountRegion sceNpManagerGetAccountRegion
func sceNpManagerGetAccountRegion(countryCode *CountryCode, languageCode *int32) int32

func GetAccountRegion(countryCode *CountryCode, languageCode *int32) int32 {
	return sceNpManagerGetAccountRegion(countryCode, languageCode)
}
