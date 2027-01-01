//go:build vita

// Generated from psp2/pgf.h.
package pgf

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	FontErrorOutOfMemory       FontErrorCode = 0x80460001
	FontErrorInvalidLibid      FontErrorCode = 0x80460002
	FontErrorInvalidParameter  FontErrorCode = 0x80460003
	FontErrorHandlerOpenFailed FontErrorCode = 0x80460005
	FontErrorTooManyOpenFonts  FontErrorCode = 0x80460009
	FontErrorInvalidFontData   FontErrorCode = 0x8046000a
)

const (
	FontFamilyDefault   FontFamilyCode = 0
	FontFamilySansSerif FontFamilyCode = 1
	FontFamilySerif     FontFamilyCode = 2
	FontFamilyRounded   FontFamilyCode = 3
)

const (
	FontStyleDefault      FontStyleCode = 0
	FontStyleRegular      FontStyleCode = 1
	FontStyleItalic       FontStyleCode = 2
	FontStyleNarrow       FontStyleCode = 3
	FontStyleNarrowItalic FontStyleCode = 4
	FontStyleBold         FontStyleCode = 5
	FontStyleBoldItalic   FontStyleCode = 6
	FontStyleBlack        FontStyleCode = 7
	FontStyleBlackItalic  FontStyleCode = 8
	FontStyleL            FontStyleCode = 0x65
	FontStyleM            FontStyleCode = 0x66
	FontStyleDB           FontStyleCode = 0x67
	FontStyleB            FontStyleCode = 0x68
	FontStyleEb           FontStyleCode = 0x69
	FontStyleUb           FontStyleCode = 0x6a
)

const (
	FontLanguageDefault  FontLanguageCode = 0
	FontLanguageJapanese FontLanguageCode = 1
	FontLanguageLatin    FontLanguageCode = 2
	FontLanguageKorean   FontLanguageCode = 3
	FontLanguageChinese  FontLanguageCode = 4
	FontLanguageCjk      FontLanguageCode = 5
)

const (
	FontPixelformat4    FontPixelFormatCode = 0
	FontPixelformat4Rev FontPixelFormatCode = 1
	FontPixelformat8    FontPixelFormatCode = 2
	FontPixelformat24   FontPixelFormatCode = 3
	FontPixelformat32   FontPixelFormatCode = 4
)

// FontLibHandle matches SceFontLibHandle from psp2/pgf.h.
type FontLibHandle = unsafe.Pointer

// FontHandle matches SceFontHandle from psp2/pgf.h.
type FontHandle = unsafe.Pointer

// FontErrorCode matches SceFontErrorCode from psp2/pgf.h.
type FontErrorCode uint32

// FontNewLibParams matches SceFontNewLibParams from psp2/pgf.h.
type FontNewLibParams struct {
	UserData     unsafe.Pointer
	NumFonts     uint32
	CacheData    unsafe.Pointer
	AllocFunc    unsafe.Pointer
	FreeFunc     unsafe.Pointer
	OpenFunc     unsafe.Pointer
	CloseFunc    unsafe.Pointer
	ReadFunc     unsafe.Pointer
	SeekFunc     unsafe.Pointer
	ErrorFunc    unsafe.Pointer
	IoFinishFunc unsafe.Pointer
}

// FontFamilyCode matches SceFontFamilyCode from psp2/pgf.h.
type FontFamilyCode uint8

// FontStyleCode matches SceFontStyleCode from psp2/pgf.h.
type FontStyleCode uint8

// FontLanguageCode matches SceFontLanguageCode from psp2/pgf.h.
type FontLanguageCode uint8

// FontPixelFormatCode matches SceFontPixelFormatCode from psp2/pgf.h.
type FontPixelFormatCode uint8

// FontImageRect matches SceFontImageRect from psp2/pgf.h.
type FontImageRect struct {
	Width  uint16
	Height uint16
}

// FontGlyphImage matches SceFontGlyphImage from psp2/pgf.h.
type FontGlyphImage struct {
	PixelFormat  uint32
	XPos64       int32
	YPos64       int32
	BufWidth     uint16
	BufHeight    uint16
	BytesPerLine uint16
	Pad          uint16
	BufferPtr    uint32
}

// FontStyle matches SceFontStyle from psp2/pgf.h.
type FontStyle struct {
	FontH          float32
	FontV          float32
	FontHRes       float32
	FontVRes       float32
	FontWeight     float32
	FontFamily     uint16
	FontStyle      uint16
	FontStyleSub   uint16
	FontLanguage   uint16
	FontRegion     uint16
	FontCountry    uint16
	FontName       [64]byte
	FontFileName   [64]byte
	FontAttributes uint32
	FontExpire     uint32
}

// FontCharInfo matches SceFontCharInfo from psp2/pgf.h.
type FontCharInfo struct {
	BitmapWidth    uint32
	BitmapHeight   uint32
	BitmapLeft     uint32
	BitmapTop      uint32
	Sfp26Width     uint32
	Sfp26Height    uint32
	Sfp26Ascender  int32
	Sfp26Descender int32
	Sfp26BearingHX int32
	Sfp26BearingHY int32
	Sfp26BearingVX int32
	Sfp26BearingVY int32
	Sfp26AdvanceH  int32
	Sfp26AdvanceV  int32
	ShadowFlags    int16
	ShadowId       int16
}

// FontInfo matches SceFontInfo from psp2/pgf.h.
type FontInfo struct {
	MaxGlyphWidthI     uint32
	MaxGlyphHeightI    uint32
	MaxGlyphAscenderI  uint32
	MaxGlyphDescenderI uint32
	MaxGlyphLeftXI     uint32
	MaxGlyphBaseYI     uint32
	MinGlyphCenterXI   uint32
	MaxGlyphTopYI      uint32
	MaxGlyphAdvanceXI  uint32
	MaxGlyphAdvanceYI  uint32
	MaxGlyphWidthF     float32
	MaxGlyphHeightF    float32
	MaxGlyphAscenderF  float32
	MaxGlyphDescenderF float32
	MaxGlyphLeftXF     float32
	MaxGlyphBaseYF     float32
	MinGlyphCenterXF   float32
	MaxGlyphTopYF      float32
	MaxGlyphAdvanceXF  float32
	MaxGlyphAdvanceYF  float32
	MaxGlyphWidth      int16
	MaxGlyphHeight     int16
	CharMapLength      uint32
	ShadowMapLength    uint32
	FontStyle          FontStyle
	Bpp                uint8
	Pad                [3]uint8
}

//go:linkname sceFontNewLib sceFontNewLib
func sceFontNewLib(params *FontNewLibParams, errorCode *uint32) FontLibHandle

func FontNewLib(params *FontNewLibParams, errorCode *uint32) FontLibHandle {
	return sceFontNewLib(params, errorCode)
}

//go:linkname sceFontDoneLib sceFontDoneLib
func sceFontDoneLib(libHandle FontLibHandle) int32

func FontDoneLib(libHandle FontLibHandle) int32 { return sceFontDoneLib(libHandle) }

//go:linkname sceFontOpen sceFontOpen
func sceFontOpen(libHandle FontLibHandle, index int32, mode int32, errorCode *uint32) FontHandle

func FontOpen(libHandle FontLibHandle, index int32, mode int32, errorCode *uint32) FontHandle {
	return sceFontOpen(libHandle, index, mode, errorCode)
}

//go:linkname sceFontOpenUserMemory sceFontOpenUserMemory
func sceFontOpenUserMemory(libHandle FontLibHandle, pMemoryFont unsafe.Pointer, pMemoryFontSize common.Size, errorCode *uint32) FontHandle

func FontOpenUserMemory(libHandle FontLibHandle, pMemoryFont unsafe.Pointer, pMemoryFontSize common.Size, errorCode *uint32) FontHandle {
	return sceFontOpenUserMemory(libHandle, pMemoryFont, pMemoryFontSize, errorCode)
}

//go:linkname sceFontOpenUserFile sceFontOpenUserFile
func sceFontOpenUserFile(libHandle FontLibHandle, file *byte, mode int32, errorCode *uint32) FontHandle

func FontOpenUserFile(libHandle FontLibHandle, file *byte, mode int32, errorCode *uint32) FontHandle {
	return sceFontOpenUserFile(libHandle, file, mode, errorCode)
}

//go:linkname sceFontClose sceFontClose
func sceFontClose(fontHandle FontHandle) int32

func FontClose(fontHandle FontHandle) int32 { return sceFontClose(fontHandle) }

//go:linkname sceFontGetNumFontList sceFontGetNumFontList
func sceFontGetNumFontList(libHandle FontLibHandle, errorCode *uint32) int32

func FontGetNumFontList(libHandle FontLibHandle, errorCode *uint32) int32 {
	return sceFontGetNumFontList(libHandle, errorCode)
}

//go:linkname sceFontFindOptimumFont sceFontFindOptimumFont
func sceFontFindOptimumFont(libHandle FontLibHandle, fontStyle *FontStyle, errorCode *uint32) int32

func FontFindOptimumFont(libHandle FontLibHandle, fontStyle *FontStyle, errorCode *uint32) int32 {
	return sceFontFindOptimumFont(libHandle, fontStyle, errorCode)
}

//go:linkname sceFontFindFont sceFontFindFont
func sceFontFindFont(libHandle FontLibHandle, fontStyle *FontStyle, errorCode *uint32) int32

func FontFindFont(libHandle FontLibHandle, fontStyle *FontStyle, errorCode *uint32) int32 {
	return sceFontFindFont(libHandle, fontStyle, errorCode)
}

//go:linkname sceFontGetFontInfo sceFontGetFontInfo
func sceFontGetFontInfo(fontHandle FontHandle, fontInfo *FontInfo) int32

func FontGetFontInfo(fontHandle FontHandle, fontInfo *FontInfo) int32 {
	return sceFontGetFontInfo(fontHandle, fontInfo)
}

//go:linkname sceFontGetFontInfoByIndexNumber sceFontGetFontInfoByIndexNumber
func sceFontGetFontInfoByIndexNumber(libHandle FontLibHandle, fontStyle *FontStyle, unknown int32, fontIndex int32) int32

func FontGetFontInfoByIndexNumber(libHandle FontLibHandle, fontStyle *FontStyle, unknown int32, fontIndex int32) int32 {
	return sceFontGetFontInfoByIndexNumber(libHandle, fontStyle, unknown, fontIndex)
}

//go:linkname sceFontSetResolution sceFontSetResolution
func sceFontSetResolution(libHandle FontLibHandle, hRes float32, vRes float32) int32

func FontSetResolution(libHandle FontLibHandle, hRes float32, vRes float32) int32 {
	return sceFontSetResolution(libHandle, hRes, vRes)
}

//go:linkname sceFontGetFontList sceFontGetFontList
func sceFontGetFontList(libHandle FontLibHandle, fontStyle *FontStyle, numFonts int32) int32

func FontGetFontList(libHandle FontLibHandle, fontStyle *FontStyle, numFonts int32) int32 {
	return sceFontGetFontList(libHandle, fontStyle, numFonts)
}

//go:linkname sceFontGetCharInfo sceFontGetCharInfo
func sceFontGetCharInfo(fontHandle FontHandle, charCode uint32, charInfo *FontCharInfo) int32

func FontGetCharInfo(fontHandle FontHandle, charCode uint32, charInfo *FontCharInfo) int32 {
	return sceFontGetCharInfo(fontHandle, charCode, charInfo)
}

//go:linkname sceFontGetCharImageRect sceFontGetCharImageRect
func sceFontGetCharImageRect(fontHandle FontHandle, charCode uint32, charRect *FontImageRect) int32

func FontGetCharImageRect(fontHandle FontHandle, charCode uint32, charRect *FontImageRect) int32 {
	return sceFontGetCharImageRect(fontHandle, charCode, charRect)
}

//go:linkname sceFontGetCharGlyphImage sceFontGetCharGlyphImage
func sceFontGetCharGlyphImage(fontHandle FontHandle, charCode uint32, glyphImage *FontGlyphImage) int32

func FontGetCharGlyphImage(fontHandle FontHandle, charCode uint32, glyphImage *FontGlyphImage) int32 {
	return sceFontGetCharGlyphImage(fontHandle, charCode, glyphImage)
}

//go:linkname sceFontGetCharGlyphImage_Clip sceFontGetCharGlyphImage_Clip
func sceFontGetCharGlyphImage_Clip(fontHandle FontHandle, charCode uint32, glyphImage *FontGlyphImage, clipXPos int32, clipYPos int32, clipWidth int32, clipHeight int32) int32

func FontgetcharglyphimageClip(fontHandle FontHandle, charCode uint32, glyphImage *FontGlyphImage, clipXPos int32, clipYPos int32, clipWidth int32, clipHeight int32) int32 {
	return sceFontGetCharGlyphImage_Clip(fontHandle, charCode, glyphImage, clipXPos, clipYPos, clipWidth, clipHeight)
}

//go:linkname sceFontPixelToPointH sceFontPixelToPointH
func sceFontPixelToPointH(libHandle FontLibHandle, fontPixelsH float32, errorCode *uint32) float32

func FontPixelToPointH(libHandle FontLibHandle, fontPixelsH float32, errorCode *uint32) float32 {
	return sceFontPixelToPointH(libHandle, fontPixelsH, errorCode)
}

//go:linkname sceFontPixelToPointV sceFontPixelToPointV
func sceFontPixelToPointV(libHandle FontLibHandle, fontPixelsV float32, errorCode *uint32) float32

func FontPixelToPointV(libHandle FontLibHandle, fontPixelsV float32, errorCode *uint32) float32 {
	return sceFontPixelToPointV(libHandle, fontPixelsV, errorCode)
}

//go:linkname sceFontPointToPixelH sceFontPointToPixelH
func sceFontPointToPixelH(libHandle FontLibHandle, fontPointsH float32, errorCode *uint32) float32

func FontPointToPixelH(libHandle FontLibHandle, fontPointsH float32, errorCode *uint32) float32 {
	return sceFontPointToPixelH(libHandle, fontPointsH, errorCode)
}

//go:linkname sceFontPointToPixelV sceFontPointToPixelV
func sceFontPointToPixelV(libHandle FontLibHandle, fontPointsV float32, errorCode *uint32) float32

func FontPointToPixelV(libHandle FontLibHandle, fontPointsV float32, errorCode *uint32) float32 {
	return sceFontPointToPixelV(libHandle, fontPointsV, errorCode)
}

//go:linkname sceFontSetAltCharacterCode sceFontSetAltCharacterCode
func sceFontSetAltCharacterCode(libHandle FontLibHandle, charCode uint32) int32

func FontSetAltCharacterCode(libHandle FontLibHandle, charCode uint32) int32 {
	return sceFontSetAltCharacterCode(libHandle, charCode)
}

//go:linkname sceFontFlush sceFontFlush
func sceFontFlush(fontHandle FontHandle) int32

func FontFlush(fontHandle FontHandle) int32 { return sceFontFlush(fontHandle) }
