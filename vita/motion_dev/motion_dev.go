//go:build vita

// Generated from psp2/motion_dev.h.
package motion_dev

import (
	_ "unsafe"
)

// AccCalibData is an opaque type matching struct SceMotionDevAccCalibData from psp2/motion_dev.h.
type AccCalibData struct{}

// CalibrationData is an opaque type matching struct SceMotionDevCalibrationData from psp2/motion_dev.h.
type CalibrationData struct{}

// CalibrationHeader is an opaque type matching struct SceMotionDevCalibrationHeader from psp2/motion_dev.h.
type CalibrationHeader struct{}

// MagnCalibData is an opaque type matching struct SceMotionDevMagnCalibData from psp2/motion_dev.h.
type MagnCalibData struct{}

// DeviceInfo is an opaque type matching struct SceMotionDevDeviceInfo from psp2/motion_dev.h.
type DeviceInfo struct{}

// DeviceLocation is an opaque type matching struct SceMotionDevDeviceLocation from psp2/motion_dev.h.
type DeviceLocation struct{}

// GyroBiasData is an opaque type matching struct SceMotionDevGyroBiasData from psp2/motion_dev.h.
type GyroBiasData struct{}

// GyroCalibData is an opaque type matching struct SceMotionDevGyroCalibData from psp2/motion_dev.h.
type GyroCalibData struct{}

// ModeInfo is an opaque type matching struct SceMotionDevModeInfo from psp2/motion_dev.h.
type ModeInfo struct{}

// Data is an opaque type matching struct SceMotionDevData from psp2/motion_dev.h.
type Data struct{}

//go:linkname sceMotionDevGetAccCalibData sceMotionDevGetAccCalibData
func sceMotionDevGetAccCalibData(data *AccCalibData) int32

func GetAccCalibData(data *AccCalibData) int32 { return sceMotionDevGetAccCalibData(data) }

//go:linkname sceMotionDevGetAccCalibData2 sceMotionDevGetAccCalibData2
func sceMotionDevGetAccCalibData2(port int32, data *AccCalibData) int32

func GetAccCalibData2(port int32, data *AccCalibData) int32 {
	return sceMotionDevGetAccCalibData2(port, data)
}

//go:linkname sceMotionDevGetCalibrationData sceMotionDevGetCalibrationData
func sceMotionDevGetCalibrationData(blockID uint32, data *CalibrationData, dataNum uint32) int32

func GetCalibrationData(blockID uint32, data *CalibrationData, dataNum uint32) int32 {
	return sceMotionDevGetCalibrationData(blockID, data, dataNum)
}

//go:linkname sceMotionDevGetCalibrationHeader sceMotionDevGetCalibrationHeader
func sceMotionDevGetCalibrationHeader(blockID uint32, calibHeader *CalibrationHeader) int32

func GetCalibrationHeader(blockID uint32, calibHeader *CalibrationHeader) int32 {
	return sceMotionDevGetCalibrationHeader(blockID, calibHeader)
}

//go:linkname sceMotionDevGetCurrentMagnCalibData sceMotionDevGetCurrentMagnCalibData
func sceMotionDevGetCurrentMagnCalibData(data *MagnCalibData) int32

func GetCurrentMagnCalibData(data *MagnCalibData) int32 {
	return sceMotionDevGetCurrentMagnCalibData(data)
}

//go:linkname sceMotionDevGetCurrentMagnStabilityLevel sceMotionDevGetCurrentMagnStabilityLevel
func sceMotionDevGetCurrentMagnStabilityLevel(level *uint32) int32

func GetCurrentMagnStabilityLevel(level *uint32) int32 {
	return sceMotionDevGetCurrentMagnStabilityLevel(level)
}

//go:linkname sceMotionDevGetDeviceInfo sceMotionDevGetDeviceInfo
func sceMotionDevGetDeviceInfo(deviceInfo *DeviceInfo) int32

func GetDeviceInfo(deviceInfo *DeviceInfo) int32 { return sceMotionDevGetDeviceInfo(deviceInfo) }

//go:linkname sceMotionDevGetDeviceLocation sceMotionDevGetDeviceLocation
func sceMotionDevGetDeviceLocation(location *DeviceLocation) int32

func GetDeviceLocation(location *DeviceLocation) int32 {
	return sceMotionDevGetDeviceLocation(location)
}

//go:linkname sceMotionDevGetFactoryMagnCalibData sceMotionDevGetFactoryMagnCalibData
func sceMotionDevGetFactoryMagnCalibData(data *MagnCalibData) int32

func GetFactoryMagnCalibData(data *MagnCalibData) int32 {
	return sceMotionDevGetFactoryMagnCalibData(data)
}

//go:linkname sceMotionDevGetGyroBias sceMotionDevGetGyroBias
func sceMotionDevGetGyroBias(bias *GyroBiasData) int32

func GetGyroBias(bias *GyroBiasData) int32 { return sceMotionDevGetGyroBias(bias) }

//go:linkname sceMotionDevGetGyroBias2 sceMotionDevGetGyroBias2
func sceMotionDevGetGyroBias2(port int32, bias *GyroBiasData) int32

func GetGyroBias2(port int32, bias *GyroBiasData) int32 { return sceMotionDevGetGyroBias2(port, bias) }

//go:linkname sceMotionDevGetGyroCalibData sceMotionDevGetGyroCalibData
func sceMotionDevGetGyroCalibData(data *GyroCalibData) int32

func GetGyroCalibData(data *GyroCalibData) int32 { return sceMotionDevGetGyroCalibData(data) }

//go:linkname sceMotionDevGetGyroCalibData2 sceMotionDevGetGyroCalibData2
func sceMotionDevGetGyroCalibData2(port int32, data *GyroCalibData) int32

func GetGyroCalibData2(port int32, data *GyroCalibData) int32 {
	return sceMotionDevGetGyroCalibData2(port, data)
}

//go:linkname sceMotionDevGetMeasMode sceMotionDevGetMeasMode
func sceMotionDevGetMeasMode(modeInfo *ModeInfo) int32

func GetMeasMode(modeInfo *ModeInfo) int32 { return sceMotionDevGetMeasMode(modeInfo) }

//go:linkname sceMotionDevIsReady sceMotionDevIsReady
func sceMotionDevIsReady() int32

func IsReady() int32 { return sceMotionDevIsReady() }

//go:linkname sceMotionDevMagnSamplingStart sceMotionDevMagnSamplingStart
func sceMotionDevMagnSamplingStart() int32

func MagnSamplingStart() int32 { return sceMotionDevMagnSamplingStart() }

//go:linkname sceMotionDevMagnSamplingStop sceMotionDevMagnSamplingStop
func sceMotionDevMagnSamplingStop() int32

func MagnSamplingStop() int32 { return sceMotionDevMagnSamplingStop() }

//go:linkname sceMotionDevRead sceMotionDevRead
func sceMotionDevRead(data *Data, dataNum int32, info *uint32) int32

func Read(data *Data, dataNum int32, info *uint32) int32 {
	return sceMotionDevRead(data, dataNum, info)
}

//go:linkname sceMotionDevRead2 sceMotionDevRead2
func sceMotionDevRead2(port int32, data *Data, dataNum int32, info *uint32) int32

func Read2(port int32, data *Data, dataNum int32, info *uint32) int32 {
	return sceMotionDevRead2(port, data, dataNum, info)
}

//go:linkname sceMotionDevReadForMagnCalib sceMotionDevReadForMagnCalib
func sceMotionDevReadForMagnCalib(data *Data, dataNum int32) int32

func ReadForMagnCalib(data *Data, dataNum int32) int32 {
	return sceMotionDevReadForMagnCalib(data, dataNum)
}

//go:linkname sceMotionDevSamplingStart sceMotionDevSamplingStart
func sceMotionDevSamplingStart() int32

func SamplingStart() int32 { return sceMotionDevSamplingStart() }

//go:linkname sceMotionDevSamplingStart2 sceMotionDevSamplingStart2
func sceMotionDevSamplingStart2(port int32) int32

func SamplingStart2(port int32) int32 { return sceMotionDevSamplingStart2(port) }

//go:linkname sceMotionDevSamplingStop sceMotionDevSamplingStop
func sceMotionDevSamplingStop() int32

func SamplingStop() int32 { return sceMotionDevSamplingStop() }

//go:linkname sceMotionDevSamplingStop2 sceMotionDevSamplingStop2
func sceMotionDevSamplingStop2(port int32) int32

func SamplingStop2(port int32) int32 { return sceMotionDevSamplingStop2(port) }

//go:linkname sceMotionDevSetSamplingMode sceMotionDevSetSamplingMode
func sceMotionDevSetSamplingMode(mode uint32) int32

func SetSamplingMode(mode uint32) int32 { return sceMotionDevSetSamplingMode(mode) }

//go:linkname sceMotionDevUpdateMagnCalibData sceMotionDevUpdateMagnCalibData
func sceMotionDevUpdateMagnCalibData(data *MagnCalibData, tag *uint32) int32

func UpdateMagnCalibData(data *MagnCalibData, tag *uint32) int32 {
	return sceMotionDevUpdateMagnCalibData(data, tag)
}

//go:linkname sceMotionDevUpdateMagnStabilityLevel sceMotionDevUpdateMagnStabilityLevel
func sceMotionDevUpdateMagnStabilityLevel(level uint32) int32

func UpdateMagnStabilityLevel(level uint32) int32 { return sceMotionDevUpdateMagnStabilityLevel(level) }
