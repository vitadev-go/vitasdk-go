//go:build vita

// Generated from psp2/triggerutil.h.
package triggerutil

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/rtc"
)

const (
	Sunday    Days = 1
	Monday    Days = 2
	Tuesday   Days = 4
	Wednesday Days = 8
	Thursday  Days = 0x10
	Friday    Days = 0x20
	Saturday  Days = 0x40
)

const (
	ErrorBusy              ErrorCode = 0x80103600
	ErrorNotFoundUser      ErrorCode = 0x80103611
	ErrorNotFoundSystem    ErrorCode = 0x80103614
	ErrorNotRegistered     ErrorCode = 0x80103621
	ErrorEventTypeMismatch ErrorCode = 0x80103624
	ErrorInvalidArg        ErrorCode = 0x80103660
)

const (
	Version int32 = 0x3200000
)

// Days matches SceTriggerUtilDays from psp2/triggerutil.h.
type Days uint8

// ErrorCode matches SceTriggerUtilErrorCode from psp2/triggerutil.h.
type ErrorCode uint32

// EventParamDaily matches SceTriggerUtilEventParamDaily from psp2/triggerutil.h.
type EventParamDaily struct {
	Ver         uint32
	ExtraParam1 int16
	ExtraParam2 int16
	TriggerTime int32
	RepeatDays  uint16
	Reserved    [64]int8
}

// EventParamOneTime matches SceTriggerUtilEventParamOneTime from psp2/triggerutil.h.
type EventParamOneTime struct {
	Ver         uint32
	TriggerTime rtc.Tick
	ExtraParam1 uint8
	ExtraParam2 uint8
	Reserved    [68]int8
}

// UserAppInfo matches SceTriggerUtilUserAppInfo from psp2/triggerutil.h.
type UserAppInfo struct {
	Name     [52]uint16
	IconPath [1024]int8
	Unk      int16
}

// SystemAppInfo matches SceTriggerUtilSystemAppInfo from psp2/triggerutil.h.
type SystemAppInfo struct {
	Name     [256]uint16
	IconPath [1024]int8
	Reserved [2]byte
}

//go:linkname sceTriggerUtilRegisterDailyEvent sceTriggerUtilRegisterDailyEvent
func sceTriggerUtilRegisterDailyEvent(titleid *byte, param *EventParamDaily, eventId int32, a4 int32, a5 int32) int32

func RegisterDailyEvent(titleid *byte, param *EventParamDaily, eventId int32, a4 int32, a5 int32) int32 {
	return sceTriggerUtilRegisterDailyEvent(titleid, param, eventId, a4, a5)
}

//go:linkname sceTriggerUtilRegisterOneTimeEvent sceTriggerUtilRegisterOneTimeEvent
func sceTriggerUtilRegisterOneTimeEvent(titleid *byte, param *EventParamOneTime, eventId int32, a4 int32, a5 int32) int32

func RegisterOneTimeEvent(titleid *byte, param *EventParamOneTime, eventId int32, a4 int32, a5 int32) int32 {
	return sceTriggerUtilRegisterOneTimeEvent(titleid, param, eventId, a4, a5)
}

//go:linkname sceTriggerUtilUnregisterDailyEvent sceTriggerUtilUnregisterDailyEvent
func sceTriggerUtilUnregisterDailyEvent(eventId int32, a2 int32, a3 int32) int32

func UnregisterDailyEvent(eventId int32, a2 int32, a3 int32) int32 {
	return sceTriggerUtilUnregisterDailyEvent(eventId, a2, a3)
}

//go:linkname sceTriggerUtilUnregisterOneTimeEvent sceTriggerUtilUnregisterOneTimeEvent
func sceTriggerUtilUnregisterOneTimeEvent(eventId int32, a2 int32, a3 int32) int32

func UnregisterOneTimeEvent(eventId int32, a2 int32, a3 int32) int32 {
	return sceTriggerUtilUnregisterOneTimeEvent(eventId, a2, a3)
}

//go:linkname sceTriggerUtilGetAutoStartStatus sceTriggerUtilGetAutoStartStatus
func sceTriggerUtilGetAutoStartStatus(status *int32, a2 int32, a3 int32) int32

func GetAutoStartStatus(status *int32, a2 int32, a3 int32) int32 {
	return sceTriggerUtilGetAutoStartStatus(status, a2, a3)
}

//go:linkname sceTriggerUtilGetOneTimeEventInfo sceTriggerUtilGetOneTimeEventInfo
func sceTriggerUtilGetOneTimeEventInfo(eventId int32, triggerTime *rtc.Tick, a4 int32, a5 int32) int32

func GetOneTimeEventInfo(eventId int32, triggerTime *rtc.Tick, a4 int32, a5 int32) int32 {
	return sceTriggerUtilGetOneTimeEventInfo(eventId, triggerTime, a4, a5)
}

//go:linkname sceTriggerUtilGetDailyEventInfo sceTriggerUtilGetDailyEventInfo
func sceTriggerUtilGetDailyEventInfo(eventId int32, param *EventParamDaily, a5 int32, a6 int32) int32

func GetDailyEventInfo(eventId int32, param *EventParamDaily, a5 int32, a6 int32) int32 {
	return sceTriggerUtilGetDailyEventInfo(eventId, param, a5, a6)
}

//go:linkname sceTriggerUtilGetUserAppInfo sceTriggerUtilGetUserAppInfo
func sceTriggerUtilGetUserAppInfo(titleid *byte, appInfo *UserAppInfo, a4 int32, a5 int32) int32

func GetUserAppInfo(titleid *byte, appInfo *UserAppInfo, a4 int32, a5 int32) int32 {
	return sceTriggerUtilGetUserAppInfo(titleid, appInfo, a4, a5)
}

//go:linkname sceTriggerUtilGetRegisteredUserTitleIdList sceTriggerUtilGetRegisteredUserTitleIdList
func sceTriggerUtilGetRegisteredUserTitleIdList(titleIdBuffer *byte, numOfIds int32) int32

func GetRegisteredUserTitleIdList(titleIdBuffer *byte, numOfIds int32) int32 {
	return sceTriggerUtilGetRegisteredUserTitleIdList(titleIdBuffer, numOfIds)
}

//go:linkname sceTriggerUtilGetSystemAppInfo sceTriggerUtilGetSystemAppInfo
func sceTriggerUtilGetSystemAppInfo(titleid *byte, appInfo *SystemAppInfo, a4 int32, a5 int32) int32

func GetSystemAppInfo(titleid *byte, appInfo *SystemAppInfo, a4 int32, a5 int32) int32 {
	return sceTriggerUtilGetSystemAppInfo(titleid, appInfo, a4, a5)
}

//go:linkname sceTriggerUtilGetRegisteredSystemTitleIdList sceTriggerUtilGetRegisteredSystemTitleIdList
func sceTriggerUtilGetRegisteredSystemTitleIdList(buffer *byte, numOfIds int32) int32

func GetRegisteredSystemTitleIdList(buffer *byte, numOfIds int32) int32 {
	return sceTriggerUtilGetRegisteredSystemTitleIdList(buffer, numOfIds)
}
