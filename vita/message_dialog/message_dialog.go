//go:build vita

// Generated from psp2/message_dialog.h.
package message_dialog

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common_dialog"
)

const (
	ErrorParam ErrorCode = 0x80100a01
)

const (
	ModeInvalid     Mode = 0
	ModeUserMsg     Mode = 1
	ModeSystemMsg   Mode = 2
	ModeErrorCode   Mode = 3
	ModeProgressBar Mode = 4
)

const (
	SysmsgTypeInvalid                    SystemMessageType = 0
	SysmsgTypeWait                       SystemMessageType = 1
	SysmsgTypeNospace                    SystemMessageType = 2
	SysmsgTypeMagneticCalibration        SystemMessageType = 3
	SysmsgTypeWaitSmall                  SystemMessageType = 5
	SysmsgTypeWaitCancel                 SystemMessageType = 6
	SysmsgTypeNeedMcContinue             SystemMessageType = 7
	SysmsgTypeNeedMcOperation            SystemMessageType = 8
	SysmsgTypeTrcMicDisabled             SystemMessageType = 0x64
	SysmsgTypeTrcWifiRequiredOperation   SystemMessageType = 0x65
	SysmsgTypeTrcWifiRequiredApplication SystemMessageType = 0x66
	SysmsgTypeTrcEmptyStore              SystemMessageType = 0x67
)

const (
	ButtonTypeOK       ButtonType = 0
	ButtonTypeYesno    ButtonType = 1
	ButtonTypeNone     ButtonType = 2
	ButtonTypeOKCancel ButtonType = 3
	ButtonTypeCancel   ButtonType = 4
	ButtonType3buttons ButtonType = 5
)

const (
	ButtonIDInvalid ButtonId = 0
	ButtonIDOK      ButtonId = 1
	ButtonIDYes     ButtonId = 1
	ButtonIDNo      ButtonId = 2
	ButtonIDRetry   ButtonId = 3
	ButtonIDButton1 ButtonId = 1
	ButtonIDButton2 ButtonId = 2
	ButtonIDButton3 ButtonId = 3
)

const (
	ProgressbarTypePercentage ProgressBarType = 0
)

const (
	ProgressbarTargetBarDefault ProgressBarTarget = 0
)

const (
	EnvFlagDefault EnvFlag = 0
)

const (
	FontSizeDefault FontSize = 0
	FontSizeSmall   FontSize = 1
)

const (
	UserMsgSize int32 = 0x200
)

// ErrorCode matches SceMsgDialogErrorCode from psp2/message_dialog.h.
type ErrorCode uint32

// Mode matches SceMsgDialogMode from psp2/message_dialog.h.
type Mode uint8

// SystemMessageType matches SceMsgDialogSystemMessageType from psp2/message_dialog.h.
type SystemMessageType uint8

// ButtonType matches SceMsgDialogButtonType from psp2/message_dialog.h.
type ButtonType uint8

// ButtonId matches SceMsgDialogButtonId from psp2/message_dialog.h.
type ButtonId uint8

// ProgressBarType matches SceMsgDialogProgressBarType from psp2/message_dialog.h.
type ProgressBarType uint8

// ProgressBarTarget matches SceMsgDialogProgressBarTarget from psp2/message_dialog.h.
type ProgressBarTarget uint8

// EnvFlag matches SceMsgDialogEnvFlag from psp2/message_dialog.h.
type EnvFlag uint8

// FontSize matches SceMsgDialogFontSize from psp2/message_dialog.h.
type FontSize uint8

// ButtonsParam matches SceMsgDialogButtonsParam from psp2/message_dialog.h.
type ButtonsParam struct {
	Msg1      *byte
	FontSize1 int32
	Msg2      *byte
	FontSize2 int32
	Msg3      *byte
	FontSize3 int32
	Reserved  [32]int8
}

// UserMessageParam matches SceMsgDialogUserMessageParam from psp2/message_dialog.h.
type UserMessageParam struct {
	ButtonType  int32
	Msg         *int8
	ButtonParam *ButtonsParam
	Reserved    [28]int8
}

// SystemMessageParam matches SceMsgDialogSystemMessageParam from psp2/message_dialog.h.
type SystemMessageParam struct {
	SysMsgType int32
	Value      int32
	Reserved   [32]int8
}

// ErrorCodeParam matches SceMsgDialogErrorCodeParam from psp2/message_dialog.h.
type ErrorCodeParam struct {
	ErrorCode int32
	Reserved  [32]int8
}

// ProgressBarParam matches SceMsgDialogProgressBarParam from psp2/message_dialog.h.
type ProgressBarParam struct {
	BarType     int32
	SysMsgParam SystemMessageParam
	Msg         *int8
	Reserved    [8]int32
}

// Param matches SceMsgDialogParam from psp2/message_dialog.h.
type Param struct {
	SdkVersion     uint32
	CommonParam    common_dialog.Param
	Mode           int32
	UserMsgParam   *UserMessageParam
	SysMsgParam    *SystemMessageParam
	ErrorCodeParam *ErrorCodeParam
	ProgBarParam   *ProgressBarParam
	Flag           int32
	Reserved       [32]int8
}

// Result matches SceMsgDialogResult from psp2/message_dialog.h.
type Result struct {
	Mode     int32
	Result   int32
	ButtonId int32
	Reserved [32]int8
}

//go:linkname sceMsgDialogInit sceMsgDialogInit
func sceMsgDialogInit(param *Param) int32

func Init(param *Param) int32 { return sceMsgDialogInit(param) }

//go:linkname sceMsgDialogGetStatus sceMsgDialogGetStatus
func sceMsgDialogGetStatus() common_dialog.Status

func GetStatus() common_dialog.Status { return sceMsgDialogGetStatus() }

//go:linkname sceMsgDialogAbort sceMsgDialogAbort
func sceMsgDialogAbort() int32

func Abort() int32 { return sceMsgDialogAbort() }

//go:linkname sceMsgDialogGetResult sceMsgDialogGetResult
func sceMsgDialogGetResult(result *Result) int32

func GetResult(result *Result) int32 { return sceMsgDialogGetResult(result) }

//go:linkname sceMsgDialogTerm sceMsgDialogTerm
func sceMsgDialogTerm() int32

func Term() int32 { return sceMsgDialogTerm() }

//go:linkname sceMsgDialogClose sceMsgDialogClose
func sceMsgDialogClose() int32

func Close() int32 { return sceMsgDialogClose() }

//go:linkname sceMsgDialogProgressBarInc sceMsgDialogProgressBarInc
func sceMsgDialogProgressBarInc(target ProgressBarTarget, delta uint32) int32

func ProgressBarInc(target ProgressBarTarget, delta uint32) int32 {
	return sceMsgDialogProgressBarInc(target, delta)
}

//go:linkname sceMsgDialogProgressBarSetValue sceMsgDialogProgressBarSetValue
func sceMsgDialogProgressBarSetValue(target ProgressBarTarget, rate uint32) int32

func ProgressBarSetValue(target ProgressBarTarget, rate uint32) int32 {
	return sceMsgDialogProgressBarSetValue(target, rate)
}

//go:linkname sceMsgDialogProgressBarSetMsg sceMsgDialogProgressBarSetMsg
func sceMsgDialogProgressBarSetMsg(target ProgressBarTarget, barMsg *int8) int32

func ProgressBarSetMsg(target ProgressBarTarget, barMsg *int8) int32 {
	return sceMsgDialogProgressBarSetMsg(target, barMsg)
}
