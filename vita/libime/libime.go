//go:build vita

// Generated from psp2/libime.h.
package libime

import (
	"unsafe"
)

const (
	ErrorAlreadyOpened             ErrorCode = 0x80100700
	ErrorNotOpened                 ErrorCode = 0x80100701
	ErrorInvalidPointer            ErrorCode = 0x80100702
	ErrorInvalidParam              ErrorCode = 0x80100703
	ErrorNoMemory                  ErrorCode = 0x80100704
	ErrorConnectionFailed          ErrorCode = 0x80100705
	ErrorInvalidText               ErrorCode = 0x80100706
	ErrorTooManyRequests           ErrorCode = 0x80100707
	ErrorInvalidSize               ErrorCode = 0x80100710
	ErrorInvalidInputMethod        ErrorCode = 0x80100712
	ErrorInvalidSupportedLanguages ErrorCode = 0x80100713
	ErrorInvalidType               ErrorCode = 0x80100714
	ErrorInvalidOption             ErrorCode = 0x80100715
	ErrorInvalidWork               ErrorCode = 0x80100716
	ErrorInvalidArg                ErrorCode = 0x80100717
	ErrorInvalidHandler            ErrorCode = 0x80100718
	ErrorInvalidMaxTextLength      ErrorCode = 0x80100719
	ErrorInvalidInputTextBuffer    ErrorCode = 0x8010071a
	ErrorInvalidReserved           ErrorCode = 0x8010071b
	ErrorInvalidEnterLabel         ErrorCode = 0x8010071c
	ErrorInternal                  ErrorCode = 0x80100750
)

const (
	LanguageDanish             Language = 1
	LanguageGerman             Language = 2
	LanguageEnglish            Language = 4
	LanguageSpanish            Language = 8
	LanguageFrench             Language = 0x10
	LanguageItalian            Language = 0x20
	LanguageDutch              Language = 0x40
	LanguageNorwegian          Language = 0x80
	LanguagePolish             Language = 0x100
	LanguagePortuguese         Language = 0x200
	LanguageRussian            Language = 0x400
	LanguageFinnish            Language = 0x800
	LanguageSwedish            Language = 0x1000
	LanguageJapanese           Language = 0x2000
	LanguageKorean             Language = 0x4000
	LanguageSimplifiedChinese  Language = 0x8000
	LanguageTraditionalChinese Language = 0x10000
	LanguagePortugueseBr       Language = 0x20000
	LanguageEnglishGb          Language = 0x40000
	LanguageTurkish            Language = 0x80000
)

const (
	TypeDefault        Type = 0
	TypeBasicLatin     Type = 1
	TypeNumber         Type = 2
	TypeExtendedNumber Type = 3
	TypeURL            Type = 4
	TypeMail           Type = 5
)

const (
	EnterLabelDefault EnterLabel = 0
	EnterLabelSend    EnterLabel = 1
	EnterLabelSearch  EnterLabel = 2
	EnterLabelGo      EnterLabel = 3
)

const (
	OptionMultiline            Option = 1
	OptionNoAutoCapitalization Option = 2
	OptionNoAssistance         Option = 4
)

const (
	EventOpen        Event = 0
	EventUpdateText  Event = 1
	EventUpdateCaret Event = 2
	EventChangeSize  Event = 3
	EventPressClose  Event = 4
	EventPressEnter  Event = 5
)

// ErrorCode matches SceImeErrorCode from psp2/libime.h.
type ErrorCode uint32

// Language matches SceImeLanguage from psp2/libime.h.
type Language uint32

// Type matches SceImeType from psp2/libime.h.
type Type uint8

// EnterLabel matches SceImeEnterLabel from psp2/libime.h.
type EnterLabel uint8

// Option matches SceImeOption from psp2/libime.h.
type Option uint8

// Event matches SceImeEvent from psp2/libime.h.
type Event uint8

// Rect matches SceImeRect from psp2/libime.h.
type Rect struct {
	X      uint32
	Y      uint32
	Width  uint32
	Height uint32
}

// EditText matches SceImeEditText from psp2/libime.h.
type EditText struct {
	PreeditIndex     uint32
	PreeditLength    uint32
	CaretIndex       uint32
	Str              *uint16
	EditIndex        uint32
	EditLengthChange int32
}

// EventParam matches union SceImeEventParam from psp2/libime.h.
type EventParam [10]uint32

// EventData matches SceImeEventData from psp2/libime.h.
type EventData struct {
	ID    uint32
	Param EventParam
}

// Caret matches SceImeCaret from psp2/libime.h.
type Caret struct {
	X      uint32
	Y      uint32
	Height uint32
	Index  uint32
}

// PreeditGeometry matches SceImePreeditGeometry from psp2/libime.h.
type PreeditGeometry struct {
	X      uint32
	Y      uint32
	Height uint32
}

// TextFilter matches SceImeTextFilter from psp2/libime.h.
type TextFilter = unsafe.Pointer

// EventHandler matches SceImeEventHandler from psp2/libime.h.
type EventHandler = unsafe.Pointer

// Param matches SceImeParam from psp2/libime.h.
type Param struct {
	SdkVersion         uint32
	InputMethod        uint32
	SupportedLanguages uint64
	LanguagesForced    int32
	Type               uint32
	Option             uint32
	Work               unsafe.Pointer
	Arg                unsafe.Pointer
	Handler            EventHandler
	Filter             TextFilter
	InitialText        *uint16
	MaxTextLength      uint32
	InputTextBuffer    *uint16
	EnterLabel         uint8
	Reserved           [7]uint8
}

//go:linkname sceImeOpen sceImeOpen
func sceImeOpen(param *Param) int32

func Open(param *Param) int32 { return sceImeOpen(param) }

//go:linkname sceImeUpdate sceImeUpdate
func sceImeUpdate() int32

func Update() int32 { return sceImeUpdate() }

//go:linkname sceImeSetText sceImeSetText
func sceImeSetText(text *uint16, length uint32) int32

func SetText(text *uint16, length uint32) int32 { return sceImeSetText(text, length) }

//go:linkname sceImeSetCaret sceImeSetCaret
func sceImeSetCaret(caret *Caret) int32

func SetCaret(caret *Caret) int32 { return sceImeSetCaret(caret) }

//go:linkname sceImeSetPreeditGeometry sceImeSetPreeditGeometry
func sceImeSetPreeditGeometry(preedit *PreeditGeometry) int32

func SetPreeditGeometry(preedit *PreeditGeometry) int32 { return sceImeSetPreeditGeometry(preedit) }

//go:linkname sceImeClose sceImeClose
func sceImeClose() int32

func Close() int32 { return sceImeClose() }
