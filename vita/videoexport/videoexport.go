//go:build vita

// Generated from psp2/videoexport.h.
package videoexport

import (
	"unsafe"
)

// VideoExportInputParam matches VideoExportInputParam from psp2/videoexport.h.
type VideoExportInputParam struct {
	Path     [1024]byte
	Reserved [64]byte
}

// VideoExportOutputParam matches VideoExportOutputParam from psp2/videoexport.h.
type VideoExportOutputParam struct {
	Path     [1024]byte
	Reserved [8]byte
}

//go:linkname sceVideoExportFromFile sceVideoExportFromFile
func sceVideoExportFromFile(inParam *VideoExportInputParam, unk int32, workingMemory unsafe.Pointer, cancelCb unsafe.Pointer, progress unsafe.Pointer, user unsafe.Pointer, unk2 int32, outParam *VideoExportOutputParam) int32

func FromFile(inParam *VideoExportInputParam, unk int32, workingMemory unsafe.Pointer, cancelCb unsafe.Pointer, progress unsafe.Pointer, user unsafe.Pointer, unk2 int32, outParam *VideoExportOutputParam) int32 {
	return sceVideoExportFromFile(inParam, unk, workingMemory, cancelCb, progress, user, unk2, outParam)
}
