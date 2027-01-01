//go:build vita

// Generated from psp2/gps.h.
package gps

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// DeviceInfo is an opaque type matching struct SceGpsDeviceInfo from psp2/gps.h.
type DeviceInfo struct{}

// SatelliteData is an opaque type matching struct SceGpsSatelliteData from psp2/gps.h.
type SatelliteData struct{}

// PositionData is an opaque type matching struct SceGpsPositionData from psp2/gps.h.
type PositionData struct{}

// Status is an opaque type matching struct SceGpsStatus from psp2/gps.h.
type Status struct{}

//go:linkname _sceGpsClose _sceGpsClose
func _sceGpsClose() int32

func CloseRaw() int32 { return _sceGpsClose() }

//go:linkname _sceGpsGetData _sceGpsGetData
func _sceGpsGetData(pos *PositionData, sat *SatelliteData) int32

func GetDataRaw(pos *PositionData, sat *SatelliteData) int32 { return _sceGpsGetData(pos, sat) }

//go:linkname _sceGpsGetDeviceInfo _sceGpsGetDeviceInfo
func _sceGpsGetDeviceInfo(devInfo *DeviceInfo) int32

func GetDeviceInfoRaw(devInfo *DeviceInfo) int32 { return _sceGpsGetDeviceInfo(devInfo) }

//go:linkname _sceGpsGetState _sceGpsGetState
func _sceGpsGetState(state *Status) int32

func GetStateRaw(state *Status) int32 { return _sceGpsGetState(state) }

//go:linkname _sceGpsIoctl _sceGpsIoctl
func _sceGpsIoctl(ioctlCommand uint32, argSize common.Size, a4 *common.Size) int32

func IoctlRaw(ioctlCommand uint32, argSize common.Size, a4 *common.Size) int32 {
	return _sceGpsIoctl(ioctlCommand, argSize, a4)
}

//go:linkname _sceGpsIsDevice _sceGpsIsDevice
func _sceGpsIsDevice() int32

func IsDeviceRaw() int32 { return _sceGpsIsDevice() }

//go:linkname _sceGpsOpen _sceGpsOpen
func _sceGpsOpen(cbid common.UID) int32

func OpenRaw(cbid common.UID) int32 { return _sceGpsOpen(cbid) }

//go:linkname _sceGpsResumeCallback _sceGpsResumeCallback
func _sceGpsResumeCallback() int32

func ResumeCallbackRaw() int32 { return _sceGpsResumeCallback() }

//go:linkname _sceGpsSelectDevice _sceGpsSelectDevice
func _sceGpsSelectDevice(deviceType uint32) int32

func SelectDeviceRaw(deviceType uint32) int32 { return _sceGpsSelectDevice(deviceType) }

//go:linkname _sceGpsStart _sceGpsStart
func _sceGpsStart(mode uint32) int32

func StartRaw(mode uint32) int32 { return _sceGpsStart(mode) }

//go:linkname _sceGpsStop _sceGpsStop
func _sceGpsStop() int32

func StopRaw() int32 { return _sceGpsStop() }
