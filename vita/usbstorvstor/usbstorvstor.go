//go:build vita

// Generated from psp2/usbstorvstor.h.
package usbstorvstor

import (
	_ "unsafe"
)

const (
	UsbstorVstorTypeFAT   UsbstorVstorType = 0
	UsbstorVstorTypeCdrom UsbstorVstorType = 5
)

// UsbstorVstorType matches SceUsbstorVstorType from psp2/usbstorvstor.h.
type UsbstorVstorType uint8

//go:linkname sceUsbstorVStorSetImgFilePath sceUsbstorVStorSetImgFilePath
func sceUsbstorVStorSetImgFilePath(path *byte) int32

func SetImgFilePath(path *byte) int32 { return sceUsbstorVStorSetImgFilePath(path) }

//go:linkname sceUsbstorVStorSetDeviceInfo sceUsbstorVStorSetDeviceInfo
func sceUsbstorVStorSetDeviceInfo(name *byte, version *byte) int32

func SetDeviceInfo(name *byte, version *byte) int32 {
	return sceUsbstorVStorSetDeviceInfo(name, version)
}

//go:linkname sceUsbstorVStorStart sceUsbstorVStorStart
func sceUsbstorVStorStart(type_ UsbstorVstorType) int32

func Start(type_ UsbstorVstorType) int32 { return sceUsbstorVStorStart(type_) }

//go:linkname sceUsbstorVStorStop sceUsbstorVStorStop
func sceUsbstorVStorStop() int32

func Stop() int32 { return sceUsbstorVStorStop() }
