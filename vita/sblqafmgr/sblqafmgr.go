//go:build vita

// Generated from psp2/sblqafmgr.h.
package sblqafmgr

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// QafTokenEnc matches SceQafTokenEnc from psp2/sblqafmgr.h.
type QafTokenEnc struct {
	Magic      [4]byte
	QAFVersion uint32
	QAFName    [24]byte
	EncData    [96]uint8
}

// QafTokenEx matches SceQafTokenEx from psp2/sblqafmgr.h.
type QafTokenEx struct {
	TokenData [128]uint8
	Sig       [256]uint8
}

//go:linkname sceSblQafManagerDeleteQafTokenForUser sceSblQafManagerDeleteQafTokenForUser
func sceSblQafManagerDeleteQafTokenForUser() int32

func SblQafManagerDeleteQafTokenForUser() int32 { return sceSblQafManagerDeleteQafTokenForUser() }

//go:linkname sceSblQafManagerGetQafNameForUser sceSblQafManagerGetQafNameForUser
func sceSblQafManagerGetQafNameForUser(buffer *byte, maxLength common.Size) int32

func SblQafManagerGetQafNameForUser(buffer *byte, maxLength common.Size) int32 {
	return sceSblQafManagerGetQafNameForUser(buffer, maxLength)
}

//go:linkname sceSblQafManagerIsAllowKernelDebugForUser sceSblQafManagerIsAllowKernelDebugForUser
func sceSblQafManagerIsAllowKernelDebugForUser() int32

func SblQafManagerIsAllowKernelDebugForUser() int32 {
	return sceSblQafManagerIsAllowKernelDebugForUser()
}

//go:linkname sceSblQafMgrDeleteQafToken2 sceSblQafMgrDeleteQafToken2
func sceSblQafMgrDeleteQafToken2() int32

func DeleteQafToken2() int32 { return sceSblQafMgrDeleteQafToken2() }

//go:linkname sceSblQafMgrGetQafName sceSblQafMgrGetQafName
func sceSblQafMgrGetQafName(buffer *byte, maxLength common.Size) int32

func GetQafName(buffer *byte, maxLength common.Size) int32 {
	return sceSblQafMgrGetQafName(buffer, maxLength)
}

//go:linkname sceSblQafMgrGetQafToken2 sceSblQafMgrGetQafToken2
func sceSblQafMgrGetQafToken2(qafToken *QafTokenEx) int32

func GetQafToken2(qafToken *QafTokenEx) int32 { return sceSblQafMgrGetQafToken2(qafToken) }

//go:linkname sceSblQafMgrIsAllowAllDebugMenuDisplay sceSblQafMgrIsAllowAllDebugMenuDisplay
func sceSblQafMgrIsAllowAllDebugMenuDisplay() int32

func IsAllowAllDebugMenuDisplay() int32 { return sceSblQafMgrIsAllowAllDebugMenuDisplay() }

//go:linkname sceSblQafMgrIsAllowForceUpdate sceSblQafMgrIsAllowForceUpdate
func sceSblQafMgrIsAllowForceUpdate() int32

func IsAllowForceUpdate() int32 { return sceSblQafMgrIsAllowForceUpdate() }

//go:linkname sceSblQafMgrIsAllowLimitedDebugMenuDisplay sceSblQafMgrIsAllowLimitedDebugMenuDisplay
func sceSblQafMgrIsAllowLimitedDebugMenuDisplay() int32

func IsAllowLimitedDebugMenuDisplay() int32 { return sceSblQafMgrIsAllowLimitedDebugMenuDisplay() }

//go:linkname sceSblQafMgrIsAllowMinimumDebugMenuDisplay sceSblQafMgrIsAllowMinimumDebugMenuDisplay
func sceSblQafMgrIsAllowMinimumDebugMenuDisplay() int32

func IsAllowMinimumDebugMenuDisplay() int32 { return sceSblQafMgrIsAllowMinimumDebugMenuDisplay() }

//go:linkname sceSblQafMgrIsAllowNonQAPup sceSblQafMgrIsAllowNonQAPup
func sceSblQafMgrIsAllowNonQAPup() int32

func IsAllowNonQAPup() int32 { return sceSblQafMgrIsAllowNonQAPup() }

//go:linkname sceSblQafMgrIsAllowNpFullTest sceSblQafMgrIsAllowNpFullTest
func sceSblQafMgrIsAllowNpFullTest() int32

func IsAllowNpFullTest() int32 { return sceSblQafMgrIsAllowNpFullTest() }

//go:linkname sceSblQafMgrIsAllowNpTest sceSblQafMgrIsAllowNpTest
func sceSblQafMgrIsAllowNpTest() int32

func IsAllowNpTest() int32 { return sceSblQafMgrIsAllowNpTest() }

//go:linkname sceSblQafMgrIsAllowRemoteSysmoduleLoad sceSblQafMgrIsAllowRemoteSysmoduleLoad
func sceSblQafMgrIsAllowRemoteSysmoduleLoad() int32

func IsAllowRemoteSysmoduleLoad() int32 { return sceSblQafMgrIsAllowRemoteSysmoduleLoad() }

//go:linkname sceSblQafMgrIsAllowScreenShotAlways sceSblQafMgrIsAllowScreenShotAlways
func sceSblQafMgrIsAllowScreenShotAlways() int32

func IsAllowScreenShotAlways() int32 { return sceSblQafMgrIsAllowScreenShotAlways() }

//go:linkname sceSblQafMgrSetQafToken2 sceSblQafMgrSetQafToken2
func sceSblQafMgrSetQafToken2(qafToken *QafTokenEx) int32

func SetQafToken2(qafToken *QafTokenEx) int32 { return sceSblQafMgrSetQafToken2(qafToken) }
