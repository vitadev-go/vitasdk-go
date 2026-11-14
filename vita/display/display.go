//go:build vita

// Package display provides Go bindings for Vita display APIs.
package display

import "unsafe"

// FrameBuf matches SceDisplayFrameBuf from psp2common/display.h.
type FrameBuf struct {
	Size        uint32
	Base        unsafe.Pointer
	Pitch       uint32
	PixelFormat uint32
	Width       uint32
	Height      uint32
}

const (
	PixelFormatA8B8G8R8 uint32 = 0
	SetBufImmediate     int32  = 0
	SetBufNextFrame     int32  = 1
)

//go:linkname sceDisplaySetFrameBuf sceDisplaySetFrameBuf
//go:noescape
func sceDisplaySetFrameBuf(frame *FrameBuf, sync int32) int32

//go:linkname sceDisplayWaitVblankStart sceDisplayWaitVblankStart
func sceDisplayWaitVblankStart() int32

// SetFrameBuf selects the active display framebuffer.
func SetFrameBuf(frame *FrameBuf, sync int32) int32 {
	return sceDisplaySetFrameBuf(frame, sync)
}

// WaitVblankStart waits for the next vertical blank.
func WaitVblankStart() int32 {
	return sceDisplayWaitVblankStart()
}
