//go:build vita

// Generated from psp2/power.h.
package power

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

//go:linkname scePowerRegisterCallback scePowerRegisterCallback
func scePowerRegisterCallback(cbid common.UID) int32

func RegisterCallback(cbid common.UID) int32 { return scePowerRegisterCallback(cbid) }

//go:linkname scePowerUnregisterCallback scePowerUnregisterCallback
func scePowerUnregisterCallback(cbid common.UID) int32

func UnregisterCallback(cbid common.UID) int32 { return scePowerUnregisterCallback(cbid) }

//go:linkname scePowerIsBatteryCharging scePowerIsBatteryCharging
func scePowerIsBatteryCharging() int32

func IsBatteryCharging() int32 { return scePowerIsBatteryCharging() }

//go:linkname scePowerGetBatteryLifePercent scePowerGetBatteryLifePercent
func scePowerGetBatteryLifePercent() int32

func GetBatteryLifePercent() int32 { return scePowerGetBatteryLifePercent() }

//go:linkname scePowerSetConfigurationMode scePowerSetConfigurationMode
func scePowerSetConfigurationMode(mode int32) int32

func SetConfigurationMode(mode int32) int32 { return scePowerSetConfigurationMode(mode) }

//go:linkname scePowerIsSuspendRequired scePowerIsSuspendRequired
func scePowerIsSuspendRequired() int32

func IsSuspendRequired() int32 { return scePowerIsSuspendRequired() }

//go:linkname scePowerIsPowerOnline scePowerIsPowerOnline
func scePowerIsPowerOnline() int32

func IsPowerOnline() int32 { return scePowerIsPowerOnline() }

//go:linkname scePowerGetBatteryLifeTime scePowerGetBatteryLifeTime
func scePowerGetBatteryLifeTime() int32

func GetBatteryLifeTime() int32 { return scePowerGetBatteryLifeTime() }

//go:linkname scePowerGetBatteryRemainCapacity scePowerGetBatteryRemainCapacity
func scePowerGetBatteryRemainCapacity() int32

func GetBatteryRemainCapacity() int32 { return scePowerGetBatteryRemainCapacity() }

//go:linkname scePowerIsLowBattery scePowerIsLowBattery
func scePowerIsLowBattery() int32

func IsLowBattery() int32 { return scePowerIsLowBattery() }

//go:linkname scePowerGetBatteryFullCapacity scePowerGetBatteryFullCapacity
func scePowerGetBatteryFullCapacity() int32

func GetBatteryFullCapacity() int32 { return scePowerGetBatteryFullCapacity() }

//go:linkname scePowerGetBatteryTemp scePowerGetBatteryTemp
func scePowerGetBatteryTemp() int32

func GetBatteryTemp() int32 { return scePowerGetBatteryTemp() }

//go:linkname scePowerGetBatteryVolt scePowerGetBatteryVolt
func scePowerGetBatteryVolt() int32

func GetBatteryVolt() int32 { return scePowerGetBatteryVolt() }

//go:linkname scePowerGetBatterySOH scePowerGetBatterySOH
func scePowerGetBatterySOH() int32

func GetBatterySOH() int32 { return scePowerGetBatterySOH() }

//go:linkname scePowerGetBatteryCycleCount scePowerGetBatteryCycleCount
func scePowerGetBatteryCycleCount() int32

func GetBatteryCycleCount() int32 { return scePowerGetBatteryCycleCount() }

//go:linkname scePowerGetArmClockFrequency scePowerGetArmClockFrequency
func scePowerGetArmClockFrequency() int32

func GetArmClockFrequency() int32 { return scePowerGetArmClockFrequency() }

//go:linkname scePowerGetBusClockFrequency scePowerGetBusClockFrequency
func scePowerGetBusClockFrequency() int32

func GetBusClockFrequency() int32 { return scePowerGetBusClockFrequency() }

//go:linkname scePowerGetGpuClockFrequency scePowerGetGpuClockFrequency
func scePowerGetGpuClockFrequency() int32

func GetGpuClockFrequency() int32 { return scePowerGetGpuClockFrequency() }

//go:linkname scePowerGetGpuXbarClockFrequency scePowerGetGpuXbarClockFrequency
func scePowerGetGpuXbarClockFrequency() int32

func GetGpuXbarClockFrequency() int32 { return scePowerGetGpuXbarClockFrequency() }

//go:linkname scePowerRequestColdReset scePowerRequestColdReset
func scePowerRequestColdReset() int32

func RequestColdReset() int32 { return scePowerRequestColdReset() }

//go:linkname scePowerRequestStandby scePowerRequestStandby
func scePowerRequestStandby() int32

func RequestStandby() int32 { return scePowerRequestStandby() }

//go:linkname scePowerRequestSuspend scePowerRequestSuspend
func scePowerRequestSuspend() int32

func RequestSuspend() int32 { return scePowerRequestSuspend() }

//go:linkname scePowerRequestDisplayOn scePowerRequestDisplayOn
func scePowerRequestDisplayOn() int32

func RequestDisplayOn() int32 { return scePowerRequestDisplayOn() }

//go:linkname scePowerRequestDisplayOff scePowerRequestDisplayOff
func scePowerRequestDisplayOff() int32

func RequestDisplayOff() int32 { return scePowerRequestDisplayOff() }

//go:linkname scePowerSetArmClockFrequency scePowerSetArmClockFrequency
func scePowerSetArmClockFrequency(freq int32) int32

func SetArmClockFrequency(freq int32) int32 { return scePowerSetArmClockFrequency(freq) }

//go:linkname scePowerSetBusClockFrequency scePowerSetBusClockFrequency
func scePowerSetBusClockFrequency(freq int32) int32

func SetBusClockFrequency(freq int32) int32 { return scePowerSetBusClockFrequency(freq) }

//go:linkname scePowerSetGpuClockFrequency scePowerSetGpuClockFrequency
func scePowerSetGpuClockFrequency(freq int32) int32

func SetGpuClockFrequency(freq int32) int32 { return scePowerSetGpuClockFrequency(freq) }

//go:linkname scePowerSetGpuXbarClockFrequency scePowerSetGpuXbarClockFrequency
func scePowerSetGpuXbarClockFrequency(freq int32) int32

func SetGpuXbarClockFrequency(freq int32) int32 { return scePowerSetGpuXbarClockFrequency(freq) }

//go:linkname scePowerSetUsingWireless scePowerSetUsingWireless
func scePowerSetUsingWireless(enabled int32) int32

func SetUsingWireless(enabled int32) int32 { return scePowerSetUsingWireless(enabled) }

//go:linkname scePowerGetUsingWireless scePowerGetUsingWireless
func scePowerGetUsingWireless() int32

func GetUsingWireless() int32 { return scePowerGetUsingWireless() }
