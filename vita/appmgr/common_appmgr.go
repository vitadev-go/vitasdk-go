//go:build vita

// Generated from psp2common/appmgr.h.
package appmgr

import (
	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// TitleId matches SceTitleId from psp2common/appmgr.h.
type TitleId = [16]byte

// PhotoMountParam matches SceAppMgrPhotoMountParam from psp2common/appmgr.h.
type PhotoMountParam struct {
	Size     common.Size
	Reserved [128]byte
}

// AcInstResult matches SceAppMgrAcInstResult from psp2common/appmgr.h.
type AcInstResult struct {
	Keystone  [96]uint8
	GameTitle [128]byte
}
