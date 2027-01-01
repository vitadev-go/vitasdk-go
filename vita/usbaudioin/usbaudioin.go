//go:build vita

// Generated from psp2/usbaudioin.h.
package usbaudioin

import (
	"unsafe"
)

const (
	UsbaudioInErrorInvalidArgument               ErrorCode = 0x803e0001
	UsbaudioInErrorDuplicateID                   ErrorCode = 0x803e0002
	UsbaudioInErrorNoMemory                      ErrorCode = 0x803e0003
	UsbaudioInErrorDeviceNotFound                ErrorCode = 0x803e0004
	UsbaudioInErrorNotSupported                  ErrorCode = 0x803e0005
	UsbaudioInErrorCannotGetPortOwnership        ErrorCode = 0x803e0006
	UsbaudioInErrorPortIsAlreadyOpened           ErrorCode = 0x803e0007
	UsbaudioInErrorProcessHasNotADeviceOwnership ErrorCode = 0x803e0008
	UsbaudioInErrorFailedToReadStream            ErrorCode = 0x803e0009
	UsbaudioInErrorDeviceWasHalted               ErrorCode = 0x803e000a
	UsbaudioInErrorNoDataToRead                  ErrorCode = 0x803e000b
	UsbaudioInErrorFailedToCopyBuffer            ErrorCode = 0x803e000c
	UsbaudioInErrorFailedToRequestIsochronous    ErrorCode = 0x803e000d
	UsbaudioInErrorTimeout                       ErrorCode = 0x803e000e
	UsbaudioInErrorProcessCannotOpenMoreDevice   ErrorCode = 0x803e000f
)

// ErrorCode matches SceUsbAudioInErrorCode from psp2/usbaudioin.h.
type ErrorCode uint32

// DeviceInfo matches SceUsbAudioInDeviceInfo from psp2/usbaudioin.h.
type DeviceInfo struct {
	Vendor   uint16
	Product  uint16
	Reserved [5]uint32
}

// DeviceListItem matches SceUsbAudioInDeviceListItem from psp2/usbaudioin.h.
type DeviceListItem struct {
	DeviceID uint32
}

//go:linkname sceUsbAudioInOpenDevice sceUsbAudioInOpenDevice
func sceUsbAudioInOpenDevice(deviceID uint32, bits int32, rate int32) int32

func OpenDevice(deviceID uint32, bits int32, rate int32) int32 {
	return sceUsbAudioInOpenDevice(deviceID, bits, rate)
}

//go:linkname sceUsbAudioInCloseDevice sceUsbAudioInCloseDevice
func sceUsbAudioInCloseDevice(deviceID uint32) int32

func CloseDevice(deviceID uint32) int32 { return sceUsbAudioInCloseDevice(deviceID) }

//go:linkname sceUsbAudioInGetDeviceIdList sceUsbAudioInGetDeviceIdList
func sceUsbAudioInGetDeviceIdList(list *DeviceListItem, deviceCount *uint32, listSize uint32) int32

func GetDeviceIdList(list *DeviceListItem, deviceCount *uint32, listSize uint32) int32 {
	return sceUsbAudioInGetDeviceIdList(list, deviceCount, listSize)
}

//go:linkname sceUsbAudioInGetDeviceInformation sceUsbAudioInGetDeviceInformation
func sceUsbAudioInGetDeviceInformation(deviceID uint32, info *DeviceInfo) int32

func GetDeviceInformation(deviceID uint32, info *DeviceInfo) int32 {
	return sceUsbAudioInGetDeviceInformation(deviceID, info)
}

//go:linkname sceUsbAudioInGetMaxValueOfVolume sceUsbAudioInGetMaxValueOfVolume
func sceUsbAudioInGetMaxValueOfVolume(deviceID uint32, volume *uint32) int32

func GetMaxValueOfVolume(deviceID uint32, volume *uint32) int32 {
	return sceUsbAudioInGetMaxValueOfVolume(deviceID, volume)
}

//go:linkname sceUsbAudioInGetMinValueOfVolume sceUsbAudioInGetMinValueOfVolume
func sceUsbAudioInGetMinValueOfVolume(deviceID uint32, volume *uint32) int32

func GetMinValueOfVolume(deviceID uint32, volume *uint32) int32 {
	return sceUsbAudioInGetMinValueOfVolume(deviceID, volume)
}

//go:linkname sceUsbAudioInSetCurrentValueOfVolume sceUsbAudioInSetCurrentValueOfVolume
func sceUsbAudioInSetCurrentValueOfVolume(deviceID uint32, volume uint32) int32

func SetCurrentValueOfVolume(deviceID uint32, volume uint32) int32 {
	return sceUsbAudioInSetCurrentValueOfVolume(deviceID, volume)
}

//go:linkname sceUsbAudioInInput sceUsbAudioInInput
func sceUsbAudioInInput(deviceID uint32, buffer unsafe.Pointer) int32

func Input(deviceID uint32, buffer unsafe.Pointer) int32 { return sceUsbAudioInInput(deviceID, buffer) }
