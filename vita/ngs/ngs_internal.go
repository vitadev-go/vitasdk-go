//go:build vita

// Generated from psp2/ngs_internal.h.
package ngs

import (
	"unsafe"
)

// HRack matches SceNgsHRack from psp2/ngs_internal.h.
type HRack = uint32

// HPatch matches SceNgsHPatch from psp2/ngs_internal.h.
type HPatch = uint32

// HSynSystem matches SceNgsHSynSystem from psp2/ngs_internal.h.
type HSynSystem = uint32

// HVoice matches SceNgsHVoice from psp2/ngs_internal.h.
type HVoice = uint32

// SulphaNgsModuleQueryType matches SulphaNgsModuleQueryType from psp2/ngs_internal.h.
type SulphaNgsModuleQueryType = uint32

// ModuleID matches SceNgsModuleID from psp2/ngs_internal.h.
type ModuleID = uint32

// ParamsID matches SceNgsParamsID from psp2/ngs_internal.h.
type ParamsID = uint32

// SulphaUpdateCallback matches SceNgsSulphaUpdateCallback from psp2/ngs_internal.h.
type SulphaUpdateCallback = unsafe.Pointer

// CallbackFunc matches SceNgsCallbackFunc from psp2/ngs_internal.h.
type CallbackFunc = unsafe.Pointer

// RackReleaseCallbackFunc matches SceNgsRackReleaseCallbackFunc from psp2/ngs_internal.h.
type RackReleaseCallbackFunc = CallbackFunc

// ModuleCallbackFunc matches SceNgsModuleCallbackFunc from psp2/ngs_internal.h.
type ModuleCallbackFunc = CallbackFunc

// ParamsErrorCallbackFunc matches SceNgsParamsErrorCallbackFunc from psp2/ngs_internal.h.
type ParamsErrorCallbackFunc = CallbackFunc

// CallbackListInfo matches SceNgsCallbackListInfo from psp2/ngs_internal.h.
type CallbackListInfo struct {
	Callback     CallbackFunc
	CallbackInfo *CallbackInfo
}

// SulphaNgsModuleQuery is an opaque type matching struct SulphaNgsModuleQuery from psp2/ngs_internal.h.
type SulphaNgsModuleQuery struct{}

// SulphaNgsRegistration is an opaque type matching struct SulphaNgsRegistration from psp2/ngs_internal.h.
type SulphaNgsRegistration struct{}

//go:linkname sceNgsModuleCheckParamsInRangeInternal sceNgsModuleCheckParamsInRangeInternal
func sceNgsModuleCheckParamsInRangeInternal(handle HVoice, moduleID ModuleID, descriptor *ParamsDescriptor, size uint32) int32

func ModuleCheckParamsInRangeInternal(handle HVoice, moduleID ModuleID, descriptor *ParamsDescriptor, size uint32) int32 {
	return sceNgsModuleCheckParamsInRangeInternal(handle, moduleID, descriptor, size)
}

//go:linkname sceNgsModuleGetNumPresetsInternal sceNgsModuleGetNumPresetsInternal
func sceNgsModuleGetNumPresetsInternal(handle HSynSystem, moduleID ModuleID, numPresets *uint32) int32

func ModuleGetNumPresetsInternal(handle HSynSystem, moduleID ModuleID, numPresets *uint32) int32 {
	return sceNgsModuleGetNumPresetsInternal(handle, moduleID, numPresets)
}

//go:linkname sceNgsModuleGetPresetInternal sceNgsModuleGetPresetInternal
func sceNgsModuleGetPresetInternal(handle HSynSystem, moduleID ModuleID, presetIndex uint32, info *BufferInfo) int32

func ModuleGetPresetInternal(handle HSynSystem, moduleID ModuleID, presetIndex uint32, info *BufferInfo) int32 {
	return sceNgsModuleGetPresetInternal(handle, moduleID, presetIndex, info)
}

//go:linkname sceNgsPatchCreateRoutingInternal sceNgsPatchCreateRoutingInternal
func sceNgsPatchCreateRoutingInternal(info *PatchSetupInfo, handle *HPatch) int32

func PatchCreateRoutingInternal(info *PatchSetupInfo, handle *HPatch) int32 {
	return sceNgsPatchCreateRoutingInternal(info, handle)
}

//go:linkname sceNgsPatchRemoveRoutingInternal sceNgsPatchRemoveRoutingInternal
func sceNgsPatchRemoveRoutingInternal(handle HPatch) int32

func PatchRemoveRoutingInternal(handle HPatch) int32 { return sceNgsPatchRemoveRoutingInternal(handle) }

//go:linkname sceNgsRackGetRequiredMemorySizeInternal sceNgsRackGetRequiredMemorySizeInternal
func sceNgsRackGetRequiredMemorySizeInternal(handle HSynSystem, rackDescription *RackDescription, userSize *uint32) int32

func RackGetRequiredMemorySizeInternal(handle HSynSystem, rackDescription *RackDescription, userSize *uint32) int32 {
	return sceNgsRackGetRequiredMemorySizeInternal(handle, rackDescription, userSize)
}

//go:linkname sceNgsRackGetVoiceHandleInternal sceNgsRackGetVoiceHandleInternal
func sceNgsRackGetVoiceHandleInternal(rackHandle HRack, index uint32, voiceHandle *HVoice) int32

func RackGetVoiceHandleInternal(rackHandle HRack, index uint32, voiceHandle *HVoice) int32 {
	return sceNgsRackGetVoiceHandleInternal(rackHandle, index, voiceHandle)
}

//go:linkname sceNgsRackInitInternal sceNgsRackInitInternal
func sceNgsRackInitInternal(systemHandle HSynSystem, rackBuffer *BufferInfo, rackDescription *RackDescription, rackHandle *HRack) int32

func RackInitInternal(systemHandle HSynSystem, rackBuffer *BufferInfo, rackDescription *RackDescription, rackHandle *HRack) int32 {
	return sceNgsRackInitInternal(systemHandle, rackBuffer, rackDescription, rackHandle)
}

//go:linkname sceNgsRackReleaseInternal sceNgsRackReleaseInternal
func sceNgsRackReleaseInternal(handle HRack, callback RackReleaseCallbackFunc) int32

func RackReleaseInternal(handle HRack, callback RackReleaseCallbackFunc) int32 {
	return sceNgsRackReleaseInternal(handle, callback)
}

//go:linkname sceNgsRackSetParamErrorCallbackInternal sceNgsRackSetParamErrorCallbackInternal
func sceNgsRackSetParamErrorCallbackInternal(rackHandle HRack, callback ParamsErrorCallbackFunc) int32

func RackSetParamErrorCallbackInternal(rackHandle HRack, callback ParamsErrorCallbackFunc) int32 {
	return sceNgsRackSetParamErrorCallbackInternal(rackHandle, callback)
}

//go:linkname sceNgsSulphaGetInfoInternal sceNgsSulphaGetInfoInternal
func sceNgsSulphaGetInfoInternal(objReg *SulphaNgsRegistration, info *BufferInfo) int32

func SulphaGetInfoInternal(objReg *SulphaNgsRegistration, info *BufferInfo) int32 {
	return sceNgsSulphaGetInfoInternal(objReg, info)
}

//go:linkname sceNgsSulphaGetModuleListInternal sceNgsSulphaGetModuleListInternal
func sceNgsSulphaGetModuleListInternal(moduleIDs *uint32, inArrayCount uint32, count *uint32) int32

func SulphaGetModuleListInternal(moduleIDs *uint32, inArrayCount uint32, count *uint32) int32 {
	return sceNgsSulphaGetModuleListInternal(moduleIDs, inArrayCount, count)
}

//go:linkname sceNgsSulphaGetSynthUpdateCallbackInternal sceNgsSulphaGetSynthUpdateCallbackInternal
func sceNgsSulphaGetSynthUpdateCallbackInternal(handle HSynSystem, updateCallback *SulphaUpdateCallback, info *BufferInfo) int32

func SulphaGetSynthUpdateCallbackInternal(handle HSynSystem, updateCallback *SulphaUpdateCallback, info *BufferInfo) int32 {
	return sceNgsSulphaGetSynthUpdateCallbackInternal(handle, updateCallback, info)
}

//go:linkname sceNgsSulphaQueryModuleInternal sceNgsSulphaQueryModuleInternal
func sceNgsSulphaQueryModuleInternal(type_ SulphaNgsModuleQueryType, query *SulphaNgsModuleQuery) int32

func SulphaQueryModuleInternal(type_ SulphaNgsModuleQueryType, query *SulphaNgsModuleQuery) int32 {
	return sceNgsSulphaQueryModuleInternal(type_, query)
}

//go:linkname sceNgsSulphaSetSynthUpdateCallbackInternal sceNgsSulphaSetSynthUpdateCallbackInternal
func sceNgsSulphaSetSynthUpdateCallbackInternal(handle HSynSystem, updateCallback SulphaUpdateCallback, info *BufferInfo) int32

func SulphaSetSynthUpdateCallbackInternal(handle HSynSystem, updateCallback SulphaUpdateCallback, info *BufferInfo) int32 {
	return sceNgsSulphaSetSynthUpdateCallbackInternal(handle, updateCallback, info)
}

//go:linkname sceNgsSystemGetCallbackListInternal sceNgsSystemGetCallbackListInternal
func sceNgsSystemGetCallbackListInternal(handle HSynSystem, list **CallbackListInfo, arraySize *uint32) int32

func SystemGetCallbackListInternal(handle HSynSystem, list **CallbackListInfo, arraySize *uint32) int32 {
	return sceNgsSystemGetCallbackListInternal(handle, list, arraySize)
}

//go:linkname sceNgsSystemGetRequiredMemorySizeInternal sceNgsSystemGetRequiredMemorySizeInternal
func sceNgsSystemGetRequiredMemorySizeInternal(params *SystemInitParams, size *uint32) int32

func SystemGetRequiredMemorySizeInternal(params *SystemInitParams, size *uint32) int32 {
	return sceNgsSystemGetRequiredMemorySizeInternal(params, size)
}

//go:linkname sceNgsSystemInitInternal sceNgsSystemInitInternal
func sceNgsSystemInitInternal(bufferInfo *BufferInfo, compiledSDKVersion uint32, params *SystemInitParams, handle *HSynSystem) int32

func SystemInitInternal(bufferInfo *BufferInfo, compiledSDKVersion uint32, params *SystemInitParams, handle *HSynSystem) int32 {
	return sceNgsSystemInitInternal(bufferInfo, compiledSDKVersion, params, handle)
}

//go:linkname sceNgsSystemLockInternal sceNgsSystemLockInternal
func sceNgsSystemLockInternal(handle HSynSystem) int32

func SystemLockInternal(handle HSynSystem) int32 { return sceNgsSystemLockInternal(handle) }

//go:linkname sceNgsSystemPullDataInternal sceNgsSystemPullDataInternal
func sceNgsSystemPullDataInternal(handle HSynSystem, dirtyFlagsA uint32, dirtyFlagsB uint32) int32

func SystemPullDataInternal(handle HSynSystem, dirtyFlagsA uint32, dirtyFlagsB uint32) int32 {
	return sceNgsSystemPullDataInternal(handle, dirtyFlagsA, dirtyFlagsB)
}

//go:linkname sceNgsSystemPushDataInternal sceNgsSystemPushDataInternal
func sceNgsSystemPushDataInternal(handle HSynSystem) int32

func SystemPushDataInternal(handle HSynSystem) int32 { return sceNgsSystemPushDataInternal(handle) }

//go:linkname sceNgsSystemReleaseInternal sceNgsSystemReleaseInternal
func sceNgsSystemReleaseInternal(handle HSynSystem) int32

func SystemReleaseInternal(handle HSynSystem) int32 { return sceNgsSystemReleaseInternal(handle) }

//go:linkname sceNgsSystemSetFlagsInternal sceNgsSystemSetFlagsInternal
func sceNgsSystemSetFlagsInternal(handle HSynSystem, systemFlags uint32) int32

func SystemSetFlagsInternal(handle HSynSystem, systemFlags uint32) int32 {
	return sceNgsSystemSetFlagsInternal(handle, systemFlags)
}

//go:linkname sceNgsSystemSetParamErrorCallbackInternal sceNgsSystemSetParamErrorCallbackInternal
func sceNgsSystemSetParamErrorCallbackInternal(handle HSynSystem, callbackID ParamsErrorCallbackFunc) int32

func SystemSetParamErrorCallbackInternal(handle HSynSystem, callbackID ParamsErrorCallbackFunc) int32 {
	return sceNgsSystemSetParamErrorCallbackInternal(handle, callbackID)
}

//go:linkname sceNgsSystemUnlockInternal sceNgsSystemUnlockInternal
func sceNgsSystemUnlockInternal(handle HSynSystem) int32

func SystemUnlockInternal(handle HSynSystem) int32 { return sceNgsSystemUnlockInternal(handle) }

//go:linkname sceNgsSystemUpdateInternal sceNgsSystemUpdateInternal
func sceNgsSystemUpdateInternal(handle HSynSystem) int32

func SystemUpdateInternal(handle HSynSystem) int32 { return sceNgsSystemUpdateInternal(handle) }

//go:linkname sceNgsVoiceBypassModuleInternal sceNgsVoiceBypassModuleInternal
func sceNgsVoiceBypassModuleInternal(handle HVoice, module uint32, flag uint32) int32

func VoiceBypassModuleInternal(handle HVoice, module uint32, flag uint32) int32 {
	return sceNgsVoiceBypassModuleInternal(handle, module, flag)
}

//go:linkname sceNgsVoiceClearDirtyFlagInternal sceNgsVoiceClearDirtyFlagInternal
func sceNgsVoiceClearDirtyFlagInternal(handle HVoice, paramBitFlag uint32) int32

func VoiceClearDirtyFlagInternal(handle HVoice, paramBitFlag uint32) int32 {
	return sceNgsVoiceClearDirtyFlagInternal(handle, paramBitFlag)
}

//go:linkname sceNgsVoiceDefinitionGetPresetInternal sceNgsVoiceDefinitionGetPresetInternal
func sceNgsVoiceDefinitionGetPresetInternal(definition *VoiceDefinition, index uint32, presets **VoicePreset) int32

func VoiceDefinitionGetPresetInternal(definition *VoiceDefinition, index uint32, presets **VoicePreset) int32 {
	return sceNgsVoiceDefinitionGetPresetInternal(definition, index, presets)
}

//go:linkname sceNgsVoiceGetModuleBypassInternal sceNgsVoiceGetModuleBypassInternal
func sceNgsVoiceGetModuleBypassInternal(handle HVoice, module uint32, flag *uint32) int32

func VoiceGetModuleBypassInternal(handle HVoice, module uint32, flag *uint32) int32 {
	return sceNgsVoiceGetModuleBypassInternal(handle, module, flag)
}

//go:linkname sceNgsVoiceGetOutputPatchInternal sceNgsVoiceGetOutputPatchInternal
func sceNgsVoiceGetOutputPatchInternal(handle HVoice, nOutputIndex int32, nSubIndex int32, pPatchHandle *HPatch) int32

func VoiceGetOutputPatchInternal(handle HVoice, nOutputIndex int32, nSubIndex int32, pPatchHandle *HPatch) int32 {
	return sceNgsVoiceGetOutputPatchInternal(handle, nOutputIndex, nSubIndex, pPatchHandle)
}

//go:linkname sceNgsVoiceGetParamsOutOfRangeBufferedInternal sceNgsVoiceGetParamsOutOfRangeBufferedInternal
func sceNgsVoiceGetParamsOutOfRangeBufferedInternal(handle HVoice, module uint32, messageBuffer *byte) int32

func VoiceGetParamsOutOfRangeBufferedInternal(handle HVoice, module uint32, messageBuffer *byte) int32 {
	return sceNgsVoiceGetParamsOutOfRangeBufferedInternal(handle, module, messageBuffer)
}

//go:linkname sceNgsVoiceInitInternal sceNgsVoiceInitInternal
func sceNgsVoiceInitInternal(handle HVoice, preset *VoicePreset, flags uint32) int32

func VoiceInitInternal(handle HVoice, preset *VoicePreset, flags uint32) int32 {
	return sceNgsVoiceInitInternal(handle, preset, flags)
}

//go:linkname sceNgsVoiceKeyOffInternal sceNgsVoiceKeyOffInternal
func sceNgsVoiceKeyOffInternal(handle HVoice) int32

func VoiceKeyOffInternal(handle HVoice) int32 { return sceNgsVoiceKeyOffInternal(handle) }

//go:linkname sceNgsVoiceKillInternal sceNgsVoiceKillInternal
func sceNgsVoiceKillInternal(handle HVoice) int32

func VoiceKillInternal(handle HVoice) int32 { return sceNgsVoiceKillInternal(handle) }

//go:linkname sceNgsVoicePauseInternal sceNgsVoicePauseInternal
func sceNgsVoicePauseInternal(handle HVoice) int32

func VoicePauseInternal(handle HVoice) int32 { return sceNgsVoicePauseInternal(handle) }

//go:linkname sceNgsVoicePlayInternal sceNgsVoicePlayInternal
func sceNgsVoicePlayInternal(handle HVoice) int32

func VoicePlayInternal(handle HVoice) int32 { return sceNgsVoicePlayInternal(handle) }

//go:linkname sceNgsVoiceResumeInternal sceNgsVoiceResumeInternal
func sceNgsVoiceResumeInternal(handle HVoice) int32

func VoiceResumeInternal(handle HVoice) int32 { return sceNgsVoiceResumeInternal(handle) }

//go:linkname sceNgsVoiceSetAllBypassesInternal sceNgsVoiceSetAllBypassesInternal
func sceNgsVoiceSetAllBypassesInternal(handle HVoice, bitflag uint32) int32

func VoiceSetAllBypassesInternal(handle HVoice, bitflag uint32) int32 {
	return sceNgsVoiceSetAllBypassesInternal(handle, bitflag)
}

//go:linkname sceNgsVoiceSetFinishedCallbackInternal sceNgsVoiceSetFinishedCallbackInternal
func sceNgsVoiceSetFinishedCallbackInternal(handle HVoice, callback CallbackFunc, userdata unsafe.Pointer) int32

func VoiceSetFinishedCallbackInternal(handle HVoice, callback CallbackFunc, userdata unsafe.Pointer) int32 {
	return sceNgsVoiceSetFinishedCallbackInternal(handle, callback, userdata)
}

//go:linkname sceNgsVoiceSetModuleCallbackInternal sceNgsVoiceSetModuleCallbackInternal
func sceNgsVoiceSetModuleCallbackInternal(handle HVoice, module uint32, callback ModuleCallbackFunc, callbackUserdata unsafe.Pointer) int32

func VoiceSetModuleCallbackInternal(handle HVoice, module uint32, callback ModuleCallbackFunc, callbackUserdata unsafe.Pointer) int32 {
	return sceNgsVoiceSetModuleCallbackInternal(handle, module, callback, callbackUserdata)
}

//go:linkname sceNgsVoiceSetPresetInternal sceNgsVoiceSetPresetInternal
func sceNgsVoiceSetPresetInternal(handle HVoice, preset *VoicePreset) int32

func VoiceSetPresetInternal(handle HVoice, preset *VoicePreset) int32 {
	return sceNgsVoiceSetPresetInternal(handle, preset)
}

//go:linkname sceNgsVoiceDefGetAtrac9VoiceInternal sceNgsVoiceDefGetAtrac9VoiceInternal
func sceNgsVoiceDefGetAtrac9VoiceInternal() *VoiceDefinition

func VoiceDefGetAtrac9VoiceInternal() *VoiceDefinition { return sceNgsVoiceDefGetAtrac9VoiceInternal() }

//go:linkname sceNgsVoiceDefGetCompressorBussInternal sceNgsVoiceDefGetCompressorBussInternal
func sceNgsVoiceDefGetCompressorBussInternal() *VoiceDefinition

func VoiceDefGetCompressorBussInternal() *VoiceDefinition {
	return sceNgsVoiceDefGetCompressorBussInternal()
}

//go:linkname sceNgsVoiceDefGetCompressorSideChainBussInternal sceNgsVoiceDefGetCompressorSideChainBussInternal
func sceNgsVoiceDefGetCompressorSideChainBussInternal() *VoiceDefinition

func VoiceDefGetCompressorSideChainBussInternal() *VoiceDefinition {
	return sceNgsVoiceDefGetCompressorSideChainBussInternal()
}

//go:linkname sceNgsVoiceDefGetDelayBussInternal sceNgsVoiceDefGetDelayBussInternal
func sceNgsVoiceDefGetDelayBussInternal() *VoiceDefinition

func VoiceDefGetDelayBussInternal() *VoiceDefinition { return sceNgsVoiceDefGetDelayBussInternal() }

//go:linkname sceNgsVoiceDefGetDistortionBussInternal sceNgsVoiceDefGetDistortionBussInternal
func sceNgsVoiceDefGetDistortionBussInternal() *VoiceDefinition

func VoiceDefGetDistortionBussInternal() *VoiceDefinition {
	return sceNgsVoiceDefGetDistortionBussInternal()
}

//go:linkname sceNgsVoiceDefGetEnvelopeBussInternal sceNgsVoiceDefGetEnvelopeBussInternal
func sceNgsVoiceDefGetEnvelopeBussInternal() *VoiceDefinition

func VoiceDefGetEnvelopeBussInternal() *VoiceDefinition {
	return sceNgsVoiceDefGetEnvelopeBussInternal()
}

//go:linkname sceNgsVoiceDefGetEqBussInternal sceNgsVoiceDefGetEqBussInternal
func sceNgsVoiceDefGetEqBussInternal() *VoiceDefinition

func VoiceDefGetEqBussInternal() *VoiceDefinition { return sceNgsVoiceDefGetEqBussInternal() }

//go:linkname sceNgsVoiceDefGetMasterBussInternal sceNgsVoiceDefGetMasterBussInternal
func sceNgsVoiceDefGetMasterBussInternal() *VoiceDefinition

func VoiceDefGetMasterBussInternal() *VoiceDefinition { return sceNgsVoiceDefGetMasterBussInternal() }

//go:linkname sceNgsVoiceDefGetMixerBussInternal sceNgsVoiceDefGetMixerBussInternal
func sceNgsVoiceDefGetMixerBussInternal() *VoiceDefinition

func VoiceDefGetMixerBussInternal() *VoiceDefinition { return sceNgsVoiceDefGetMixerBussInternal() }

//go:linkname sceNgsVoiceDefGetPauserBussInternal sceNgsVoiceDefGetPauserBussInternal
func sceNgsVoiceDefGetPauserBussInternal() *VoiceDefinition

func VoiceDefGetPauserBussInternal() *VoiceDefinition { return sceNgsVoiceDefGetPauserBussInternal() }

//go:linkname sceNgsVoiceDefGetPitchshiftBussInternal sceNgsVoiceDefGetPitchshiftBussInternal
func sceNgsVoiceDefGetPitchshiftBussInternal() *VoiceDefinition

func VoiceDefGetPitchshiftBussInternal() *VoiceDefinition {
	return sceNgsVoiceDefGetPitchshiftBussInternal()
}

//go:linkname sceNgsVoiceDefGetReverbBussInternal sceNgsVoiceDefGetReverbBussInternal
func sceNgsVoiceDefGetReverbBussInternal() *VoiceDefinition

func VoiceDefGetReverbBussInternal() *VoiceDefinition { return sceNgsVoiceDefGetReverbBussInternal() }

//go:linkname sceNgsVoiceDefGetSasEmuVoiceInternal sceNgsVoiceDefGetSasEmuVoiceInternal
func sceNgsVoiceDefGetSasEmuVoiceInternal() *VoiceDefinition

func VoiceDefGetSasEmuVoiceInternal() *VoiceDefinition { return sceNgsVoiceDefGetSasEmuVoiceInternal() }

//go:linkname sceNgsVoiceDefGetScreamVoiceAT9Internal sceNgsVoiceDefGetScreamVoiceAT9Internal
func sceNgsVoiceDefGetScreamVoiceAT9Internal() *VoiceDefinition

func VoiceDefGetScreamVoiceAT9Internal() *VoiceDefinition {
	return sceNgsVoiceDefGetScreamVoiceAT9Internal()
}

//go:linkname sceNgsVoiceDefGetScreamVoiceInternal sceNgsVoiceDefGetScreamVoiceInternal
func sceNgsVoiceDefGetScreamVoiceInternal() *VoiceDefinition

func VoiceDefGetScreamVoiceInternal() *VoiceDefinition { return sceNgsVoiceDefGetScreamVoiceInternal() }

//go:linkname sceNgsVoiceDefGetSimpleAtrac9VoiceInternal sceNgsVoiceDefGetSimpleAtrac9VoiceInternal
func sceNgsVoiceDefGetSimpleAtrac9VoiceInternal() *VoiceDefinition

func VoiceDefGetSimpleAtrac9VoiceInternal() *VoiceDefinition {
	return sceNgsVoiceDefGetSimpleAtrac9VoiceInternal()
}

//go:linkname sceNgsVoiceDefGetSimpleVoiceInternal sceNgsVoiceDefGetSimpleVoiceInternal
func sceNgsVoiceDefGetSimpleVoiceInternal() *VoiceDefinition

func VoiceDefGetSimpleVoiceInternal() *VoiceDefinition { return sceNgsVoiceDefGetSimpleVoiceInternal() }

//go:linkname sceNgsVoiceDefGetTemplate1Internal sceNgsVoiceDefGetTemplate1Internal
func sceNgsVoiceDefGetTemplate1Internal() *VoiceDefinition

func VoiceDefGetTemplate1Internal() *VoiceDefinition { return sceNgsVoiceDefGetTemplate1Internal() }
