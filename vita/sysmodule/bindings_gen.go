//go:build vita

// Generated from psp2/sysmodule.h.
package sysmodule

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	Loaded            ErrorCode = 0
	ErrorInvalidValue ErrorCode = 0x805a1000
	ErrorUnloaded     ErrorCode = 0x805a1001
	ErrorFatal        ErrorCode = 0x805a10ff
)

const (
	Invalid           ModuleId = 0
	Net               ModuleId = 1
	HTTP              ModuleId = 2
	SSL               ModuleId = 3
	HTTPS             ModuleId = 4
	Perf              ModuleId = 5
	Fiber             ModuleId = 6
	Ult               ModuleId = 7
	Dbg               ModuleId = 8
	RazorCapture      ModuleId = 9
	RazorHud          ModuleId = 10
	Ngs               ModuleId = 11
	Sulpha            ModuleId = 12
	Sas               ModuleId = 13
	Pgf               ModuleId = 14
	Apputil           ModuleId = 15
	Fios2             ModuleId = 0x10
	IME               ModuleId = 0x11
	NPBasic           ModuleId = 0x12
	SystemGesture     ModuleId = 0x13
	Location          ModuleId = 0x14
	NP                ModuleId = 0x15
	PhotoExport       ModuleId = 0x16
	XML               ModuleId = 0x17
	NPCommerce2       ModuleId = 0x18
	NPUtility         ModuleId = 0x19
	Voice             ModuleId = 0x1a
	Voiceqos          ModuleId = 0x1b
	NPMatching2       ModuleId = 0x1c
	ScreenShot        ModuleId = 0x1d
	NPScoreRanking    ModuleId = 0x1e
	Sqlite            ModuleId = 0x1f
	TriggerUtil       ModuleId = 0x20
	Rudp              ModuleId = 0x21
	CodecenginePerf   ModuleId = 0x22
	Livearea          ModuleId = 0x23
	NPActivity        ModuleId = 0x24
	NPTrophy          ModuleId = 0x25
	NPMessage         ModuleId = 0x26
	ShutterSound      ModuleId = 0x27
	Clipboard         ModuleId = 0x28
	NPParty           ModuleId = 0x29
	NetAdhocMatching  ModuleId = 0x2a
	NearUtil          ModuleId = 0x2b
	NPTus             ModuleId = 0x2c
	Mp4               ModuleId = 0x2d
	Aacenc            ModuleId = 0x2e
	Handwriting       ModuleId = 0x2f
	Atrac             ModuleId = 0x30
	NPSnsFacebook     ModuleId = 0x31
	VideoExport       ModuleId = 0x32
	NotificationUtil  ModuleId = 0x33
	BgAppUtil         ModuleId = 0x34
	IncomingDialog    ModuleId = 0x35
	Ipmi              ModuleId = 0x36
	Audiocodec        ModuleId = 0x37
	Face              ModuleId = 0x38
	Smart             ModuleId = 0x39
	Marlin            ModuleId = 0x3a
	MarlinDownloader  ModuleId = 0x3b
	MarlinAppLib      ModuleId = 0x3c
	TelephonyUtil     ModuleId = 0x3d
	Shacccg           ModuleId = 0x3e
	MonoBridge        ModuleId = 0x3f
	Mono              ModuleId = 0x40
	PSM               ModuleId = 0x41
	PSMDevagent       ModuleId = 0x42
	PspnetAdhoc       ModuleId = 0x43
	DtcpIP            ModuleId = 0x44
	VideoSearchEmpr   ModuleId = 0x45
	NPSignaling       ModuleId = 0x46
	Beisobmf          ModuleId = 0x47
	Bemp2Sys          ModuleId = 0x48
	MusicExport       ModuleId = 0x49
	NearDialogUtil    ModuleId = 0x4a
	LocationExtension ModuleId = 0x4b
	Avplayer          ModuleId = 0x4c
	GameUpdate        ModuleId = 0x4d
	MailAPI           ModuleId = 0x4e
	TeleportClient    ModuleId = 0x4f
	TeleportServer    ModuleId = 0x50
	MP4Recorder       ModuleId = 0x51
	ApputilExt        ModuleId = 0x52
	NPWebapi          ModuleId = 0x53
	Avcdec            ModuleId = 0x54
	JSON              ModuleId = 0x55
)

const (
	InternalJPEGEncArm           InternalModuleId = 0x80000001
	InternalAudiocodec           InternalModuleId = 0x80000002
	InternalJPEGArm              InternalModuleId = 0x80000003
	InternalG729                 InternalModuleId = 0x80000004
	InternalBxce                 InternalModuleId = 0x80000005
	InternalIniFileProcessor     InternalModuleId = 0x80000006
	InternalNPActivityNet        InternalModuleId = 0x80000007
	InternalPaf                  InternalModuleId = 0x80000008
	InternalSqliteVSH            InternalModuleId = 0x80000009
	InternalDbutil               InternalModuleId = 0x8000000a
	InternalActivityDB           InternalModuleId = 0x8000000b
	InternalCommonGuiDialog      InternalModuleId = 0x8000000c
	InternalStoreCheckout        InternalModuleId = 0x8000000d
	InternalIMEDialog            InternalModuleId = 0x8000000e
	InternalPhotoImportDialog    InternalModuleId = 0x8000000f
	InternalPhotoReviewDialog    InternalModuleId = 0x80000010
	InternalCheckoutDialog       InternalModuleId = 0x80000011
	InternalCommonDialogMain     InternalModuleId = 0x80000012
	InternalMsgDialog            InternalModuleId = 0x80000013
	InternalNetCheckDialog       InternalModuleId = 0x80000014
	InternalSavedataDialog       InternalModuleId = 0x80000015
	InternalNPMessageDialog      InternalModuleId = 0x80000016
	InternalTrophySetupDialog    InternalModuleId = 0x80000017
	InternalFriendListDialog     InternalModuleId = 0x80000018
	InternalNearProfile          InternalModuleId = 0x8000001a
	InternalNPFriendPrivacyLevel InternalModuleId = 0x8000001b
	InternalNPCommerce2          InternalModuleId = 0x8000001d
	InternalNPKdc                InternalModuleId = 0x8000001e
	InternalMusicExport          InternalModuleId = 0x8000001f
	InternalVideoExport          InternalModuleId = 0x80000020
	InternalNPMessageDialogImpl  InternalModuleId = 0x80000021
	InternalNPMessageContacts    InternalModuleId = 0x80000022
	InternalDBRecoveryUtility    InternalModuleId = 0x80000023
	InternalPromoterUtil         InternalModuleId = 0x80000024
	InternalPartyMemberList      InternalModuleId = 0x80000026
	InternalUlt                  InternalModuleId = 0x80000025
	InternalDRMPSMKdc            InternalModuleId = 0x80000027
	InternalLocationInternal     InternalModuleId = 0x80000028
	InternalLocationFactory      InternalModuleId = 0x80000029
)

// ErrorCode matches SceSysmoduleErrorCode from psp2/sysmodule.h.
type ErrorCode uint32

// ModuleId matches SceSysmoduleModuleId from psp2/sysmodule.h.
type ModuleId uint8

// InternalModuleId matches SceSysmoduleInternalModuleId from psp2/sysmodule.h.
type InternalModuleId uint32

// Opt matches SceSysmoduleOpt from psp2/sysmodule.h.
type Opt struct {
	Flags  int32
	Result *int32
	Unused [2]int32
}

//go:linkname sceSysmoduleUnloadModule sceSysmoduleUnloadModule
func sceSysmoduleUnloadModule(id ModuleId) int32

func UnloadModule(id ModuleId) int32 { return sceSysmoduleUnloadModule(id) }

//go:linkname sceSysmoduleIsLoaded sceSysmoduleIsLoaded
func sceSysmoduleIsLoaded(id ModuleId) int32

func IsLoaded(id ModuleId) int32 { return sceSysmoduleIsLoaded(id) }

//go:linkname sceSysmoduleLoadModuleInternal sceSysmoduleLoadModuleInternal
func sceSysmoduleLoadModuleInternal(id InternalModuleId) int32

func LoadModuleInternal(id InternalModuleId) int32 { return sceSysmoduleLoadModuleInternal(id) }

//go:linkname sceSysmoduleUnloadModuleInternal sceSysmoduleUnloadModuleInternal
func sceSysmoduleUnloadModuleInternal(id InternalModuleId) int32

func UnloadModuleInternal(id InternalModuleId) int32 { return sceSysmoduleUnloadModuleInternal(id) }

//go:linkname sceSysmoduleIsLoadedInternal sceSysmoduleIsLoadedInternal
func sceSysmoduleIsLoadedInternal(id InternalModuleId) int32

func IsLoadedInternal(id InternalModuleId) int32 { return sceSysmoduleIsLoadedInternal(id) }

//go:linkname sceSysmoduleLoadModuleInternalWithArg sceSysmoduleLoadModuleInternalWithArg
func sceSysmoduleLoadModuleInternalWithArg(id InternalModuleId, args common.Size, argp unsafe.Pointer, option *Opt) int32

func LoadModuleInternalWithArg(id InternalModuleId, args common.Size, argp unsafe.Pointer, option *Opt) int32 {
	return sceSysmoduleLoadModuleInternalWithArg(id, args, argp, option)
}

//go:linkname sceSysmoduleUnloadModuleInternalWithArg sceSysmoduleUnloadModuleInternalWithArg
func sceSysmoduleUnloadModuleInternalWithArg(id InternalModuleId, args common.Size, argp unsafe.Pointer, option *Opt) int32

func UnloadModuleInternalWithArg(id InternalModuleId, args common.Size, argp unsafe.Pointer, option *Opt) int32 {
	return sceSysmoduleUnloadModuleInternalWithArg(id, args, argp, option)
}
