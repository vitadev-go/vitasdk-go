//go:build vita

// Generated from psp2/netcheck_dialog.h.
package netcheck_dialog

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common_dialog"
	"github.com/vitadev-go/vitasdk-go/vita/net"
	"github.com/vitadev-go/vitasdk-go/vita/np"
	"github.com/vitadev-go/vitasdk-go/vita/pspnet_adhocctl"
)

const (
	ErrorParam                 NetCheckDialoErrorCode = 0x80100c01
	ErrorInvalidMode           NetCheckDialoErrorCode = 0x80100c02
	ErrorLackOfLibhttpPoolSize NetCheckDialoErrorCode = 0x80100c03
	ErrorLackOfLibsslPoolSize  NetCheckDialoErrorCode = 0x80100c04
	ErrorLatestPatchPkgExist   NetCheckDialoErrorCode = 0x80100c05
	ErrorSignOut               NetCheckDialoErrorCode = 0x80100c06
	ErrorInvalidPspadhocParam  NetCheckDialoErrorCode = 0x80100c07
	ErrorInvalidTimeoutParam   NetCheckDialoErrorCode = 0x80100c08
	ErrorPSNAgeRestriction     NetCheckDialoErrorCode = 0x80100c09
)

const (
	ModeInvalid        Mode = 0
	ModeAdhocConn      Mode = 1
	ModePSN            Mode = 2
	ModePSNOnline      Mode = 3
	ModePs3Connect     Mode = 4
	ModePSPAdhocConn   Mode = 5
	ModePSPAdhocCreate Mode = 6
	ModePSPAdhocJoin   Mode = 7
)

const (
	Ps3ConnectActionEnter PS3ConnectAction = 0
	Ps3ConnectActionLeave PS3ConnectAction = 1
)

// NetCheckDialoErrorCode matches SceNetCheckDialoErrorCode from psp2/netcheck_dialog.h.
type NetCheckDialoErrorCode uint32

// Mode matches SceNetCheckDialogMode from psp2/netcheck_dialog.h.
type Mode uint8

// PS3ConnectAction matches SceNetCheckDialogPS3ConnectAction from psp2/netcheck_dialog.h.
type PS3ConnectAction uint8

// PS3ConnectParam matches SceNetCheckDialogPS3ConnectParam from psp2/netcheck_dialog.h.
type PS3ConnectParam struct {
	Action  int32
	SSID    [33]byte
	WpaKey  [65]byte
	TitleId [10]byte
}

// AgeRestriction matches SceNetCheckDialogAgeRestriction from psp2/netcheck_dialog.h.
type AgeRestriction struct {
	CountryCode [2]byte
	Age         int8
	Padding     int8
}

// Param matches SceNetCheckDialogParam from psp2/netcheck_dialog.h.
type Param struct {
	SdkVersion            uint32
	CommonParam           common_dialog.Param
	Mode                  int32
	NpCommunicationId     np.CommunicationId
	Ps3ConnectParam       *PS3ConnectParam
	GroupName             *pspnet_adhocctl.GroupName
	TimeoutUs             uint32
	DefaultAgeRestriction int8
	Padding               [3]int8
	AgeRestrictionCount   int32
	AgeRestriction        *AgeRestriction
	Reserved              [104]uint8
}

// Result matches SceNetCheckDialogResult from psp2/netcheck_dialog.h.
type Result struct {
	Result           int32
	PsnModeSucceeded int32
	Reserved         [124]uint8
}

// PS3ConnectInfo matches SceNetCheckDialogPS3ConnectInfo from psp2/netcheck_dialog.h.
type PS3ConnectInfo struct {
	Inaddr     net.InAddr
	Nickname   [128]uint8
	MacAddress [6]uint8
	Reserved   [6]uint8
}

//go:linkname sceNetCheckDialogInit sceNetCheckDialogInit
func sceNetCheckDialogInit(param *Param) int32

func Init(param *Param) int32 { return sceNetCheckDialogInit(param) }

//go:linkname sceNetCheckDialogGetStatus sceNetCheckDialogGetStatus
func sceNetCheckDialogGetStatus() common_dialog.Status

func GetStatus() common_dialog.Status { return sceNetCheckDialogGetStatus() }

//go:linkname sceNetCheckDialogAbort sceNetCheckDialogAbort
func sceNetCheckDialogAbort() int32

func Abort() int32 { return sceNetCheckDialogAbort() }

//go:linkname sceNetCheckDialogGetResult sceNetCheckDialogGetResult
func sceNetCheckDialogGetResult(result *Result) int32

func GetResult(result *Result) int32 { return sceNetCheckDialogGetResult(result) }

//go:linkname sceNetCheckDialogGetPS3ConnectInfo sceNetCheckDialogGetPS3ConnectInfo
func sceNetCheckDialogGetPS3ConnectInfo(info *PS3ConnectInfo) int32

func GetPS3ConnectInfo(info *PS3ConnectInfo) int32 { return sceNetCheckDialogGetPS3ConnectInfo(info) }

//go:linkname sceNetCheckDialogTerm sceNetCheckDialogTerm
func sceNetCheckDialogTerm() int32

func Term() int32 { return sceNetCheckDialogTerm() }
