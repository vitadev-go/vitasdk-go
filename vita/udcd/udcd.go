//go:build vita

// Generated from psp2/udcd.h.
package udcd

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// DeviceState matches SceUdcdDeviceState from psp2/udcd.h.
type DeviceState struct {
	Unk00          int32
	State          int32
	Cable          int32
	Connection     int32
	UseUSBCharging int32
	Unk14          int32
}

//go:linkname sceUdcdGetDeviceState sceUdcdGetDeviceState
func sceUdcdGetDeviceState(state *DeviceState) int32

func GetDeviceState(state *DeviceState) int32 { return sceUdcdGetDeviceState(state) }

//go:linkname sceUdcdGetDeviceInfo sceUdcdGetDeviceInfo
func sceUdcdGetDeviceInfo(devInfo *DeviceInfo) int32

func GetDeviceInfo(devInfo *DeviceInfo) int32 { return sceUdcdGetDeviceInfo(devInfo) }

//go:linkname sceUdcdGetDrvState sceUdcdGetDrvState
func sceUdcdGetDrvState(driverName *byte) int32

func GetDrvState(driverName *byte) int32 { return sceUdcdGetDrvState(driverName) }

//go:linkname sceUdcdRegisterCallback sceUdcdRegisterCallback
func sceUdcdRegisterCallback(cbid common.UID, state int32) int32

func RegisterCallback(cbid common.UID, state int32) int32 {
	return sceUdcdRegisterCallback(cbid, state)
}

//go:linkname sceUdcdUnregisterCallback sceUdcdUnregisterCallback
func sceUdcdUnregisterCallback(cbid common.UID) int32

func UnregisterCallback(cbid common.UID) int32 { return sceUdcdUnregisterCallback(cbid) }

//go:linkname sceUdcdWaitState sceUdcdWaitState
func sceUdcdWaitState(waitParam *WaitParam, timeout uint32) int32

func WaitState(waitParam *WaitParam, timeout uint32) int32 {
	return sceUdcdWaitState(waitParam, timeout)
}
