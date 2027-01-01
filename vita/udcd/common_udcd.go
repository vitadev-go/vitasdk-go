//go:build vita

// Generated from psp2common/udcd.h.
package udcd

const (
	StatusConnectionNew         Status = 1
	StatusConnectionEstablished Status = 2
	StatusConnectionSuspended   Status = 4
	StatusCableDisconnected     Status = 0x10
	StatusCableConnected        Status = 0x20
	StatusDeactivated           Status = 0x100
	StatusActivated             Status = 0x200
	StatusIsCharging            Status = 0x400
	StatusUseUSBCharging        Status = 0x800
	StatusUnknown1000           Status = 0x1000
	StatusUnknown2000           Status = 0x2000
)

const (
	StatusDriverStarted    StatusDriver = 1
	StatusDriverRegistered StatusDriver = 2
)

// Status matches SceUdcdStatus from psp2common/udcd.h.
type Status uint16

// StatusDriver matches SceUdcdStatusDriver from psp2common/udcd.h.
type StatusDriver uint8

// DeviceInfo matches SceUdcdDeviceInfo from psp2common/udcd.h.
type DeviceInfo struct {
	Info [64]uint8
}

// WaitParam matches SceUdcdWaitParam from psp2common/udcd.h.
type WaitParam struct {
	Unk00      int32
	Status     int32
	Unk08      int32
	Unk0c      int32
	Unk10      int32
	DriverName *byte
}
