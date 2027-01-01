//go:build vita

// Generated from psp2/system_param.h.
package system_param

const (
	IDLang            Id = 1
	IDEnterButton     Id = 2
	IDUsername        Id = 3
	IDDateFormat      Id = 4
	IDTimeFormat      Id = 5
	IDTimeZone        Id = 6
	IDDaylightSavings Id = 7
	IDMaxValue        Id = 0xffffffff
)

const (
	LangJapanese     Lang = 0
	LangEnglishUS    Lang = 1
	LangFrench       Lang = 2
	LangSpanish      Lang = 3
	LangGerman       Lang = 4
	LangItalian      Lang = 5
	LangDutch        Lang = 6
	LangPortuguesePt Lang = 7
	LangRussian      Lang = 8
	LangKorean       Lang = 9
	LangChineseT     Lang = 10
	LangChineseS     Lang = 11
	LangFinnish      Lang = 12
	LangSwedish      Lang = 13
	LangDanish       Lang = 14
	LangNorwegian    Lang = 15
	LangPolish       Lang = 0x10
	LangPortugueseBr Lang = 0x11
	LangEnglishGb    Lang = 0x12
	LangTurkish      Lang = 0x13
	LangMaxValue     Lang = 0xffffffff
)

const (
	EnterButtonCircle   EnterButtonAssign = 0
	EnterButtonCross    EnterButtonAssign = 1
	EnterButtonMaxValue EnterButtonAssign = 0xffffffff
)

const (
	DateFormatYyyymmdd DateFormat = 0
	DateFormatDdmmyyyy DateFormat = 1
	DateFormatMmddyyyy DateFormat = 2
)

const (
	TimeFormat12hr TimeFormat = 0
	TimeFormat24hr TimeFormat = 1
)

// Id matches SceSystemParamId from psp2/system_param.h.
type Id uint32

// Lang matches SceSystemParamLang from psp2/system_param.h.
type Lang uint32

// EnterButtonAssign matches SceSystemParamEnterButtonAssign from psp2/system_param.h.
type EnterButtonAssign uint32

// DateFormat matches SceSystemParamDateFormat from psp2/system_param.h.
type DateFormat uint8

// TimeFormat matches SceSystemParamTimeFormat from psp2/system_param.h.
type TimeFormat uint8
