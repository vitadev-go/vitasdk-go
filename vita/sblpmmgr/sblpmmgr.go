//go:build vita

// Generated from psp2/sblpmmgr.h.
package sblpmmgr

import (
	_ "unsafe"
)

//go:linkname sceSblPmMgrAuthEtoI sceSblPmMgrAuthEtoI
func sceSblPmMgrAuthEtoI() int32

func AuthEtoI() int32 { return sceSblPmMgrAuthEtoI() }

//go:linkname sceSblPmMgrGetCurrentMode sceSblPmMgrGetCurrentMode
func sceSblPmMgrGetCurrentMode(result *int32) int32

func GetCurrentMode(result *int32) int32 { return sceSblPmMgrGetCurrentMode(result) }

//go:linkname sceSblPmMgrGetProductModeForUser sceSblPmMgrGetProductModeForUser
func sceSblPmMgrGetProductModeForUser(result *int32) int32

func GetProductModeForUser(result *int32) int32 { return sceSblPmMgrGetProductModeForUser(result) }

//go:linkname sceSblPmMgrGetProductModeFromNVS sceSblPmMgrGetProductModeFromNVS
func sceSblPmMgrGetProductModeFromNVS(productMode *uint8) int32

func GetProductModeFromNVS(productMode *uint8) int32 {
	return sceSblPmMgrGetProductModeFromNVS(productMode)
}

//go:linkname sceSblPmMgrSetProductModeOffForUser sceSblPmMgrSetProductModeOffForUser
func sceSblPmMgrSetProductModeOffForUser() int32

func SetProductModeOffForUser() int32 { return sceSblPmMgrSetProductModeOffForUser() }
