//go:build vita

// Package rtc provides Go bindings for the Vita SceRtc APIs in psp2/rtc.h.
package rtc

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// DateTime matches SceDateTime from psp2common/types.h.
type DateTime = common.DateTime

// Tick matches SceRtcTick from psp2common/kernel/rtc.h.
type Tick struct {
	Value uint64
}

const (
	ErrorInvalidValue       int32 = -2145054720
	ErrorInvalidPointer     int32 = -2145054719
	ErrorNotInitialized     int32 = -2145054718
	ErrorAlreadyRegistered  int32 = -2145054717
	ErrorNotFound           int32 = -2145054716
	ErrorBadParse           int32 = -2145054592
	ErrorInvalidYear        int32 = -2145054591
	ErrorInvalidMonth       int32 = -2145054590
	ErrorInvalidDay         int32 = -2145054589
	ErrorInvalidHour        int32 = -2145054588
	ErrorInvalidMinute      int32 = -2145054587
	ErrorInvalidSecond      int32 = -2145054586
	ErrorInvalidMicrosecond int32 = -2145054585
)

const (
	Sunday int32 = iota
	Monday
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
)

//go:linkname sceRtcGetTickResolution sceRtcGetTickResolution
func sceRtcGetTickResolution() uint32

//go:linkname sceRtcGetCurrentTick sceRtcGetCurrentTick
//go:noescape
func sceRtcGetCurrentTick(tick *Tick) int32

//go:linkname sceRtcGetCurrentClock sceRtcGetCurrentClock
//go:noescape
func sceRtcGetCurrentClock(dateTime *DateTime, timeZone int32) int32

//go:linkname sceRtcGetCurrentClockLocalTime sceRtcGetCurrentClockLocalTime
//go:noescape
func sceRtcGetCurrentClockLocalTime(dateTime *DateTime) int32

//go:linkname sceRtcGetCurrentNetworkTick sceRtcGetCurrentNetworkTick
//go:noescape
func sceRtcGetCurrentNetworkTick(tick *Tick) int32

//go:linkname sceRtcConvertUtcToLocalTime sceRtcConvertUtcToLocalTime
//go:noescape
func sceRtcConvertUtcToLocalTime(utc *Tick, local *Tick) int32

//go:linkname sceRtcConvertLocalTimeToUtc sceRtcConvertLocalTimeToUtc
//go:noescape
func sceRtcConvertLocalTimeToUtc(local *Tick, utc *Tick) int32

//go:linkname sceRtcIsLeapYear sceRtcIsLeapYear
func sceRtcIsLeapYear(year int32) int32

//go:linkname sceRtcCheckValid sceRtcCheckValid
//go:noescape
func sceRtcCheckValid(dateTime *DateTime) int32

//go:linkname sceRtcGetDaysInMonth sceRtcGetDaysInMonth
func sceRtcGetDaysInMonth(year, month int32) int32

//go:linkname sceRtcGetDayOfWeek sceRtcGetDayOfWeek
func sceRtcGetDayOfWeek(year, month, day int32) int32

//go:linkname sceRtcSetTimeT sceRtcSetTime_t
//go:noescape
func sceRtcSetTimeT(dateTime *DateTime, unixTime int64) int32

//go:linkname sceRtcSetTime64T sceRtcSetTime64_t
//go:noescape
func sceRtcSetTime64T(dateTime *DateTime, unixTime uint64) int32

//go:linkname sceRtcGetTimeT sceRtcGetTime_t
//go:noescape
func sceRtcGetTimeT(dateTime *DateTime, unixTime *int64) int32

//go:linkname sceRtcGetTime64T sceRtcGetTime64_t
//go:noescape
func sceRtcGetTime64T(dateTime *DateTime, unixTime *uint64) int32

//go:linkname sceRtcSetDosTime sceRtcSetDosTime
//go:noescape
func sceRtcSetDosTime(dateTime *DateTime, dosTime uint32) int32

//go:linkname sceRtcGetDosTime sceRtcGetDosTime
//go:noescape
func sceRtcGetDosTime(dateTime *DateTime, dosTime *uint32) int32

//go:linkname sceRtcSetWin32FileTime sceRtcSetWin32FileTime
//go:noescape
func sceRtcSetWin32FileTime(dateTime *DateTime, fileTime uint64) int32

//go:linkname sceRtcGetWin32FileTime sceRtcGetWin32FileTime
//go:noescape
func sceRtcGetWin32FileTime(dateTime *DateTime, fileTime *uint64) int32

//go:linkname sceRtcSetTick sceRtcSetTick
//go:noescape
func sceRtcSetTick(dateTime *DateTime, tick *Tick) int32

//go:linkname sceRtcGetTick sceRtcGetTick
//go:noescape
func sceRtcGetTick(dateTime *DateTime, tick *Tick) int32

//go:linkname sceRtcCompareTick sceRtcCompareTick
//go:noescape
func sceRtcCompareTick(first, second *Tick) int32

//go:linkname sceRtcTickAddTicks sceRtcTickAddTicks
//go:noescape
func sceRtcTickAddTicks(result, tick *Tick, amount int64) int32

//go:linkname sceRtcTickAddMicroseconds sceRtcTickAddMicroseconds
//go:noescape
func sceRtcTickAddMicroseconds(result, tick *Tick, amount int64) int32

//go:linkname sceRtcTickAddSeconds sceRtcTickAddSeconds
//go:noescape
func sceRtcTickAddSeconds(result, tick *Tick, amount int64) int32

//go:linkname sceRtcTickAddMinutes sceRtcTickAddMinutes
//go:noescape
func sceRtcTickAddMinutes(result, tick *Tick, amount int64) int32

//go:linkname sceRtcTickAddHours sceRtcTickAddHours
//go:noescape
func sceRtcTickAddHours(result, tick *Tick, amount int32) int32

//go:linkname sceRtcTickAddDays sceRtcTickAddDays
//go:noescape
func sceRtcTickAddDays(result, tick *Tick, amount int32) int32

//go:linkname sceRtcTickAddWeeks sceRtcTickAddWeeks
//go:noescape
func sceRtcTickAddWeeks(result, tick *Tick, amount int32) int32

//go:linkname sceRtcTickAddMonths sceRtcTickAddMonths
//go:noescape
func sceRtcTickAddMonths(result, tick *Tick, amount int32) int32

//go:linkname sceRtcTickAddYears sceRtcTickAddYears
//go:noescape
func sceRtcTickAddYears(result, tick *Tick, amount int32) int32

//go:linkname sceRtcFormatRFC2822 sceRtcFormatRFC2822
//go:noescape
func sceRtcFormatRFC2822(buffer *byte, utc *Tick, timeZoneMinutes int32) int32

//go:linkname sceRtcFormatRFC2822LocalTime sceRtcFormatRFC2822LocalTime
//go:noescape
func sceRtcFormatRFC2822LocalTime(buffer *byte, utc *Tick) int32

//go:linkname sceRtcFormatRFC3339 sceRtcFormatRFC3339
//go:noescape
func sceRtcFormatRFC3339(buffer *byte, utc *Tick, timeZoneMinutes int32) int32

//go:linkname sceRtcFormatRFC3339LocalTime sceRtcFormatRFC3339LocalTime
//go:noescape
func sceRtcFormatRFC3339LocalTime(buffer *byte, utc *Tick) int32

//go:linkname sceRtcParseDateTime sceRtcParseDateTime
//go:noescape
func sceRtcParseDateTime(tick *Tick, dateTime *byte) int32

//go:linkname sceRtcParseRFC3339 sceRtcParseRFC3339
//go:noescape
func sceRtcParseRFC3339(tick *Tick, dateTime *byte) int32

//go:linkname sceConvertLocalTimeToUtc _sceRtcConvertLocalTimeToUtc
//go:noescape
func sceConvertLocalTimeToUtc(local, utc *Tick) int32

//go:linkname sceConvertUtcToLocalTime _sceRtcConvertUtcToLocalTime
//go:noescape
func sceConvertUtcToLocalTime(utc, local *Tick) int32

//go:linkname sceFormatRFC2822 _sceRtcFormatRFC2822
//go:noescape
func sceFormatRFC2822(buffer *byte, utc *Tick, offset int32, syscallBuffer *uint64) int32

//go:linkname sceFormatRFC2822LocalTime _sceRtcFormatRFC2822LocalTime
//go:noescape
func sceFormatRFC2822LocalTime(buffer *byte, utc *Tick, syscallBuffer *uint64) int32

//go:linkname sceFormatRFC3339 _sceRtcFormatRFC3339
//go:noescape
func sceFormatRFC3339(buffer *byte, utc *Tick, offset int32, syscallBuffer *uint64) int32

//go:linkname sceFormatRFC3339LocalTime _sceRtcFormatRFC3339LocalTime
//go:noescape
func sceFormatRFC3339LocalTime(buffer *byte, utc *Tick, syscallBuffer *uint64) int32

//go:linkname sceRtcGetCurrentAdNetworkTick sceRtcGetCurrentAdNetworkTick
//go:noescape
func sceRtcGetCurrentAdNetworkTick(tick *Tick) int32

//go:linkname sceRtcGetCurrentDebugNetworkTick sceRtcGetCurrentDebugNetworkTick
//go:noescape
func sceRtcGetCurrentDebugNetworkTick(tick *Tick) int32

//go:linkname sceRtcGetCurrentGpsTick sceRtcGetCurrentGpsTick
//go:noescape
func sceRtcGetCurrentGpsTick(tick *Tick) int32

//go:linkname sceRtcGetCurrentRetainedNetworkTick sceRtcGetCurrentRetainedNetworkTick
//go:noescape
func sceRtcGetCurrentRetainedNetworkTick(tick *Tick) int32

//go:linkname sceRtcGetLastAdjustedTick sceRtcGetLastAdjustedTick
//go:noescape
func sceRtcGetLastAdjustedTick(tick *Tick) int32

//go:linkname sceRtcGetLastReincarnatedTick sceRtcGetLastReincarnatedTick
//go:noescape
func sceRtcGetLastReincarnatedTick(tick *Tick) int32

//go:linkname sceRtcGetAccumulativeTime sceRtcGetAccumulativeTime
func sceRtcGetAccumulativeTime() uint64

func GetTickResolution() uint32       { return sceRtcGetTickResolution() }
func GetCurrentTick(tick *Tick) int32 { return sceRtcGetCurrentTick(tick) }
func GetCurrentClock(dateTime *DateTime, timeZone int32) int32 {
	return sceRtcGetCurrentClock(dateTime, timeZone)
}
func GetCurrentClockLocalTime(dateTime *DateTime) int32 {
	return sceRtcGetCurrentClockLocalTime(dateTime)
}
func GetCurrentNetworkTick(tick *Tick) int32 { return sceRtcGetCurrentNetworkTick(tick) }
func ConvertUtcToLocalTime(utc, local *Tick) int32 {
	return sceRtcConvertUtcToLocalTime(utc, local)
}
func ConvertLocalTimeToUtc(local, utc *Tick) int32 {
	return sceRtcConvertLocalTimeToUtc(local, utc)
}
func IsLeapYear(year int32) int32               { return sceRtcIsLeapYear(year) }
func CheckValid(dateTime *DateTime) int32       { return sceRtcCheckValid(dateTime) }
func GetDaysInMonth(year, month int32) int32    { return sceRtcGetDaysInMonth(year, month) }
func GetDayOfWeek(year, month, day int32) int32 { return sceRtcGetDayOfWeek(year, month, day) }
func SetTimeT(dateTime *DateTime, unixTime int64) int32 {
	return sceRtcSetTimeT(dateTime, unixTime)
}
func SetTime64T(dateTime *DateTime, unixTime uint64) int32 {
	return sceRtcSetTime64T(dateTime, unixTime)
}
func GetTimeT(dateTime *DateTime, unixTime *int64) int32 {
	return sceRtcGetTimeT(dateTime, unixTime)
}
func GetTime64T(dateTime *DateTime, unixTime *uint64) int32 {
	return sceRtcGetTime64T(dateTime, unixTime)
}
func SetDosTime(dateTime *DateTime, dosTime uint32) int32 {
	return sceRtcSetDosTime(dateTime, dosTime)
}
func GetDosTime(dateTime *DateTime, dosTime *uint32) int32 {
	return sceRtcGetDosTime(dateTime, dosTime)
}
func SetWin32FileTime(dateTime *DateTime, fileTime uint64) int32 {
	return sceRtcSetWin32FileTime(dateTime, fileTime)
}
func GetWin32FileTime(dateTime *DateTime, fileTime *uint64) int32 {
	return sceRtcGetWin32FileTime(dateTime, fileTime)
}
func SetTick(dateTime *DateTime, tick *Tick) int32 { return sceRtcSetTick(dateTime, tick) }
func GetTick(dateTime *DateTime, tick *Tick) int32 { return sceRtcGetTick(dateTime, tick) }
func CompareTick(first, second *Tick) int32        { return sceRtcCompareTick(first, second) }
func TickAddTicks(result, tick *Tick, amount int64) int32 {
	return sceRtcTickAddTicks(result, tick, amount)
}
func TickAddMicroseconds(result, tick *Tick, amount int64) int32 {
	return sceRtcTickAddMicroseconds(result, tick, amount)
}
func TickAddSeconds(result, tick *Tick, amount int64) int32 {
	return sceRtcTickAddSeconds(result, tick, amount)
}
func TickAddMinutes(result, tick *Tick, amount int64) int32 {
	return sceRtcTickAddMinutes(result, tick, amount)
}
func TickAddHours(result, tick *Tick, amount int32) int32 {
	return sceRtcTickAddHours(result, tick, amount)
}
func TickAddDays(result, tick *Tick, amount int32) int32 {
	return sceRtcTickAddDays(result, tick, amount)
}
func TickAddWeeks(result, tick *Tick, amount int32) int32 {
	return sceRtcTickAddWeeks(result, tick, amount)
}
func TickAddMonths(result, tick *Tick, amount int32) int32 {
	return sceRtcTickAddMonths(result, tick, amount)
}
func TickAddYears(result, tick *Tick, amount int32) int32 {
	return sceRtcTickAddYears(result, tick, amount)
}
func FormatRFC2822(buffer *byte, utc *Tick, timeZoneMinutes int32) int32 {
	return sceRtcFormatRFC2822(buffer, utc, timeZoneMinutes)
}
func FormatRFC2822LocalTime(buffer *byte, utc *Tick) int32 {
	return sceRtcFormatRFC2822LocalTime(buffer, utc)
}
func FormatRFC3339(buffer *byte, utc *Tick, timeZoneMinutes int32) int32 {
	return sceRtcFormatRFC3339(buffer, utc, timeZoneMinutes)
}
func FormatRFC3339LocalTime(buffer *byte, utc *Tick) int32 {
	return sceRtcFormatRFC3339LocalTime(buffer, utc)
}
func ParseDateTime(tick *Tick, dateTime *byte) int32 { return sceRtcParseDateTime(tick, dateTime) }
func ParseRFC3339(tick *Tick, dateTime *byte) int32  { return sceRtcParseRFC3339(tick, dateTime) }
func GetCurrentAdNetworkTick(tick *Tick) int32       { return sceRtcGetCurrentAdNetworkTick(tick) }
func GetCurrentDebugNetworkTick(tick *Tick) int32    { return sceRtcGetCurrentDebugNetworkTick(tick) }
func GetCurrentGpsTick(tick *Tick) int32             { return sceRtcGetCurrentGpsTick(tick) }
func GetCurrentRetainedNetworkTick(tick *Tick) int32 {
	return sceRtcGetCurrentRetainedNetworkTick(tick)
}
func GetLastAdjustedTick(tick *Tick) int32     { return sceRtcGetLastAdjustedTick(tick) }
func GetLastReincarnatedTick(tick *Tick) int32 { return sceRtcGetLastReincarnatedTick(tick) }
func GetAccumulativeTime() uint64              { return sceRtcGetAccumulativeTime() }

func GetCurrentTickUTC(tick *Tick) int32          { return GetCurrentTick(tick) }
func GetCurrentClockUTC(dateTime *DateTime) int32 { return GetCurrentClock(dateTime, 0) }
func GetCurrentNetworkTickUTC(tick *Tick) int32   { return GetCurrentNetworkTick(tick) }
func ConvertTimeTToDateTime(unixTime int64, dateTime *DateTime) int32 {
	return SetTimeT(dateTime, unixTime)
}
func ConvertTime64TToDateTime(unixTime uint64, dateTime *DateTime) int32 {
	return SetTime64T(dateTime, unixTime)
}
func ConvertDateTimeToTimeT(dateTime *DateTime, unixTime *int64) int32 {
	return GetTimeT(dateTime, unixTime)
}
func ConvertDateTimeToTime64T(dateTime *DateTime, unixTime *uint64) int32 {
	return GetTime64T(dateTime, unixTime)
}
func ConvertDosTimeToDateTime(dosTime uint32, dateTime *DateTime) int32 {
	return SetDosTime(dateTime, dosTime)
}
func ConvertDateTimeToDosTime(dateTime *DateTime, dosTime *uint32) int32 {
	return GetDosTime(dateTime, dosTime)
}
func ConvertWin32TimeToDateTime(fileTime uint64, dateTime *DateTime) int32 {
	return SetWin32FileTime(dateTime, fileTime)
}
func ConvertDateTimeToWin32Time(dateTime *DateTime, fileTime *uint64) int32 {
	return GetWin32FileTime(dateTime, fileTime)
}
func ConvertTickToDateTime(tick *Tick, dateTime *DateTime) int32 {
	return SetTick(dateTime, tick)
}
func ConvertDateTimeToTick(dateTime *DateTime, tick *Tick) int32 {
	return GetTick(dateTime, tick)
}

func GetYear(dateTime *DateTime) uint16       { return dateTime.Year }
func GetMonth(dateTime *DateTime) uint16      { return dateTime.Month }
func GetDay(dateTime *DateTime) uint16        { return dateTime.Day }
func GetHour(dateTime *DateTime) uint16       { return dateTime.Hour }
func GetMinute(dateTime *DateTime) uint16     { return dateTime.Minute }
func GetSecond(dateTime *DateTime) uint16     { return dateTime.Second }
func GetMicrosecond(dateTime *DateTime) int32 { return int32(dateTime.Microsecond) }

func SetYear(dateTime *DateTime, year int32) int32 {
	if year < 1 || year > 9999 {
		return ErrorInvalidYear
	}
	dateTime.Year = uint16(year)
	return 0
}
func SetMonth(dateTime *DateTime, month int32) int32 {
	if month < 1 || month > 12 {
		return ErrorInvalidMonth
	}
	dateTime.Month = uint16(month)
	return 0
}
func SetDay(dateTime *DateTime, day int32) int32 {
	if day < 1 || day > 31 {
		return ErrorInvalidDay
	}
	dateTime.Day = uint16(day)
	return 0
}
func SetHour(dateTime *DateTime, hour int32) int32 {
	if hour < 0 || hour > 23 {
		return ErrorInvalidHour
	}
	dateTime.Hour = uint16(hour)
	return 0
}
func SetMinute(dateTime *DateTime, minute int32) int32 {
	if minute < 0 || minute > 59 {
		return ErrorInvalidMinute
	}
	dateTime.Minute = uint16(minute)
	return 0
}
func SetSecond(dateTime *DateTime, second int32) int32 {
	if second < 0 || second > 59 {
		return ErrorInvalidSecond
	}
	dateTime.Second = uint16(second)
	return 0
}
func SetMicrosecond(dateTime *DateTime, microsecond int32) int32 {
	if microsecond < 0 || microsecond > 999999 {
		return ErrorInvalidMicrosecond
	}
	dateTime.Microsecond = uint32(microsecond)
	return 0
}
