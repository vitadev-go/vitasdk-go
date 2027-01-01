//go:build vita

// Generated from psp2/incoming_dialog.h.
package incoming_dialog

import (
	_ "unsafe"
)

const (
	NotRunning Status = 0
	Accepted   Status = 1
	Running    Status = 2
	Rejected   Status = 3
	Closed     Status = 4
	Busy       Status = 5
	Timeout    Status = 6
)

const (
	IncomingdialogErrorInvalidArg ErrorCode = 0x80106201
)

// Status matches SceIncomingDialogStatus from psp2/incoming_dialog.h.
type Status uint8

// ErrorCode matches SceIncomingDialogErrorCode from psp2/incoming_dialog.h.
type ErrorCode uint32

// Param matches SceIncomingDialogParam from psp2/incoming_dialog.h.
type Param struct {
	SdkVersion      int32
	AudioPath       [128]int8
	Titleid         [16]int8
	UnkBc           int32
	DialogTimer     uint32
	Reserved1       [62]int8
	ButtonRightText [31]uint16
	Separator0      int16
	ButtonLeftText  [31]uint16
	Separator1      int16
	DialogText      [128]uint16
	Separator2      int16
}

//go:linkname sceIncomingDialogInitialize sceIncomingDialogInitialize
func sceIncomingDialogInitialize(initType int32) int32

func Initialize(initType int32) int32 { return sceIncomingDialogInitialize(initType) }

//go:linkname sceIncomingDialogOpen sceIncomingDialogOpen
func sceIncomingDialogOpen(dialogParam *Param) int32

func Open(dialogParam *Param) int32 { return sceIncomingDialogOpen(dialogParam) }

//go:linkname sceIncomingDialogGetStatus sceIncomingDialogGetStatus
func sceIncomingDialogGetStatus() int32

func GetStatus() int32 { return sceIncomingDialogGetStatus() }

//go:linkname sceIncomingDialogSwitchToDialog sceIncomingDialogSwitchToDialog
func sceIncomingDialogSwitchToDialog() int32

func SwitchToDialog() int32 { return sceIncomingDialogSwitchToDialog() }

//go:linkname sceIncomingDialogClose sceIncomingDialogClose
func sceIncomingDialogClose() int32

func Close() int32 { return sceIncomingDialogClose() }

//go:linkname sceIncomingDialogFinish sceIncomingDialogFinish
func sceIncomingDialogFinish() int32

func Finish() int32 { return sceIncomingDialogFinish() }
