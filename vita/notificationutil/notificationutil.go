//go:build vita

// Generated from psp2/notificationutil.h.
package notificationutil

import (
	"unsafe"
)

const (
	ErrorInternal ErrorCode = 0x80106300
)

const (
	TextMax int32 = 0x3f
)

// ErrorCode matches SceNotificationUtilErrorCode from psp2/notificationutil.h.
type ErrorCode uint32

// ProgressEventHandler matches SceNotificationUtilProgressEventHandler from psp2/notificationutil.h.
type ProgressEventHandler = unsafe.Pointer

// ProgressInitParam matches SceNotificationUtilProgressInitParam from psp2/notificationutil.h.
type ProgressInitParam struct {
	NotificationText    [63]uint16
	Separator0          int16
	NotificationSubText [63]uint16
	Separator1          int16
	Unk                 [998]int8
	Unk4ec              int32
	EventHandler        ProgressEventHandler
}

// ProgressUpdateParam matches SceNotificationUtilProgressUpdateParam from psp2/notificationutil.h.
type ProgressUpdateParam struct {
	NotificationText    [63]uint16
	Separator0          int16
	NotificationSubText [63]uint16
	Separator1          int16
	TargetProgress      float32
	Reserved            [56]int8
}

// ProgressFinishParam matches SceNotificationUtilProgressFinishParam from psp2/notificationutil.h.
type ProgressFinishParam struct {
	NotificationText    [63]uint16
	Separator0          int16
	NotificationSubText [63]uint16
	Separator1          int16
	Path                [1000]int8
}

//go:linkname sceNotificationUtilBgAppInitialize sceNotificationUtilBgAppInitialize
func sceNotificationUtilBgAppInitialize() int32

func BgAppInitialize() int32 { return sceNotificationUtilBgAppInitialize() }

//go:linkname sceNotificationUtilSendNotification sceNotificationUtilSendNotification
func sceNotificationUtilSendNotification(text *uint16) int32

func SendNotification(text *uint16) int32 { return sceNotificationUtilSendNotification(text) }

//go:linkname sceNotificationUtilCleanHistory sceNotificationUtilCleanHistory
func sceNotificationUtilCleanHistory() int32

func CleanHistory() int32 { return sceNotificationUtilCleanHistory() }

//go:linkname sceNotificationUtilProgressBegin sceNotificationUtilProgressBegin
func sceNotificationUtilProgressBegin(initParams *ProgressInitParam) int32

func ProgressBegin(initParams *ProgressInitParam) int32 {
	return sceNotificationUtilProgressBegin(initParams)
}

//go:linkname sceNotificationUtilProgressUpdate sceNotificationUtilProgressUpdate
func sceNotificationUtilProgressUpdate(updateParams *ProgressUpdateParam) int32

func ProgressUpdate(updateParams *ProgressUpdateParam) int32 {
	return sceNotificationUtilProgressUpdate(updateParams)
}

//go:linkname sceNotificationUtilProgressFinish sceNotificationUtilProgressFinish
func sceNotificationUtilProgressFinish(finishParams *ProgressFinishParam) int32

func ProgressFinish(finishParams *ProgressFinishParam) int32 {
	return sceNotificationUtilProgressFinish(finishParams)
}
