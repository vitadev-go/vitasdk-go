//go:build vita

// Generated from psp2/musicexport.h.
package musicexport

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// MusicExportParam matches MusicExportParam from psp2/musicexport.h.
type MusicExportParam struct {
	Reserved [128]byte
}

//go:linkname sceMusicExportFromFile sceMusicExportFromFile
func sceMusicExportFromFile(path *byte, param *MusicExportParam, workingMemory unsafe.Pointer, cancelCb unsafe.Pointer, progress unsafe.Pointer, user unsafe.Pointer, outPath *byte, outPathSize common.Size) int32

func FromFile(path *byte, param *MusicExportParam, workingMemory unsafe.Pointer, cancelCb unsafe.Pointer, progress unsafe.Pointer, user unsafe.Pointer, outPath *byte, outPathSize common.Size) int32 {
	return sceMusicExportFromFile(path, param, workingMemory, cancelCb, progress, user, outPath, outPathSize)
}
