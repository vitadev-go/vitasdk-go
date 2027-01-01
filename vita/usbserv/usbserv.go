//go:build vita

// Generated from psp2/usbserv.h.
package usbserv

import (
	_ "unsafe"
)

//go:linkname sceUsbServAccessoryActivate sceUsbServAccessoryActivate
func sceUsbServAccessoryActivate() int32

func AccessoryActivate() int32 { return sceUsbServAccessoryActivate() }

//go:linkname sceUsbServAccessoryDeactivate sceUsbServAccessoryDeactivate
func sceUsbServAccessoryDeactivate() int32

func AccessoryDeactivate() int32 { return sceUsbServAccessoryDeactivate() }
