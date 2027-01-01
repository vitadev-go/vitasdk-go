//go:build vita

// Generated from psp2common/touch.h.
package touch

// DeviceInfo matches SceTouchDeviceInfo from psp2common/touch.h.
type DeviceInfo struct {
	VendorID    uint16
	FirmwareRev uint16
	ConfigRev   uint16
	HWVersion   uint8
	VendorInfo  uint8
	Reserved    [4]uint8
}
