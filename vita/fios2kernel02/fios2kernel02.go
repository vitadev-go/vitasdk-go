//go:build vita

// Generated from psp2/fios2kernel02.h.
package fios2kernel02

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// Scefioskerneloverlaygetlist02Opt matches sceFiosKernelOverlayGetList02_opt from psp2/fios2kernel02.h.
type Scefioskerneloverlaygetlist02Opt struct {
	OutIDs           *OverlayID
	MaxIDs           common.Size
	ActualIDs        *common.Size
	OutIDsBufferSize common.Size
	Reserved         [2]uint32
}

// Scefioskerneloverlaygetrecommendedscheduler02Opt matches sceFiosKernelOverlayGetRecommendedScheduler02_opt from psp2/fios2kernel02.h.
type Scefioskerneloverlaygetrecommendedscheduler02Opt struct {
	Reserved [2]uint32
}

// Scefioskerneloverlayresolvesync02Opt matches sceFiosKernelOverlayResolveSync02_opt from psp2/fios2kernel02.h.
type Scefioskerneloverlayresolvesync02Opt struct {
	OutPath           *byte
	MaxPath           common.Size
	Reserved0         uint32
	OutPathBufferSize common.Size
	Reserved1         [2]uint32
}

// Scefioskerneloverlayresolvewithrangesync02Opt matches sceFiosKernelOverlayResolveWithRangeSync02_opt from psp2/fios2kernel02.h.
type Scefioskerneloverlayresolvewithrangesync02Opt struct {
	OutPath           *byte
	MaxPath           common.Size
	MinOrder          uint8
	MaxOrder          uint8
	Reserved0         [2]uint8
	Reserved1         uint32
	OutPathBufferSize common.Size
	Reserved2         [2]uint32
}

//go:linkname sceFiosKernelOverlayAddForProcess02 sceFiosKernelOverlayAddForProcess02
func sceFiosKernelOverlayAddForProcess02(pid common.UID, overlay *Overlay, outID *OverlayID) int32

func OverlayAddForProcess02(pid common.UID, overlay *Overlay, outID *OverlayID) int32 {
	return sceFiosKernelOverlayAddForProcess02(pid, overlay, outID)
}

//go:linkname sceFiosKernelOverlayGetInfoForProcess02 sceFiosKernelOverlayGetInfoForProcess02
func sceFiosKernelOverlayGetInfoForProcess02(pid common.UID, id OverlayID, outOverlay *Overlay) int32

func OverlayGetInfoForProcess02(pid common.UID, id OverlayID, outOverlay *Overlay) int32 {
	return sceFiosKernelOverlayGetInfoForProcess02(pid, id, outOverlay)
}

//go:linkname sceFiosKernelOverlayGetList02 sceFiosKernelOverlayGetList02
func sceFiosKernelOverlayGetList02(pid common.UID, minOrder uint8, maxOrder uint8, opt *Scefioskerneloverlaygetlist02Opt) int32

func OverlayGetList02(pid common.UID, minOrder uint8, maxOrder uint8, opt *Scefioskerneloverlaygetlist02Opt) int32 {
	return sceFiosKernelOverlayGetList02(pid, minOrder, maxOrder, opt)
}

//go:linkname sceFiosKernelOverlayGetRecommendedScheduler02 sceFiosKernelOverlayGetRecommendedScheduler02
func sceFiosKernelOverlayGetRecommendedScheduler02(schedulerCount int32, partiallyResolvedPath *byte, opt *Scefioskerneloverlaygetrecommendedscheduler02Opt) int32

func OverlayGetRecommendedScheduler02(schedulerCount int32, partiallyResolvedPath *byte, opt *Scefioskerneloverlaygetrecommendedscheduler02Opt) int32 {
	return sceFiosKernelOverlayGetRecommendedScheduler02(schedulerCount, partiallyResolvedPath, opt)
}

//go:linkname sceFiosKernelOverlayModifyForProcess02 sceFiosKernelOverlayModifyForProcess02
func sceFiosKernelOverlayModifyForProcess02(pid common.UID, id OverlayID, newValue *Overlay) int32

func OverlayModifyForProcess02(pid common.UID, id OverlayID, newValue *Overlay) int32 {
	return sceFiosKernelOverlayModifyForProcess02(pid, id, newValue)
}

//go:linkname sceFiosKernelOverlayRemoveForProcess02 sceFiosKernelOverlayRemoveForProcess02
func sceFiosKernelOverlayRemoveForProcess02(pid common.UID, id OverlayID) int32

func OverlayRemoveForProcess02(pid common.UID, id OverlayID) int32 {
	return sceFiosKernelOverlayRemoveForProcess02(pid, id)
}

//go:linkname sceFiosKernelOverlayResolveSync02 sceFiosKernelOverlayResolveSync02
func sceFiosKernelOverlayResolveSync02(pid common.UID, resolveForWrite int32, inPath *byte, opt *Scefioskerneloverlayresolvesync02Opt) int32

func OverlayResolveSync02(pid common.UID, resolveForWrite int32, inPath *byte, opt *Scefioskerneloverlayresolvesync02Opt) int32 {
	return sceFiosKernelOverlayResolveSync02(pid, resolveForWrite, inPath, opt)
}

//go:linkname sceFiosKernelOverlayResolveWithRangeSync02 sceFiosKernelOverlayResolveWithRangeSync02
func sceFiosKernelOverlayResolveWithRangeSync02(pid common.UID, resolveForWrite int32, inPath *byte, opt *Scefioskerneloverlayresolvewithrangesync02Opt) int32

func OverlayResolveWithRangeSync02(pid common.UID, resolveForWrite int32, inPath *byte, opt *Scefioskerneloverlayresolvewithrangesync02Opt) int32 {
	return sceFiosKernelOverlayResolveWithRangeSync02(pid, resolveForWrite, inPath, opt)
}

//go:linkname sceFiosKernelOverlayThreadIsDisabled02 sceFiosKernelOverlayThreadIsDisabled02
func sceFiosKernelOverlayThreadIsDisabled02() int32

func OverlayThreadIsDisabled02() int32 { return sceFiosKernelOverlayThreadIsDisabled02() }

//go:linkname sceFiosKernelOverlayThreadSetDisabled02 sceFiosKernelOverlayThreadSetDisabled02
func sceFiosKernelOverlayThreadSetDisabled02(disabled int32) int32

func OverlayThreadSetDisabled02(disabled int32) int32 {
	return sceFiosKernelOverlayThreadSetDisabled02(disabled)
}
