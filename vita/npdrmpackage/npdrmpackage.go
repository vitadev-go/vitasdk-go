//go:build vita

// Generated from psp2/npdrmpackage.h.
package npdrmpackage

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// CheckOpt matches SceNpDrmPackageCheckOpt from psp2/npdrmpackage.h.
type CheckOpt struct {
	Reserved [8]uint32
}

// DecryptOpt matches SceNpDrmPackageDecryptOpt from psp2/npdrmpackage.h.
type DecryptOpt struct {
	Offset     common.Offset
	Identifier uint32
}

// ScenpdrmpackagedecryptOpt matches _sceNpDrmPackageDecrypt_opt from psp2/npdrmpackage.h.
type ScenpdrmpackagedecryptOpt struct {
	Offset     common.Offset
	Identifier uint32
}

// StartedOpt matches SceNpDrmPackageStartedOpt from psp2/npdrmpackage.h.
type StartedOpt struct {
	MessageSize     common.Size
	MessageCopySize common.Size
	Reserved        [2]uint32
}

// FinishedOpt matches SceNpDrmPackageFinishedOpt from psp2/npdrmpackage.h.
type FinishedOpt struct {
	MessageCopySize common.Size
	Reserved        uint32
}

//go:linkname _sceNpDrmPackageCheck _sceNpDrmPackageCheck
func _sceNpDrmPackageCheck(buffer unsafe.Pointer, size common.Size, opt int32, identifier uint32) int32

func CheckRaw(buffer unsafe.Pointer, size common.Size, opt int32, identifier uint32) int32 {
	return _sceNpDrmPackageCheck(buffer, size, opt, identifier)
}

//go:linkname _sceNpDrmPackageDecrypt _sceNpDrmPackageDecrypt
func _sceNpDrmPackageDecrypt(buffer unsafe.Pointer, size common.Size, opt *DecryptOpt) int32

func DecryptRaw(buffer unsafe.Pointer, size common.Size, opt *DecryptOpt) int32 {
	return _sceNpDrmPackageDecrypt(buffer, size, opt)
}

//go:linkname _sceNpDrmPackageTransform _sceNpDrmPackageTransform
func _sceNpDrmPackageTransform(buffer unsafe.Pointer, size common.Size, context *common.Dmac5HashTransformContext, identifier uint32) int32

func TransformRaw(buffer unsafe.Pointer, size common.Size, context *common.Dmac5HashTransformContext, identifier uint32) int32 {
	return _sceNpDrmPackageTransform(buffer, size, context, identifier)
}

//go:linkname _sceNpDrmPackageInstallStarted _sceNpDrmPackageInstallStarted
func _sceNpDrmPackageInstallStarted(identifier int32, forwardedValue int32, message unsafe.Pointer, opt *StartedOpt) int32

func InstallStartedRaw(identifier int32, forwardedValue int32, message unsafe.Pointer, opt *StartedOpt) int32 {
	return _sceNpDrmPackageInstallStarted(identifier, forwardedValue, message, opt)
}

//go:linkname _sceNpDrmPackageInstallFinished _sceNpDrmPackageInstallFinished
func _sceNpDrmPackageInstallFinished(resultCode int32, message unsafe.Pointer, messageSize common.Size, opt *FinishedOpt) int32

func InstallFinishedRaw(resultCode int32, message unsafe.Pointer, messageSize common.Size, opt *FinishedOpt) int32 {
	return _sceNpDrmPackageInstallFinished(resultCode, message, messageSize, opt)
}

//go:linkname _sceNpDrmPackageUninstallStarted _sceNpDrmPackageUninstallStarted
func _sceNpDrmPackageUninstallStarted(identifier int32, forwardedValue int32, message unsafe.Pointer, opt *StartedOpt) int32

func UninstallStartedRaw(identifier int32, forwardedValue int32, message unsafe.Pointer, opt *StartedOpt) int32 {
	return _sceNpDrmPackageUninstallStarted(identifier, forwardedValue, message, opt)
}

//go:linkname _sceNpDrmPackageUninstallFinished _sceNpDrmPackageUninstallFinished
func _sceNpDrmPackageUninstallFinished(resultCode int32, message unsafe.Pointer, messageSize common.Size, opt *FinishedOpt) int32

func UninstallFinishedRaw(resultCode int32, message unsafe.Pointer, messageSize common.Size, opt *FinishedOpt) int32 {
	return _sceNpDrmPackageUninstallFinished(resultCode, message, messageSize, opt)
}

//go:linkname _sceNpDrmSaveDataFormatStarted _sceNpDrmSaveDataFormatStarted
func _sceNpDrmSaveDataFormatStarted(identifier int32, forwardedValue int32, message unsafe.Pointer, opt *StartedOpt) int32

func SaveDataFormatStartedRaw(identifier int32, forwardedValue int32, message unsafe.Pointer, opt *StartedOpt) int32 {
	return _sceNpDrmSaveDataFormatStarted(identifier, forwardedValue, message, opt)
}

//go:linkname _sceNpDrmSaveDataFormatFinished _sceNpDrmSaveDataFormatFinished
func _sceNpDrmSaveDataFormatFinished(resultCode int32, message unsafe.Pointer, messageSize common.Size, opt *FinishedOpt) int32

func SaveDataFormatFinishedRaw(resultCode int32, message unsafe.Pointer, messageSize common.Size, opt *FinishedOpt) int32 {
	return _sceNpDrmSaveDataFormatFinished(resultCode, message, messageSize, opt)
}

//go:linkname _sceNpDrmSaveDataInstallStarted _sceNpDrmSaveDataInstallStarted
func _sceNpDrmSaveDataInstallStarted(identifier int32, forwardedValue int32, message unsafe.Pointer, opt *StartedOpt) int32

func SaveDataInstallStartedRaw(identifier int32, forwardedValue int32, message unsafe.Pointer, opt *StartedOpt) int32 {
	return _sceNpDrmSaveDataInstallStarted(identifier, forwardedValue, message, opt)
}

//go:linkname _sceNpDrmSaveDataInstallFinished _sceNpDrmSaveDataInstallFinished
func _sceNpDrmSaveDataInstallFinished(resultCode int32, message unsafe.Pointer, messageSize common.Size, opt *FinishedOpt) int32

func SaveDataInstallFinishedRaw(resultCode int32, message unsafe.Pointer, messageSize common.Size, opt *FinishedOpt) int32 {
	return _sceNpDrmSaveDataInstallFinished(resultCode, message, messageSize, opt)
}

//go:linkname sceNpDrmPackageInstallOngoing sceNpDrmPackageInstallOngoing
func sceNpDrmPackageInstallOngoing(identifier int32, progress uint32) int32

func InstallOngoing(identifier int32, progress uint32) int32 {
	return sceNpDrmPackageInstallOngoing(identifier, progress)
}

//go:linkname sceNpDrmPackageIsGameExist sceNpDrmPackageIsGameExist
func sceNpDrmPackageIsGameExist() int32

func IsGameExist() int32 { return sceNpDrmPackageIsGameExist() }

//go:linkname sceNpDrmPackageUninstallOngoing sceNpDrmPackageUninstallOngoing
func sceNpDrmPackageUninstallOngoing(identifier int32, progress uint32) int32

func UninstallOngoing(identifier int32, progress uint32) int32 {
	return sceNpDrmPackageUninstallOngoing(identifier, progress)
}

//go:linkname sceNpDrmSaveDataFormatOngoing sceNpDrmSaveDataFormatOngoing
func sceNpDrmSaveDataFormatOngoing(identifier int32, progress uint32) int32

func SaveDataFormatOngoing(identifier int32, progress uint32) int32 {
	return sceNpDrmSaveDataFormatOngoing(identifier, progress)
}

//go:linkname sceNpDrmSaveDataInstallOngoing sceNpDrmSaveDataInstallOngoing
func sceNpDrmSaveDataInstallOngoing(identifier int32, progress uint32) int32

func SaveDataInstallOngoing(identifier int32, progress uint32) int32 {
	return sceNpDrmSaveDataInstallOngoing(identifier, progress)
}
