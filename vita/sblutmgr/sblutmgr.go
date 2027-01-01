//go:build vita

// Generated from psp2/sblutmgr.h.
package sblutmgr

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

//go:linkname sceSblUtMgrGetRemainingValidityTime sceSblUtMgrGetRemainingValidityTime
func sceSblUtMgrGetRemainingValidityTime(remainingSeconds *int32) int32

func GetRemainingValidityTime(remainingSeconds *int32) int32 {
	return sceSblUtMgrGetRemainingValidityTime(remainingSeconds)
}

//go:linkname sceSblUtMgrGetUtName sceSblUtMgrGetUtName
func sceSblUtMgrGetUtName(name *byte, size common.Size) int32

func GetUtName(name *byte, size common.Size) int32 { return sceSblUtMgrGetUtName(name, size) }

//go:linkname sceSblUtMgrReadUtoken sceSblUtMgrReadUtoken
func sceSblUtMgrReadUtoken(utoken *common.Utoken, size common.Size) int32

func ReadUtoken(utoken *common.Utoken, size common.Size) int32 {
	return sceSblUtMgrReadUtoken(utoken, size)
}

//go:linkname sceSblUtMgrResetUtokenFile sceSblUtMgrResetUtokenFile
func sceSblUtMgrResetUtokenFile() int32

func ResetUtokenFile() int32 { return sceSblUtMgrResetUtokenFile() }

//go:linkname sceSblUtMgrUpdateUtoken sceSblUtMgrUpdateUtoken
func sceSblUtMgrUpdateUtoken(utoken *common.Utoken, size common.Size) int32

func UpdateUtoken(utoken *common.Utoken, size common.Size) int32 {
	return sceSblUtMgrUpdateUtoken(utoken, size)
}
