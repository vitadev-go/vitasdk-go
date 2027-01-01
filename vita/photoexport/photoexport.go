//go:build vita

// Generated from psp2/photoexport.h.
package photoexport

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// PhotoExportParam matches PhotoExportParam from psp2/photoexport.h.
type PhotoExportParam struct {
	Version     int32
	PhotoTitle  *uint32
	GameTitle   *uint32
	GameComment *uint32
	Reserved    [8]int32
}

//go:linkname scePhotoExportFromData scePhotoExportFromData
func scePhotoExportFromData(data unsafe.Pointer, size common.Size, param *PhotoExportParam, workingMemory unsafe.Pointer, cancelCb unsafe.Pointer, user unsafe.Pointer, outPath *byte, outPathSize common.Size) int32

func FromData(data unsafe.Pointer, size common.Size, param *PhotoExportParam, workingMemory unsafe.Pointer, cancelCb unsafe.Pointer, user unsafe.Pointer, outPath *byte, outPathSize common.Size) int32 {
	return scePhotoExportFromData(data, size, param, workingMemory, cancelCb, user, outPath, outPathSize)
}

//go:linkname scePhotoExportFromFile scePhotoExportFromFile
func scePhotoExportFromFile(path *byte, param *PhotoExportParam, workingMemory unsafe.Pointer, cancelCb unsafe.Pointer, user unsafe.Pointer, outPath *byte, outPathSize common.Size) int32

func FromFile(path *byte, param *PhotoExportParam, workingMemory unsafe.Pointer, cancelCb unsafe.Pointer, user unsafe.Pointer, outPath *byte, outPathSize common.Size) int32 {
	return scePhotoExportFromFile(path, param, workingMemory, cancelCb, user, outPath, outPathSize)
}
