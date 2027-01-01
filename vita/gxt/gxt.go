//go:build vita

// Generated from psp2/gxt.h.
package gxt

const (
	ErrorInvalidValue     ErrorCode = 0x805d0000
	ErrorInvalidPointer   ErrorCode = 0x805d0001
	ErrorInvalidAlignment ErrorCode = 0x805d0002
)

// ErrorCode matches SceGxtErrorCode from psp2/gxt.h.
type ErrorCode uint32

// Header matches SceGxtHeader from psp2/gxt.h.
type Header struct {
	Tag           uint32
	Version       uint32
	NumTextures   uint32
	DataOffset    uint32
	DataSize      uint32
	NumP4Palettes uint32
	NumP8Palettes uint32
	Pad           uint32
}

// TextureInfo matches SceGxtTextureInfo from psp2/gxt.h.
type TextureInfo struct {
	DataOffset   uint32
	DataSize     uint32
	PaletteIndex uint32
	Flags        uint32
	Type         uint32
	Format       uint32
	Width        uint16
	Height       uint16
	MipCount     uint8
	Pad          [3]uint8
}
