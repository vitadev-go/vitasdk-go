//go:build vita

// Generated from psp2/motion.h.
package motion

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	MagfieldUnstable MagFieldStability = 0
	MagfieldUnused   MagFieldStability = 1
	MagfieldStable   MagFieldStability = 2
)

const (
	ErrorDataInvalid     ErrorCode = 0x80360200
	ErrorReading         ErrorCode = 0x80360201
	ErrorNonInitErr      ErrorCode = 0x80360202
	ErrorStateInvalid    ErrorCode = 0x80360203
	ErrorCalibReadFail   ErrorCode = 0x80360204
	ErrorOutOfBounds     ErrorCode = 0x80360205
	ErrorNotSampling     ErrorCode = 0x80360206
	ErrorAlreadySampling ErrorCode = 0x80360207
	ErrorMemInUse        ErrorCode = 0x80360208
)

// MagFieldStability matches SceMotionMagFieldStability from psp2/motion.h.
type MagFieldStability uint8

// ErrorCode matches SceMotionErrorCode from psp2/motion.h.
type ErrorCode uint32

// State matches SceMotionState from psp2/motion.h.
type State struct {
	Timestamp         uint32
	Acceleration      common.FVector3
	AngularVelocity   common.FVector3
	Reserved1         [12]uint8
	DeviceQuat        common.FQuaternion
	RotationMatrix    common.FMatrix4
	NedMatrix         common.FMatrix4
	Reserved2         [4]uint8
	BasicOrientation  common.FVector3
	HostTimestamp     uint64
	Reserved3         [36]uint8
	MagFieldStability uint8
	Unknown           uint8
	Reserved4         [2]uint8
}

// SensorState matches SceMotionSensorState from psp2/motion.h.
type SensorState struct {
	Accelerometer common.FVector3
	Gyro          common.FVector3
	Reserved1     [12]uint8
	Timestamp     uint32
	Counter       uint32
	Reserved2     [4]uint8
	HostTimestamp uint64
	Unknown       uint8
	Reserved3     [7]uint8
}

// DeviceLocation matches SceMotionDeviceLocation from psp2/motion.h.
type DeviceLocation struct {
	Accelerometer common.FVector3
	Gyro          common.FVector3
	Reserved      [24]uint8
}

//go:linkname sceMotionGetState sceMotionGetState
func sceMotionGetState(motionState *State) int32

func GetState(motionState *State) int32 { return sceMotionGetState(motionState) }

//go:linkname sceMotionGetSensorState sceMotionGetSensorState
func sceMotionGetSensorState(sensorState *SensorState, numRecords int32) int32

func GetSensorState(sensorState *SensorState, numRecords int32) int32 {
	return sceMotionGetSensorState(sensorState, numRecords)
}

//go:linkname sceMotionGetDeviceLocation sceMotionGetDeviceLocation
func sceMotionGetDeviceLocation(deviceLocation *DeviceLocation) int32

func GetDeviceLocation(deviceLocation *DeviceLocation) int32 {
	return sceMotionGetDeviceLocation(deviceLocation)
}

//go:linkname sceMotionGetBasicOrientation sceMotionGetBasicOrientation
func sceMotionGetBasicOrientation(basicOrientation *common.FVector3) int32

func GetBasicOrientation(basicOrientation *common.FVector3) int32 {
	return sceMotionGetBasicOrientation(basicOrientation)
}

//go:linkname sceMotionRotateYaw sceMotionRotateYaw
func sceMotionRotateYaw(radians float32) int32

func RotateYaw(radians float32) int32 { return sceMotionRotateYaw(radians) }

//go:linkname sceMotionGetTiltCorrection sceMotionGetTiltCorrection
func sceMotionGetTiltCorrection() int32

func GetTiltCorrection() int32 { return sceMotionGetTiltCorrection() }

//go:linkname sceMotionSetTiltCorrection sceMotionSetTiltCorrection
func sceMotionSetTiltCorrection(setValue int32) int32

func SetTiltCorrection(setValue int32) int32 { return sceMotionSetTiltCorrection(setValue) }

//go:linkname sceMotionGetDeadband sceMotionGetDeadband
func sceMotionGetDeadband() int32

func GetDeadband() int32 { return sceMotionGetDeadband() }

//go:linkname sceMotionSetDeadband sceMotionSetDeadband
func sceMotionSetDeadband(setValue int32) int32

func SetDeadband(setValue int32) int32 { return sceMotionSetDeadband(setValue) }

//go:linkname sceMotionGetGyroBiasCorrection sceMotionGetGyroBiasCorrection
func sceMotionGetGyroBiasCorrection() int32

func GetGyroBiasCorrection() int32 { return sceMotionGetGyroBiasCorrection() }

//go:linkname sceMotionSetGyroBiasCorrection sceMotionSetGyroBiasCorrection
func sceMotionSetGyroBiasCorrection(setValue int32) int32

func SetGyroBiasCorrection(setValue int32) int32 { return sceMotionSetGyroBiasCorrection(setValue) }

//go:linkname sceMotionSetAngleThreshold sceMotionSetAngleThreshold
func sceMotionSetAngleThreshold(angle float32) int32

func SetAngleThreshold(angle float32) int32 { return sceMotionSetAngleThreshold(angle) }

//go:linkname sceMotionGetAngleThreshold sceMotionGetAngleThreshold
func sceMotionGetAngleThreshold() float32

func GetAngleThreshold() float32 { return sceMotionGetAngleThreshold() }

//go:linkname sceMotionReset sceMotionReset
func sceMotionReset() int32

func Reset() int32 { return sceMotionReset() }

//go:linkname sceMotionMagnetometerOn sceMotionMagnetometerOn
func sceMotionMagnetometerOn() int32

func MagnetometerOn() int32 { return sceMotionMagnetometerOn() }

//go:linkname sceMotionMagnetometerOff sceMotionMagnetometerOff
func sceMotionMagnetometerOff() int32

func MagnetometerOff() int32 { return sceMotionMagnetometerOff() }

//go:linkname sceMotionGetMagnetometerState sceMotionGetMagnetometerState
func sceMotionGetMagnetometerState() int32

func GetMagnetometerState() int32 { return sceMotionGetMagnetometerState() }

//go:linkname sceMotionStartSampling sceMotionStartSampling
func sceMotionStartSampling() int32

func StartSampling() int32 { return sceMotionStartSampling() }

//go:linkname sceMotionStopSampling sceMotionStopSampling
func sceMotionStopSampling() int32

func StopSampling() int32 { return sceMotionStopSampling() }
