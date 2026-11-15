//go:build vita

package io

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

type UID = common.UID
type Mode = common.Mode
type Size = common.Size
type SSize = common.SSize
type Offset = common.Offset
type DateTime = common.DateTime

type DeviceType uint32

// DevInfo matches SceIoDevInfo from psp2common/kernel/iofilemgr.h.
type DevInfo struct {
	MaxSize     int64
	FreeSize    int64
	ClusterSize uint32
	Unknown     unsafe.Pointer
}
