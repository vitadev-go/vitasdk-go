//go:build vita

// Generated from psp2/photo_review_dialog.h.
package photo_review_dialog

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
	"github.com/vitadev-go/vitasdk-go/vita/common_dialog"
)

// Param matches ScePhotoReviewDialogParam from psp2/photo_review_dialog.h.
type Param struct {
	SdkVersion         uint32
	CommonParam        common_dialog.Param
	Unk0x50            uint32
	Path               [1024]uint8
	InternalMemory     unsafe.Pointer
	InternalMemorySize common.Size
	Unk0x454           [32]uint8
}

// Result matches ScePhotoReviewDialogResult from psp2/photo_review_dialog.h.
type Result struct {
	Result   int32
	Unk0x04  int32
	Reserved [28]int8
}

//go:linkname scePhotoReviewDialogInit scePhotoReviewDialogInit
func scePhotoReviewDialogInit(param *Param) int32

func Init(param *Param) int32 { return scePhotoReviewDialogInit(param) }

//go:linkname scePhotoReviewDialogTerm scePhotoReviewDialogTerm
func scePhotoReviewDialogTerm() int32

func Term() int32 { return scePhotoReviewDialogTerm() }

//go:linkname scePhotoReviewDialogGetResult scePhotoReviewDialogGetResult
func scePhotoReviewDialogGetResult(result *Result) int32

func GetResult(result *Result) int32 { return scePhotoReviewDialogGetResult(result) }

//go:linkname scePhotoReviewDialogGetStatus scePhotoReviewDialogGetStatus
func scePhotoReviewDialogGetStatus() int32

func GetStatus() int32 { return scePhotoReviewDialogGetStatus() }

//go:linkname scePhotoReviewDialogAbort scePhotoReviewDialogAbort
func scePhotoReviewDialogAbort() int32

func Abort() int32 { return scePhotoReviewDialogAbort() }
