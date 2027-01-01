//go:build vita

// Generated from psp2/rtc.h, psp2common/kernel/rtc.h.
package rtc

const (
	ErrorAlreadyRegisterd ErrorCode = 0x80251003
)

const (
	DayofweekSunday    DayOfWeek = 0
	DayofweekMonday    DayOfWeek = 1
	DayofweekTuesday   DayOfWeek = 2
	DayofweekWednesday DayOfWeek = 3
	DayofweekThursday  DayOfWeek = 4
	DayofweekFriday    DayOfWeek = 5
	DayofweekSaturday  DayOfWeek = 6
	SceRTCDayofweek    DayOfWeek = 0xffffffff
)

// ErrorCode matches SceRtcErrorCode from psp2common/kernel/rtc.h.
type ErrorCode uint32

// DayOfWeek matches SceRtcDayOfWeek from psp2common/kernel/rtc.h.
type DayOfWeek uint32
