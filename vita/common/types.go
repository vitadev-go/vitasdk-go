//go:build vita

// Package common defines shared Go types for VitaSDK ABI values.
package common

// These aliases mirror the corresponding types from psp2common/types.h.
type UID = int32
type PID = int32
type NID = uint32
type Size = uint32
type SSize = int32
type Mode = int32
type Offset = int64

// DateTime matches SceDateTime from psp2common/types.h.
type DateTime struct {
	Year        uint16
	Month       uint16
	Day         uint16
	Hour        uint16
	Minute      uint16
	Second      uint16
	Microsecond uint32
}
