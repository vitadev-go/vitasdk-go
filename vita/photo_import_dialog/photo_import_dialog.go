//go:build vita

// Generated from psp2/photo_import_dialog.h.
package photo_import_dialog

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common_dialog"
)

// ImportInfo matches ScePhotoImportDialogImportInfo from psp2/photo_import_dialog.h.
type ImportInfo struct {
	Path     [1024]byte
	Unk0x400 [256]byte
	Unk0x500 [32]uint8
	Unk0x520 int32
	Unk0x524 int32
	Unk0x528 int32
	Unk0x52c int32
}

// Param matches ScePhotoImportDialogParam from psp2/photo_import_dialog.h.
type Param struct {
	SdkVersion  uint32
	CommonParam common_dialog.Param
	Unk0x50     uint32
	Unk0x54     uint32
	Unk0x58     uint32
	Unk0x5c     unsafe.Pointer
	Unk0x60     [32]uint8
}

// Result matches ScePhotoImportDialogResult from psp2/photo_import_dialog.h.
type Result struct {
	Result   int32
	Unk0x04  int32
	Reserved [32]int8
}

//go:linkname scePhotoImportDialogInit scePhotoImportDialogInit
func scePhotoImportDialogInit(param *Param) int32

func Init(param *Param) int32 { return scePhotoImportDialogInit(param) }

//go:linkname scePhotoImportDialogTerm scePhotoImportDialogTerm
func scePhotoImportDialogTerm() int32

func Term() int32 { return scePhotoImportDialogTerm() }

//go:linkname scePhotoImportDialogGetResult scePhotoImportDialogGetResult
func scePhotoImportDialogGetResult(result *Result) int32

func GetResult(result *Result) int32 { return scePhotoImportDialogGetResult(result) }

//go:linkname scePhotoImportDialogGetStatus scePhotoImportDialogGetStatus
func scePhotoImportDialogGetStatus() int32

func GetStatus() int32 { return scePhotoImportDialogGetStatus() }

//go:linkname scePhotoImportDialogAbort scePhotoImportDialogAbort
func scePhotoImportDialogAbort() int32

func Abort() int32 { return scePhotoImportDialogAbort() }
