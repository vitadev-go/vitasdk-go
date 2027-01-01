//go:build vita

// Generated from psp2/sblrtcmgr.h.
package sblrtcmgr

import (
	"unsafe"
)

//go:linkname sceSblRtcMgrSetCpActivationKey sceSblRtcMgrSetCpActivationKey
func sceSblRtcMgrSetCpActivationKey() int32

func SetCpActivationKey() int32 { return sceSblRtcMgrSetCpActivationKey() }

//go:linkname sceSblRtcMgrSetCpRtcPhysicalAndKey sceSblRtcMgrSetCpRtcPhysicalAndKey
func sceSblRtcMgrSetCpRtcPhysicalAndKey(rtc int32) int32

func SetCpRtcPhysicalAndKey(rtc int32) int32 { return sceSblRtcMgrSetCpRtcPhysicalAndKey(rtc) }

//go:linkname sceSblRtcMgrGetCpSerialId sceSblRtcMgrGetCpSerialId
func sceSblRtcMgrGetCpSerialId(serialID unsafe.Pointer) int32

func GetCpSerialId(serialID unsafe.Pointer) int32 { return sceSblRtcMgrGetCpSerialId(serialID) }

//go:linkname sceSblRtcMgrSetCpRtcPhysicalForUser sceSblRtcMgrSetCpRtcPhysicalForUser
func sceSblRtcMgrSetCpRtcPhysicalForUser(rtc int32) int32

func SetCpRtcPhysicalForUser(rtc int32) int32 { return sceSblRtcMgrSetCpRtcPhysicalForUser(rtc) }

//go:linkname sceSblRtcMgrGetCpRtcPhysicalForUser sceSblRtcMgrGetCpRtcPhysicalForUser
func sceSblRtcMgrGetCpRtcPhysicalForUser(rtc *int32) int32

func GetCpRtcPhysicalForUser(rtc *int32) int32 { return sceSblRtcMgrGetCpRtcPhysicalForUser(rtc) }

//go:linkname sceSblRtcMgrSetCpRtcLogical sceSblRtcMgrSetCpRtcLogical
func sceSblRtcMgrSetCpRtcLogical(rtc int32) int32

func SetCpRtcLogical(rtc int32) int32 { return sceSblRtcMgrSetCpRtcLogical(rtc) }

//go:linkname sceSblRtcMgrGetCpRtcLogical sceSblRtcMgrGetCpRtcLogical
func sceSblRtcMgrGetCpRtcLogical(rtc *int32) int32

func GetCpRtcLogical(rtc *int32) int32 { return sceSblRtcMgrGetCpRtcLogical(rtc) }
