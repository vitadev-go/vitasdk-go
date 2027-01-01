//go:build vita

// Generated from psp2/sbllicmgr.h.
package sbllicmgr

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

//go:linkname sceSblLicMgrActivateDevkit sceSblLicMgrActivateDevkit
func sceSblLicMgrActivateDevkit(afvPath *byte) int32

func ActivateDevkit(afvPath *byte) int32 { return sceSblLicMgrActivateDevkit(afvPath) }

//go:linkname sceSblLicMgrActivateFromFs sceSblLicMgrActivateFromFs
func sceSblLicMgrActivateFromFs() int32

func ActivateFromFs() int32 { return sceSblLicMgrActivateFromFs() }

//go:linkname sceSblLicMgrClearActivationData sceSblLicMgrClearActivationData
func sceSblLicMgrClearActivationData() int32

func ClearActivationData() int32 { return sceSblLicMgrClearActivationData() }

//go:linkname sceSblLicMgrGetActivationKey sceSblLicMgrGetActivationKey
func sceSblLicMgrGetActivationKey(key *common.ActivationKey) int32

func GetActivationKey(key *common.ActivationKey) int32 { return sceSblLicMgrGetActivationKey(key) }

//go:linkname sceSblLicMgrGetExpireDate sceSblLicMgrGetExpireDate
func sceSblLicMgrGetExpireDate(expireDate *int32, readFromNvs int32) int32

func GetExpireDate(expireDate *int32, readFromNvs int32) int32 {
	return sceSblLicMgrGetExpireDate(expireDate, readFromNvs)
}

//go:linkname sceSblLicMgrGetIssueNo sceSblLicMgrGetIssueNo
func sceSblLicMgrGetIssueNo(issueNumber *int32, readFromNvs int32) int32

func GetIssueNo(issueNumber *int32, readFromNvs int32) int32 {
	return sceSblLicMgrGetIssueNo(issueNumber, readFromNvs)
}

//go:linkname sceSblLicMgrGetLicenseStatus sceSblLicMgrGetLicenseStatus
func sceSblLicMgrGetLicenseStatus() int32

func GetLicenseStatus() int32 { return sceSblLicMgrGetLicenseStatus() }

//go:linkname sceSblLicMgrGetUsageTimeLimit sceSblLicMgrGetUsageTimeLimit
func sceSblLicMgrGetUsageTimeLimit(timeLimit *uint32) int32

func GetUsageTimeLimit(timeLimit *uint32) int32 { return sceSblLicMgrGetUsageTimeLimit(timeLimit) }
