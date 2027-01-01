//go:build vita

// Generated from psp2/ime_dialog.h.
package ime_dialog

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common_dialog"
	"github.com/vitadev-go/vitasdk-go/vita/libime"
)

const (
	ErrorParam              Error = 0x80102001
	ErrorInternal           Error = 0x80102002
	ErrorInvalidDialogMode  Error = 0x80102003
	ErrorInvalidTextBoxMode Error = 0x80102004
	ErrorInvalidTitle       Error = 0x80102005
)

const (
	DialogModeDefault    DialogMode = 0
	DialogModeWithCancel DialogMode = 1
)

const (
	TextboxModeDefault   TextboxMode = 0
	TextboxModePassword  TextboxMode = 1
	TextboxModeWithClear TextboxMode = 2
)

const (
	ButtonNone  Button = 0
	ButtonClose Button = 1
	ButtonEnter Button = 2
)

// Error matches SceImeDialogError from psp2/ime_dialog.h.
type Error uint32

// DialogMode matches SceImeDialogDialogMode from psp2/ime_dialog.h.
type DialogMode uint8

// TextboxMode matches SceImeDialogTextboxMode from psp2/ime_dialog.h.
type TextboxMode uint8

// Button matches SceImeDialogButton from psp2/ime_dialog.h.
type Button uint8

// Param matches SceImeDialogParam from psp2/ime_dialog.h.
type Param struct {
	SdkVersion         uint32
	InputMethod        uint32
	SupportedLanguages uint64
	LanguagesForced    int32
	Type               uint32
	Option             uint32
	Filter             libime.TextFilter
	DialogMode         uint32
	TextBoxMode        uint32
	Title              *uint16
	MaxTextLength      uint32
	InitialText        *uint16
	InputTextBuffer    *uint16
	CommonParam        common_dialog.Param
	EnterLabel         uint8
	Reserved           [35]int8
}

// Result matches SceImeDialogResult from psp2/ime_dialog.h.
type Result struct {
	Result   int32
	Button   int32
	Reserved [28]int8
}

//go:linkname sceImeDialogInit sceImeDialogInit
func sceImeDialogInit(param *Param) int32

func Init(param *Param) int32 { return sceImeDialogInit(param) }

//go:linkname sceImeDialogGetStatus sceImeDialogGetStatus
func sceImeDialogGetStatus() common_dialog.Status

func GetStatus() common_dialog.Status { return sceImeDialogGetStatus() }

//go:linkname sceImeDialogAbort sceImeDialogAbort
func sceImeDialogAbort() int32

func Abort() int32 { return sceImeDialogAbort() }

//go:linkname sceImeDialogGetResult sceImeDialogGetResult
func sceImeDialogGetResult(result *Result) int32

func GetResult(result *Result) int32 { return sceImeDialogGetResult(result) }

//go:linkname sceImeDialogTerm sceImeDialogTerm
func sceImeDialogTerm() int32

func Term() int32 { return sceImeDialogTerm() }
