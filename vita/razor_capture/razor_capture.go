//go:build vita

// Generated from psp2/razor_capture.h.
package razor_capture

import (
	_ "unsafe"
)

//go:linkname sceRazorGpuCaptureSetTriggerNextFrame sceRazorGpuCaptureSetTriggerNextFrame
func sceRazorGpuCaptureSetTriggerNextFrame(filename *byte)

func RazorGpuCaptureSetTriggerNextFrame(filename *byte) {
	sceRazorGpuCaptureSetTriggerNextFrame(filename)
}

//go:linkname sceRazorGpuCaptureEnableSalvage sceRazorGpuCaptureEnableSalvage
func sceRazorGpuCaptureEnableSalvage(filename *byte)

func RazorGpuCaptureEnableSalvage(filename *byte) { sceRazorGpuCaptureEnableSalvage(filename) }
