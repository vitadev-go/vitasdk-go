//go:build vita

// Generated from psp2common/fios2.h.
package fios2kernel02

import (
	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	OverlayTypeOpaque      OverlayType = 0
	OverlayTypeTranslucent OverlayType = 1
	OverlayTypeNewer       OverlayType = 2
	OverlayTypeWritable    OverlayType = 3
)

// OverlayID matches SceFiosOverlayID from psp2common/fios2.h.
type OverlayID = int32

// OverlayType matches SceFiosOverlayType from psp2common/fios2.h.
type OverlayType uint8

// Overlay matches SceFiosOverlay from psp2common/fios2.h.
type Overlay struct {
	Type   uint8
	Order  uint8
	DstLen uint16
	SrcLen uint16
	Unk2   uint16
	PID    common.UID
	ID     OverlayID
	Dst    [292]byte
	Src    [292]byte
}
