//go:build vita

// Generated from psp2/ngs.h.
package ngs

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	OK                      ErrorCode = 0
	Error                   ErrorCode = 0x804a0001
	ErrorInvalidParam       ErrorCode = 0x804a0002
	ErrorInvalidAlignment   ErrorCode = 0x804a0003
	ErrorNotImpl            ErrorCode = 0x804a0004
	ErrorDependency         ErrorCode = 0x804a0005
	ErrorOutOfAssets        ErrorCode = 0x804a0006
	ErrorModuleNotAvail     ErrorCode = 0x804a0007
	ErrorResourceLocked     ErrorCode = 0x804a0008
	ErrorParamOutOfRange    ErrorCode = 0x804a0009
	ErrorInvalidVoiceType   ErrorCode = 0x804a000a
	ErrorSystemMismatch     ErrorCode = 0x804a000b
	ErrorInvalidHandle      ErrorCode = 0x804a000c
	ErrorSizeMismatch       ErrorCode = 0x804a000d
	ErrorPatchNotAvail      ErrorCode = 0x804a000e
	ErrorParamTypeMismatch  ErrorCode = 0x804a000f
	ErrorInvalidState       ErrorCode = 0x804a0010
	ErrorInternalAlloc      ErrorCode = 0x804a0011
	ErrorInternalProcessing ErrorCode = 0x804a0012
	ErrorInvalidBuffer      ErrorCode = 0x804a0013
)

const (
	SystemFlagCheckParams SystemFlag = 1
)

const (
	VoiceInitBase      VoiceInitFlag = 0
	VoiceInitRouting   VoiceInitFlag = 1
	VoiceInitPreset    VoiceInitFlag = 2
	VoiceInitCallbacks VoiceInitFlag = 4
	VoiceInitAll       VoiceInitFlag = 7
)

const (
	VoiceStateAvailable VoiceState = 0
	VoiceStateActive    VoiceState = 1
	VoiceStateFinalize  VoiceState = 4
	VoiceStateUnloading VoiceState = 8
	VoiceStatePending   VoiceState = 0x10
	VoiceStatePaused    VoiceState = 0x20
	VoiceStateKeyOff    VoiceState = 0x40
)

const (
	ModuleFlagNotBypassed ModuleBypassFlag = 0
	ModuleFlagBypassed    ModuleBypassFlag = 2
)

const (
	MaxSystemChannels int32 = 2
)

// VoiceDefinition is an opaque type matching struct SceNgsVoiceDefinition from psp2/ngs.h.
type VoiceDefinition struct{}

// BufferInfo matches SceNgsBufferInfo from psp2/ngs.h.
type BufferInfo struct {
	Data unsafe.Pointer
	Size common.Size
}

// SystemInitParams matches SceNgsSystemInitParams from psp2/ngs.h.
type SystemInitParams struct {
	MaxRacks    int32
	MaxVoices   int32
	Granularity int32
	SampleRate  int32
	Reserved    int32
}

// RackDescription matches SceNgsRackDescription from psp2/ngs.h.
type RackDescription struct {
	VoiceDefinition    *VoiceDefinition
	VoiceCount         int32
	ChannelsPerVoice   int32
	MaxPatchesPerInput int32
	PatchesPerOutput   int32
	UserData           unsafe.Pointer
}

// PatchSetupInfo matches SceNgsPatchSetupInfo from psp2/ngs.h.
type PatchSetupInfo struct {
	SourceVoice           HVoice
	SourceOutputIndex     int32
	SourceOutputSubIndex  int32
	DestinationVoice      HVoice
	DestinationInputIndex int32
}

// VoicePreset matches SceNgsVoicePreset from psp2/ngs.h.
type VoicePreset struct {
	NameOffset        int32
	NameLength        uint32
	PresetDataOffset  int32
	PresetDataSize    uint32
	BypassFlagsOffset int32
	BypassFlagsCount  uint32
}

// CallbackInfo matches SceNgsCallbackInfo from psp2/ngs.h.
type CallbackInfo struct {
	VoiceHandle     HVoice
	RackHandle      HRack
	ModuleID        ModuleID
	CallbackReason  uint32
	CallbackReason2 uint32
	CallbackPtr     unsafe.Pointer
	UserData        unsafe.Pointer
}

// ParamsDescriptor matches SceNgsParamsDescriptor from psp2/ngs.h.
type ParamsDescriptor struct {
	ID   ParamsID
	Size common.Size
}

// ErrorCode matches SceNgsErrorCode from psp2/ngs.h.
type ErrorCode uint32

// SystemFlag matches SceNgsSystemFlag from psp2/ngs.h.
type SystemFlag uint8

// VoiceInitFlag matches SceNgsVoiceInitFlag from psp2/ngs.h.
type VoiceInitFlag uint8

// VoiceState matches SceNgsVoiceState from psp2/ngs.h.
type VoiceState uint8

// ModuleBypassFlag matches SceNgsModuleBypassFlag from psp2/ngs.h.
type ModuleBypassFlag uint8

// AT9SkipBufferInfo matches SceNgsAT9SkipBufferInfo from psp2/ngs.h.
type AT9SkipBufferInfo struct {
	StartByteOffset int32
	NumBytes        int32
	StartSkip       int16
	EndSkip         int16
	IsSuperPacket   int32
}

// ModuleParamHeader matches SceNgsModuleParamHeader from psp2/ngs.h.
type ModuleParamHeader struct {
	ModuleIndex  int32
	ChannelIndex int32
}

// VolumeMatrix matches SceNgsVolumeMatrix from psp2/ngs.h.
type VolumeMatrix struct {
	Matrix [2][2]float32
}

// PatchRouteInfo matches SceNgsPatchRouteInfo from psp2/ngs.h.
type PatchRouteInfo struct {
	OutputChannels int32
	InputChannels  int32
	VolumeMatrix   VolumeMatrix
}

// VoiceInfo matches SceNgsVoiceInfo from psp2/ngs.h.
type VoiceInfo struct {
	VoiceState          uint32
	NumModules          uint32
	NumInputs           uint32
	NumOutputs          uint32
	NumPatchesPerOutput uint32
	UpdatePassed        uint32
}

// SulphaNgsConfig matches SceSulphaNgsConfig from psp2/ngs.h.
type SulphaNgsConfig struct {
	MaxNamedSamples    uint32
	APITraceBufferSize uint32
}

//go:linkname sceNgsAT9GetSectionDetails sceNgsAT9GetSectionDetails
func sceNgsAT9GetSectionDetails(startSampleOffset int32, numSamples int32, configData int32, aT9InfoBuffer *AT9SkipBufferInfo) int32

func AT9GetSectionDetails(startSampleOffset int32, numSamples int32, configData int32, aT9InfoBuffer *AT9SkipBufferInfo) int32 {
	return sceNgsAT9GetSectionDetails(startSampleOffset, numSamples, configData, aT9InfoBuffer)
}

//go:linkname sceNgsModuleGetNumPresets sceNgsModuleGetNumPresets
func sceNgsModuleGetNumPresets(systemHandle HSynSystem, moduleID ModuleID, numPresets *uint32) int32

func ModuleGetNumPresets(systemHandle HSynSystem, moduleID ModuleID, numPresets *uint32) int32 {
	return sceNgsModuleGetNumPresets(systemHandle, moduleID, numPresets)
}

//go:linkname sceNgsModuleGetPreset sceNgsModuleGetPreset
func sceNgsModuleGetPreset(systemHandle HSynSystem, moduleID ModuleID, presetIndex uint32, paramsBuffer *BufferInfo) int32

func ModuleGetPreset(systemHandle HSynSystem, moduleID ModuleID, presetIndex uint32, paramsBuffer *BufferInfo) int32 {
	return sceNgsModuleGetPreset(systemHandle, moduleID, presetIndex, paramsBuffer)
}

//go:linkname sceNgsPatchCreateRouting sceNgsPatchCreateRouting
func sceNgsPatchCreateRouting(patchInfo *PatchSetupInfo, patchHandle *HPatch) int32

func PatchCreateRouting(patchInfo *PatchSetupInfo, patchHandle *HPatch) int32 {
	return sceNgsPatchCreateRouting(patchInfo, patchHandle)
}

//go:linkname sceNgsPatchGetInfo sceNgsPatchGetInfo
func sceNgsPatchGetInfo(patchHandle HPatch, routeInfo *PatchRouteInfo, setup *PatchSetupInfo) int32

func PatchGetInfo(patchHandle HPatch, routeInfo *PatchRouteInfo, setup *PatchSetupInfo) int32 {
	return sceNgsPatchGetInfo(patchHandle, routeInfo, setup)
}

//go:linkname sceNgsPatchRemoveRouting sceNgsPatchRemoveRouting
func sceNgsPatchRemoveRouting(patchHandle HPatch) int32

func PatchRemoveRouting(patchHandle HPatch) int32 { return sceNgsPatchRemoveRouting(patchHandle) }

//go:linkname sceNgsRackGetRequiredMemorySize sceNgsRackGetRequiredMemorySize
func sceNgsRackGetRequiredMemorySize(systemHandle HSynSystem, rackDesc *RackDescription, size *common.Size) int32

func RackGetRequiredMemorySize(systemHandle HSynSystem, rackDesc *RackDescription, size *common.Size) int32 {
	return sceNgsRackGetRequiredMemorySize(systemHandle, rackDesc, size)
}

//go:linkname sceNgsRackGetVoiceHandle sceNgsRackGetVoiceHandle
func sceNgsRackGetVoiceHandle(rackHandle HRack, index uint32, voiceHandle *HVoice) int32

func RackGetVoiceHandle(rackHandle HRack, index uint32, voiceHandle *HVoice) int32 {
	return sceNgsRackGetVoiceHandle(rackHandle, index, voiceHandle)
}

//go:linkname sceNgsRackInit sceNgsRackInit
func sceNgsRackInit(systemHandle HSynSystem, rackBuffer *BufferInfo, rackDesc *RackDescription, rackHandle *HRack) int32

func RackInit(systemHandle HSynSystem, rackBuffer *BufferInfo, rackDesc *RackDescription, rackHandle *HRack) int32 {
	return sceNgsRackInit(systemHandle, rackBuffer, rackDesc, rackHandle)
}

//go:linkname sceNgsRackRelease sceNgsRackRelease
func sceNgsRackRelease(rackHandle HRack, callbackFuncPtr RackReleaseCallbackFunc) int32

func RackRelease(rackHandle HRack, callbackFuncPtr RackReleaseCallbackFunc) int32 {
	return sceNgsRackRelease(rackHandle, callbackFuncPtr)
}

//go:linkname sceNgsRackSetParamErrorCallback sceNgsRackSetParamErrorCallback
func sceNgsRackSetParamErrorCallback(rackHandle HRack, callbackFuncPtr ParamsErrorCallbackFunc) int32

func RackSetParamErrorCallback(rackHandle HRack, callbackFuncPtr ParamsErrorCallbackFunc) int32 {
	return sceNgsRackSetParamErrorCallback(rackHandle, callbackFuncPtr)
}

//go:linkname sceNgsSystemGetRequiredMemorySize sceNgsSystemGetRequiredMemorySize
func sceNgsSystemGetRequiredMemorySize(synthParams *SystemInitParams, size *common.Size) int32

func SystemGetRequiredMemorySize(synthParams *SystemInitParams, size *common.Size) int32 {
	return sceNgsSystemGetRequiredMemorySize(synthParams, size)
}

//go:linkname sceNgsSystemInit sceNgsSystemInit
func sceNgsSystemInit(synthSysMemory unsafe.Pointer, memSize common.Size, synthParams *SystemInitParams, systemHandle *HSynSystem) int32

func SystemInit(synthSysMemory unsafe.Pointer, memSize common.Size, synthParams *SystemInitParams, systemHandle *HSynSystem) int32 {
	return sceNgsSystemInit(synthSysMemory, memSize, synthParams, systemHandle)
}

//go:linkname sceNgsSystemLock sceNgsSystemLock
func sceNgsSystemLock(systemHandle HSynSystem) int32

func SystemLock(systemHandle HSynSystem) int32 { return sceNgsSystemLock(systemHandle) }

//go:linkname sceNgsSystemRelease sceNgsSystemRelease
func sceNgsSystemRelease(systemHandle HSynSystem) int32

func SystemRelease(systemHandle HSynSystem) int32 { return sceNgsSystemRelease(systemHandle) }

//go:linkname sceNgsSystemSetFlags sceNgsSystemSetFlags
func sceNgsSystemSetFlags(systemHandle HSynSystem, systemFlags uint32) int32

func SystemSetFlags(systemHandle HSynSystem, systemFlags uint32) int32 {
	return sceNgsSystemSetFlags(systemHandle, systemFlags)
}

//go:linkname sceNgsSystemSetParamErrorCallback sceNgsSystemSetParamErrorCallback
func sceNgsSystemSetParamErrorCallback(systemHandle HSynSystem, callbackFuncPtr ParamsErrorCallbackFunc) int32

func SystemSetParamErrorCallback(systemHandle HSynSystem, callbackFuncPtr ParamsErrorCallbackFunc) int32 {
	return sceNgsSystemSetParamErrorCallback(systemHandle, callbackFuncPtr)
}

//go:linkname sceNgsSystemUnlock sceNgsSystemUnlock
func sceNgsSystemUnlock(systemHandle HSynSystem) int32

func SystemUnlock(systemHandle HSynSystem) int32 { return sceNgsSystemUnlock(systemHandle) }

//go:linkname sceNgsSystemUpdate sceNgsSystemUpdate
func sceNgsSystemUpdate(systemHandle HSynSystem) int32

func SystemUpdate(systemHandle HSynSystem) int32 { return sceNgsSystemUpdate(systemHandle) }

//go:linkname sceNgsVoiceBypassModule sceNgsVoiceBypassModule
func sceNgsVoiceBypassModule(voiceHandle HVoice, module uint32, bypassFlag uint32) int32

func VoiceBypassModule(voiceHandle HVoice, module uint32, bypassFlag uint32) int32 {
	return sceNgsVoiceBypassModule(voiceHandle, module, bypassFlag)
}

//go:linkname sceNgsVoiceDefGetAtrac9Voice sceNgsVoiceDefGetAtrac9Voice
func sceNgsVoiceDefGetAtrac9Voice() *VoiceDefinition

func VoiceDefGetAtrac9Voice() *VoiceDefinition { return sceNgsVoiceDefGetAtrac9Voice() }

//go:linkname sceNgsVoiceDefGetCompressorBuss sceNgsVoiceDefGetCompressorBuss
func sceNgsVoiceDefGetCompressorBuss() *VoiceDefinition

func VoiceDefGetCompressorBuss() *VoiceDefinition { return sceNgsVoiceDefGetCompressorBuss() }

//go:linkname sceNgsVoiceDefGetCompressorSideChainBuss sceNgsVoiceDefGetCompressorSideChainBuss
func sceNgsVoiceDefGetCompressorSideChainBuss() *VoiceDefinition

func VoiceDefGetCompressorSideChainBuss() *VoiceDefinition {
	return sceNgsVoiceDefGetCompressorSideChainBuss()
}

//go:linkname sceNgsVoiceDefGetDelayBuss sceNgsVoiceDefGetDelayBuss
func sceNgsVoiceDefGetDelayBuss() *VoiceDefinition

func VoiceDefGetDelayBuss() *VoiceDefinition { return sceNgsVoiceDefGetDelayBuss() }

//go:linkname sceNgsVoiceDefGetDistortionBuss sceNgsVoiceDefGetDistortionBuss
func sceNgsVoiceDefGetDistortionBuss() *VoiceDefinition

func VoiceDefGetDistortionBuss() *VoiceDefinition { return sceNgsVoiceDefGetDistortionBuss() }

//go:linkname sceNgsVoiceDefGetEnvelopeBuss sceNgsVoiceDefGetEnvelopeBuss
func sceNgsVoiceDefGetEnvelopeBuss() *VoiceDefinition

func VoiceDefGetEnvelopeBuss() *VoiceDefinition { return sceNgsVoiceDefGetEnvelopeBuss() }

//go:linkname sceNgsVoiceDefGetEqBuss sceNgsVoiceDefGetEqBuss
func sceNgsVoiceDefGetEqBuss() *VoiceDefinition

func VoiceDefGetEqBuss() *VoiceDefinition { return sceNgsVoiceDefGetEqBuss() }

//go:linkname sceNgsVoiceDefGetMasterBuss sceNgsVoiceDefGetMasterBuss
func sceNgsVoiceDefGetMasterBuss() *VoiceDefinition

func VoiceDefGetMasterBuss() *VoiceDefinition { return sceNgsVoiceDefGetMasterBuss() }

//go:linkname sceNgsVoiceDefGetMixerBuss sceNgsVoiceDefGetMixerBuss
func sceNgsVoiceDefGetMixerBuss() *VoiceDefinition

func VoiceDefGetMixerBuss() *VoiceDefinition { return sceNgsVoiceDefGetMixerBuss() }

//go:linkname sceNgsVoiceDefGetPauserBuss sceNgsVoiceDefGetPauserBuss
func sceNgsVoiceDefGetPauserBuss() *VoiceDefinition

func VoiceDefGetPauserBuss() *VoiceDefinition { return sceNgsVoiceDefGetPauserBuss() }

//go:linkname sceNgsVoiceDefGetPitchShiftBuss sceNgsVoiceDefGetPitchShiftBuss
func sceNgsVoiceDefGetPitchShiftBuss() *VoiceDefinition

func VoiceDefGetPitchShiftBuss() *VoiceDefinition { return sceNgsVoiceDefGetPitchShiftBuss() }

//go:linkname sceNgsVoiceDefGetReverbBuss sceNgsVoiceDefGetReverbBuss
func sceNgsVoiceDefGetReverbBuss() *VoiceDefinition

func VoiceDefGetReverbBuss() *VoiceDefinition { return sceNgsVoiceDefGetReverbBuss() }

//go:linkname sceNgsVoiceDefGetSasEmuVoice sceNgsVoiceDefGetSasEmuVoice
func sceNgsVoiceDefGetSasEmuVoice() *VoiceDefinition

func VoiceDefGetSasEmuVoice() *VoiceDefinition { return sceNgsVoiceDefGetSasEmuVoice() }

//go:linkname sceNgsVoiceDefGetScreamAtrac9Voice sceNgsVoiceDefGetScreamAtrac9Voice
func sceNgsVoiceDefGetScreamAtrac9Voice() *VoiceDefinition

func VoiceDefGetScreamAtrac9Voice() *VoiceDefinition { return sceNgsVoiceDefGetScreamAtrac9Voice() }

//go:linkname sceNgsVoiceDefGetScreamVoice sceNgsVoiceDefGetScreamVoice
func sceNgsVoiceDefGetScreamVoice() *VoiceDefinition

func VoiceDefGetScreamVoice() *VoiceDefinition { return sceNgsVoiceDefGetScreamVoice() }

//go:linkname sceNgsVoiceDefGetSimpleAtrac9Voice sceNgsVoiceDefGetSimpleAtrac9Voice
func sceNgsVoiceDefGetSimpleAtrac9Voice() *VoiceDefinition

func VoiceDefGetSimpleAtrac9Voice() *VoiceDefinition { return sceNgsVoiceDefGetSimpleAtrac9Voice() }

//go:linkname sceNgsVoiceDefGetSimpleVoice sceNgsVoiceDefGetSimpleVoice
func sceNgsVoiceDefGetSimpleVoice() *VoiceDefinition

func VoiceDefGetSimpleVoice() *VoiceDefinition { return sceNgsVoiceDefGetSimpleVoice() }

//go:linkname sceNgsVoiceDefGetTemplate1 sceNgsVoiceDefGetTemplate1
func sceNgsVoiceDefGetTemplate1() *VoiceDefinition

func VoiceDefGetTemplate1() *VoiceDefinition { return sceNgsVoiceDefGetTemplate1() }

//go:linkname sceNgsVoiceGetInfo sceNgsVoiceGetInfo
func sceNgsVoiceGetInfo(voiceHandle HVoice, info *VoiceInfo) int32

func VoiceGetInfo(voiceHandle HVoice, info *VoiceInfo) int32 {
	return sceNgsVoiceGetInfo(voiceHandle, info)
}

//go:linkname sceNgsVoiceGetModuleBypass sceNgsVoiceGetModuleBypass
func sceNgsVoiceGetModuleBypass(voiceHandle HVoice, module uint32, bypassFlag *uint32) int32

func VoiceGetModuleBypass(voiceHandle HVoice, module uint32, bypassFlag *uint32) int32 {
	return sceNgsVoiceGetModuleBypass(voiceHandle, module, bypassFlag)
}

//go:linkname sceNgsVoiceGetModuleType sceNgsVoiceGetModuleType
func sceNgsVoiceGetModuleType(voiceHandle HVoice, module uint32, moduleType *ModuleID) int32

func VoiceGetModuleType(voiceHandle HVoice, module uint32, moduleType *ModuleID) int32 {
	return sceNgsVoiceGetModuleType(voiceHandle, module, moduleType)
}

//go:linkname sceNgsVoiceGetOutputPatch sceNgsVoiceGetOutputPatch
func sceNgsVoiceGetOutputPatch(voiceHandle HVoice, outputIndex int32, subIndex int32, patchHandle *HPatch) int32

func VoiceGetOutputPatch(voiceHandle HVoice, outputIndex int32, subIndex int32, patchHandle *HPatch) int32 {
	return sceNgsVoiceGetOutputPatch(voiceHandle, outputIndex, subIndex, patchHandle)
}

//go:linkname sceNgsVoiceGetParamsOutOfRange sceNgsVoiceGetParamsOutOfRange
func sceNgsVoiceGetParamsOutOfRange(voiceHandle HVoice, module uint32, messageBuffer *byte) int32

func VoiceGetParamsOutOfRange(voiceHandle HVoice, module uint32, messageBuffer *byte) int32 {
	return sceNgsVoiceGetParamsOutOfRange(voiceHandle, module, messageBuffer)
}

//go:linkname sceNgsVoiceGetStateData sceNgsVoiceGetStateData
func sceNgsVoiceGetStateData(voiceHandle HVoice, module uint32, memory unsafe.Pointer, memSize common.Size) int32

func VoiceGetStateData(voiceHandle HVoice, module uint32, memory unsafe.Pointer, memSize common.Size) int32 {
	return sceNgsVoiceGetStateData(voiceHandle, module, memory, memSize)
}

//go:linkname sceNgsVoiceInit sceNgsVoiceInit
func sceNgsVoiceInit(voiceHandle HVoice, preset *VoicePreset, initFlags uint32) int32

func VoiceInit(voiceHandle HVoice, preset *VoicePreset, initFlags uint32) int32 {
	return sceNgsVoiceInit(voiceHandle, preset, initFlags)
}

//go:linkname sceNgsVoiceKeyOff sceNgsVoiceKeyOff
func sceNgsVoiceKeyOff(voiceHandle HVoice) int32

func VoiceKeyOff(voiceHandle HVoice) int32 { return sceNgsVoiceKeyOff(voiceHandle) }

//go:linkname sceNgsVoiceKill sceNgsVoiceKill
func sceNgsVoiceKill(voiceHandle HVoice) int32

func VoiceKill(voiceHandle HVoice) int32 { return sceNgsVoiceKill(voiceHandle) }

//go:linkname sceNgsVoiceLockParams sceNgsVoiceLockParams
func sceNgsVoiceLockParams(voiceHandle HVoice, module uint32, paramsInterfaceID ParamsID, paramsBuffer *BufferInfo) int32

func VoiceLockParams(voiceHandle HVoice, module uint32, paramsInterfaceID ParamsID, paramsBuffer *BufferInfo) int32 {
	return sceNgsVoiceLockParams(voiceHandle, module, paramsInterfaceID, paramsBuffer)
}

//go:linkname sceNgsVoicePatchSetVolume sceNgsVoicePatchSetVolume
func sceNgsVoicePatchSetVolume(patchHandle HPatch, outputChannel int32, inputChannel int32, volume float32) int32

func VoicePatchSetVolume(patchHandle HPatch, outputChannel int32, inputChannel int32, volume float32) int32 {
	return sceNgsVoicePatchSetVolume(patchHandle, outputChannel, inputChannel, volume)
}

//go:linkname sceNgsVoicePatchSetVolumes sceNgsVoicePatchSetVolumes
func sceNgsVoicePatchSetVolumes(patchHandle HPatch, outputChannel int32, volumes *float32, volumeCount int32) int32

func VoicePatchSetVolumes(patchHandle HPatch, outputChannel int32, volumes *float32, volumeCount int32) int32 {
	return sceNgsVoicePatchSetVolumes(patchHandle, outputChannel, volumes, volumeCount)
}

//go:linkname sceNgsVoicePatchSetVolumesMatrix sceNgsVoicePatchSetVolumesMatrix
func sceNgsVoicePatchSetVolumesMatrix(patchHandle HPatch, matrix *VolumeMatrix) int32

func VoicePatchSetVolumesMatrix(patchHandle HPatch, matrix *VolumeMatrix) int32 {
	return sceNgsVoicePatchSetVolumesMatrix(patchHandle, matrix)
}

//go:linkname sceNgsVoicePause sceNgsVoicePause
func sceNgsVoicePause(voiceHandle HVoice) int32

func VoicePause(voiceHandle HVoice) int32 { return sceNgsVoicePause(voiceHandle) }

//go:linkname sceNgsVoicePlay sceNgsVoicePlay
func sceNgsVoicePlay(voiceHandle HVoice) int32

func VoicePlay(voiceHandle HVoice) int32 { return sceNgsVoicePlay(voiceHandle) }

//go:linkname sceNgsVoiceResume sceNgsVoiceResume
func sceNgsVoiceResume(voiceHandle HVoice) int32

func VoiceResume(voiceHandle HVoice) int32 { return sceNgsVoiceResume(voiceHandle) }

//go:linkname sceNgsVoiceSetFinishedCallback sceNgsVoiceSetFinishedCallback
func sceNgsVoiceSetFinishedCallback(voiceHandle HVoice, callbackFuncPtr CallbackFunc, userData unsafe.Pointer) int32

func VoiceSetFinishedCallback(voiceHandle HVoice, callbackFuncPtr CallbackFunc, userData unsafe.Pointer) int32 {
	return sceNgsVoiceSetFinishedCallback(voiceHandle, callbackFuncPtr, userData)
}

//go:linkname sceNgsVoiceSetModuleCallback sceNgsVoiceSetModuleCallback
func sceNgsVoiceSetModuleCallback(voiceHandle HVoice, module uint32, callbackFuncPtr ModuleCallbackFunc, userData unsafe.Pointer) int32

func VoiceSetModuleCallback(voiceHandle HVoice, module uint32, callbackFuncPtr ModuleCallbackFunc, userData unsafe.Pointer) int32 {
	return sceNgsVoiceSetModuleCallback(voiceHandle, module, callbackFuncPtr, userData)
}

//go:linkname sceNgsVoiceSetParamsBlock sceNgsVoiceSetParamsBlock
func sceNgsVoiceSetParamsBlock(voiceHandle HVoice, paramData *ModuleParamHeader, size common.Size, errorCount *int32) int32

func VoiceSetParamsBlock(voiceHandle HVoice, paramData *ModuleParamHeader, size common.Size, errorCount *int32) int32 {
	return sceNgsVoiceSetParamsBlock(voiceHandle, paramData, size, errorCount)
}

//go:linkname sceNgsVoiceSetPreset sceNgsVoiceSetPreset
func sceNgsVoiceSetPreset(voiceHandle HVoice, voicePreset *VoicePreset) int32

func VoiceSetPreset(voiceHandle HVoice, voicePreset *VoicePreset) int32 {
	return sceNgsVoiceSetPreset(voiceHandle, voicePreset)
}

//go:linkname sceNgsVoiceUnlockParams sceNgsVoiceUnlockParams
func sceNgsVoiceUnlockParams(voiceHandle HVoice, module uint32) int32

func VoiceUnlockParams(voiceHandle HVoice, module uint32) int32 {
	return sceNgsVoiceUnlockParams(voiceHandle, module)
}

//go:linkname sceSulphaNgsGetDefaultConfig sceSulphaNgsGetDefaultConfig
func sceSulphaNgsGetDefaultConfig(config *SulphaNgsConfig) int32

func SulphaNgsGetDefaultConfig(config *SulphaNgsConfig) int32 {
	return sceSulphaNgsGetDefaultConfig(config)
}

//go:linkname sceSulphaNgsGetNeededMemory sceSulphaNgsGetNeededMemory
func sceSulphaNgsGetNeededMemory(config *SulphaNgsConfig, sizeInBytes *common.Size) int32

func SulphaNgsGetNeededMemory(config *SulphaNgsConfig, sizeInBytes *common.Size) int32 {
	return sceSulphaNgsGetNeededMemory(config, sizeInBytes)
}

//go:linkname sceSulphaNgsInit sceSulphaNgsInit
func sceSulphaNgsInit(config *SulphaNgsConfig, buffer unsafe.Pointer, sizeInBytes common.Size) int32

func SulphaNgsInit(config *SulphaNgsConfig, buffer unsafe.Pointer, sizeInBytes common.Size) int32 {
	return sceSulphaNgsInit(config, buffer, sizeInBytes)
}

//go:linkname sceSulphaNgsSetRackName sceSulphaNgsSetRackName
func sceSulphaNgsSetRackName(rackHandle HRack, name *byte) int32

func SulphaNgsSetRackName(rackHandle HRack, name *byte) int32 {
	return sceSulphaNgsSetRackName(rackHandle, name)
}

//go:linkname sceSulphaNgsSetSampleName sceSulphaNgsSetSampleName
func sceSulphaNgsSetSampleName(location unsafe.Pointer, length common.Size, name *byte) int32

func SulphaNgsSetSampleName(location unsafe.Pointer, length common.Size, name *byte) int32 {
	return sceSulphaNgsSetSampleName(location, length, name)
}

//go:linkname sceSulphaNgsSetSynthName sceSulphaNgsSetSynthName
func sceSulphaNgsSetSynthName(synthHandle HSynSystem, name *byte) int32

func SulphaNgsSetSynthName(synthHandle HSynSystem, name *byte) int32 {
	return sceSulphaNgsSetSynthName(synthHandle, name)
}

//go:linkname sceSulphaNgsSetVoiceName sceSulphaNgsSetVoiceName
func sceSulphaNgsSetVoiceName(voiceHandle HVoice, name *byte) int32

func SulphaNgsSetVoiceName(voiceHandle HVoice, name *byte) int32 {
	return sceSulphaNgsSetVoiceName(voiceHandle, name)
}

//go:linkname sceSulphaNgsShutdown sceSulphaNgsShutdown
func sceSulphaNgsShutdown() int32

func SulphaNgsShutdown() int32 { return sceSulphaNgsShutdown() }

//go:linkname sceSulphaNgsTrace sceSulphaNgsTrace
func sceSulphaNgsTrace(message *byte) int32

func SulphaNgsTrace(message *byte) int32 { return sceSulphaNgsTrace(message) }
