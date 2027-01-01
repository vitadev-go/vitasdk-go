//go:build vita

// Generated from psp2/pvf.h.
package pvf

import (
	"unsafe"
)

const (
	ErrorNomemory         ErrorCode = 0x80460001
	ErrorLibid            ErrorCode = 0x80460002
	ErrorArg              ErrorCode = 0x80460003
	ErrorNofile           ErrorCode = 0x80460004
	ErrorFileopen         ErrorCode = 0x80460005
	ErrorFileclose        ErrorCode = 0x80460006
	ErrorFileread         ErrorCode = 0x80460007
	ErrorFileseek         ErrorCode = 0x80460008
	ErrorToomanyopened    ErrorCode = 0x80460009
	ErrorIllegalversion   ErrorCode = 0x8046000a
	ErrorDatainconsistent ErrorCode = 0x8046000b
	ErrorExpired          ErrorCode = 0x8046000c
	ErrorNosupport        ErrorCode = 0x8046000e
	ErrorNoglyph          ErrorCode = 0x8046000f
	ErrorUnknown          ErrorCode = 0x8046ffff
)

const (
	DefaultFamilyCode FamilyCode = 0
	FamilySanserif    FamilyCode = 1
	FamilySerif       FamilyCode = 2
	FamilyRounded     FamilyCode = 3
)

const (
	DefaultStyleCode   StyleCode = 0
	StyleRegular       StyleCode = 1
	StyleOblique       StyleCode = 2
	StyleNarrow        StyleCode = 3
	StyleNarrowOblique StyleCode = 4
	StyleBold          StyleCode = 5
	StyleBoldOblique   StyleCode = 6
	StyleBlack         StyleCode = 7
	StyleBlackOblique  StyleCode = 8
	StyleL             StyleCode = 0x65
	StyleM             StyleCode = 0x66
	StyleDB            StyleCode = 0x67
	StyleB             StyleCode = 0x68
	StyleEb            StyleCode = 0x69
	StyleUb            StyleCode = 0x6a
)

const (
	UserimageDirect4L ImageByfferPixelFormatType = 0
	UserimageDirect8  ImageByfferPixelFormatType = 2
)

const (
	DefaultLanguageCode LanguageCode = 0
	LanguageJ           LanguageCode = 1
	LanguageLatin       LanguageCode = 2
	LanguageK           LanguageCode = 3
	LanguageC           LanguageCode = 4
	LanguageCjk         LanguageCode = 5
)

const (
	GenericRegionCode RegionCode = 0
	Region001         RegionCode = 1
	Region002         RegionCode = 2
	Region003         RegionCode = 3
	Region004         RegionCode = 4
	Region005         RegionCode = 5
	Region006         RegionCode = 6
	Region007         RegionCode = 7
)

const (
	GenericCountryCode FontVendorCountryCode = 0
	CountryJapan       FontVendorCountryCode = 1
	CountryUsa         FontVendorCountryCode = 2
	CountryKorea       FontVendorCountryCode = 3
)

const (
	False BoolValue = 0
	True  BoolValue = 1
)

const (
	SubstyleVerticallayout Substyle = 1
	SubstylePseudoBold     Substyle = 2
	SubstylePseudoSlant    Substyle = 4
)

const (
	Filebasedstream   DataAccessMode = 0
	Memorybasedstream DataAccessMode = 1
)

const (
	MaxOpen            int32 = 0x12
	FontnameLength     int32 = 0x40
	StylenameLength    int32 = 0x40
	FontfilenameLength int32 = 0x40
	MinEmboldenRate    int32 = -20
	MaxEmboldenRate    int32 = 0x28
	MinSkewValue       int32 = -30
	MaxSkewValue       int32 = 0x1e
)

// ErrorCode matches ScePvfErrorCode from psp2/pvf.h.
type ErrorCode uint32

// FamilyCode matches ScePvfFamilyCode from psp2/pvf.h.
type FamilyCode uint8

// StyleCode matches ScePvfStyleCode from psp2/pvf.h.
type StyleCode uint8

// ImageByfferPixelFormatType matches ScePvfImageByfferPixelFormatType from psp2/pvf.h.
type ImageByfferPixelFormatType uint8

// LanguageCode matches ScePvfLanguageCode from psp2/pvf.h.
type LanguageCode uint8

// RegionCode matches ScePvfRegionCode from psp2/pvf.h.
type RegionCode uint8

// FontVendorCountryCode matches ScePvfFontVendorCountryCode from psp2/pvf.h.
type FontVendorCountryCode uint8

// BoolValue matches ScePvfBoolValue from psp2/pvf.h.
type BoolValue uint8

// Substyle matches ScePvfSubstyle from psp2/pvf.h.
type Substyle uint8

// DataAccessMode matches ScePvfDataAccessMode from psp2/pvf.h.
type DataAccessMode uint8

// U32 matches ScePvfU32 from psp2/pvf.h.
type U32 = uint32

// S32 matches ScePvfS32 from psp2/pvf.h.
type S32 = int32

// U16 matches ScePvfU16 from psp2/pvf.h.
type U16 = uint16

// U8 matches ScePvfU8 from psp2/pvf.h.
type U8 = uint8

// Float32 matches ScePvfFloat32 from psp2/pvf.h.
type Float32 = float32

// Bool matches ScePvfBool from psp2/pvf.h.
type Bool = U32

// LibId matches ScePvfLibId from psp2/pvf.h.
type LibId = unsafe.Pointer

// FontId matches ScePvfFontId from psp2/pvf.h.
type FontId = unsafe.Pointer

// Pointer matches ScePvfPointer from psp2/pvf.h.
type Pointer = unsafe.Pointer

// Handle matches ScePvfHandle from psp2/pvf.h.
type Handle = unsafe.Pointer

// Error matches ScePvfError from psp2/pvf.h.
type Error = S32

// Int matches ScePvfInt from psp2/pvf.h.
type Int = S32

// CharCode matches ScePvfCharCode from psp2/pvf.h.
type CharCode = U16

// FontIndex matches ScePvfFontIndex from psp2/pvf.h.
type FontIndex = S32

// Irect matches ScePvfIrect from psp2/pvf.h.
type Irect struct {
	Width  U16
	Height U16
}

// Rect matches ScePvfRect from psp2/pvf.h.
type Rect struct {
	Width  U32
	Height U32
}

// FontCacheLockFunc matches ScePvfFontCacheLockFunc from psp2/pvf.h.
type FontCacheLockFunc = unsafe.Pointer

// FontChcheUnlockFunc matches ScePvfFontChcheUnlockFunc from psp2/pvf.h.
type FontChcheUnlockFunc = unsafe.Pointer

// FontChcheFindFunc matches ScePvfFontChcheFindFunc from psp2/pvf.h.
type FontChcheFindFunc = unsafe.Pointer

// FontChcheWriteKeyValueToCacheFunc matches ScePvfFontChcheWriteKeyValueToCacheFunc from psp2/pvf.h.
type FontChcheWriteKeyValueToCacheFunc = unsafe.Pointer

// FontChcheWriteToCacheFunc matches ScePvfFontChcheWriteToCacheFunc from psp2/pvf.h.
type FontChcheWriteToCacheFunc = unsafe.Pointer

// FontChcheReadFromCacheFunc matches ScePvfFontChcheReadFromCacheFunc from psp2/pvf.h.
type FontChcheReadFromCacheFunc = unsafe.Pointer

// CacheSystemInterface matches ScePvfCacheSystemInterface from psp2/pvf.h.
type CacheSystemInterface struct {
	CacheInstance            *Pointer
	LockFunc                 FontCacheLockFunc
	UnlockFunc               FontChcheUnlockFunc
	FindFunc                 FontChcheFindFunc
	WriteKeyValueToCacheFunc FontChcheWriteKeyValueToCacheFunc
	Write0ToCacheFunc        FontChcheWriteToCacheFunc
	Write1ToCacheFunc        FontChcheWriteToCacheFunc
	Read0FromCacheFunc       FontChcheReadFromCacheFunc
	Read1FromCacheFunc       FontChcheReadFromCacheFunc
}

// AllocFunc matches ScePvfAllocFunc from psp2/pvf.h.
type AllocFunc = unsafe.Pointer

// ReallocFunc matches ScePvfReallocFunc from psp2/pvf.h.
type ReallocFunc = unsafe.Pointer

// FreeFunc matches ScePvfFreeFunc from psp2/pvf.h.
type FreeFunc = unsafe.Pointer

// InitRec matches ScePvfInitRec from psp2/pvf.h.
type InitRec struct {
	UserData    Pointer
	MaxNumFonts U32
	Cache       *CacheSystemInterface
	Reserved    Pointer
	AllocFunc   AllocFunc
	ReallocFunc ReallocFunc
	FreeFunc    FreeFunc
}

// FontStyleInfo matches ScePvfFontStyleInfo from psp2/pvf.h.
type FontStyleInfo struct {
	Weight          Float32
	FamilyCode      U16
	Style           U16
	SubStyle        U16
	LanguageCode    U16
	RegionCode      U16
	CountryCode     U16
	FontName        [64]U8
	StyleName       [64]U8
	FileName        [64]U8
	ExtraAttributes U32
	ExpireDate      U32
}

// UserImageBufferRec matches ScePvfUserImageBufferRec from psp2/pvf.h.
type UserImageBufferRec struct {
	PixelFormat  U32
	XPos64       S32
	YPos64       S32
	Rect         Irect
	BytesPerLine U16
	Reserved     U16
	Buffer       *U8
}

// IGlyphMetricsInfo matches ScePvfIGlyphMetricsInfo from psp2/pvf.h.
type IGlyphMetricsInfo struct {
	Width64              U32
	Height64             U32
	Ascender64           S32
	Descender64          S32
	HorizontalBearingX64 S32
	HorizontalBearingY64 S32
	VerticalBearingX64   S32
	VerticalBearingY64   S32
	HorizontalAdvance64  S32
	VerticalAdvance64    S32
}

// CharInfo matches ScePvfCharInfo from psp2/pvf.h.
type CharInfo struct {
	BitmapWidth  U32
	BitmapHeight U32
	BitmapPitch  U32
	BitmapLeft   S32
	BitmapTop    S32
	GlyphMetrics IGlyphMetricsInfo
	Reserved0    [2]U8
	Reserved1    U16
}

// FGlyphMetricsInfo matches ScePvfFGlyphMetricsInfo from psp2/pvf.h.
type FGlyphMetricsInfo struct {
	Width              Float32
	Height             Float32
	Ascender           Float32
	Descender          Float32
	HorizontalBearingX Float32
	HorizontalBearingY Float32
	VerticalBearingX   Float32
	VerticalBearingY   Float32
	HorizontalAdvance  Float32
	VerticalAdvance    Float32
}

// FontInfo matches ScePvfFontInfo from psp2/pvf.h.
type FontInfo struct {
	MaxIGlyphMetrics IGlyphMetricsInfo
	MaxFGlyphMetrics FGlyphMetricsInfo
	NumChars         U32
	FontStyleInfo    FontStyleInfo
	Reserved         [4]U8
}

// IKerningInfo matches ScePvfIKerningInfo from psp2/pvf.h.
type IKerningInfo struct {
	XOffset64 S32
	YOffset64 S32
}

// FKerningInfo matches ScePvfFKerningInfo from psp2/pvf.h.
type FKerningInfo struct {
	XOffset Float32
	YOffset Float32
}

// KerningInfo matches ScePvfKerningInfo from psp2/pvf.h.
type KerningInfo struct {
	IKerningInfo IKerningInfo
	FKerningInfo FKerningInfo
}

// CacheKey matches ScePvfCacheKey from psp2/pvf.h.
type CacheKey struct {
	KeyValue0 int32
	KeyValue1 int32
	KeyValue2 float32
	KeyValue3 float32
	KeyValue4 float32
	KeyValue5 float32
	KeyValue6 float32
	KeyValue7 float32
	KeyValue8 float32
}

//go:linkname scePvfNewLib scePvfNewLib
func scePvfNewLib(initParam *InitRec, errorCode *Error) LibId

func NewLib(initParam *InitRec, errorCode *Error) LibId { return scePvfNewLib(initParam, errorCode) }

//go:linkname scePvfDoneLib scePvfDoneLib
func scePvfDoneLib(libID LibId) Error

func DoneLib(libID LibId) Error { return scePvfDoneLib(libID) }

//go:linkname scePvfSetEM scePvfSetEM
func scePvfSetEM(libID LibId, emValue Float32) Error

func SetEM(libID LibId, emValue Float32) Error { return scePvfSetEM(libID, emValue) }

//go:linkname scePvfSetResolution scePvfSetResolution
func scePvfSetResolution(libID LibId, hResolution Float32, vResolution Float32) Error

func SetResolution(libID LibId, hResolution Float32, vResolution Float32) Error {
	return scePvfSetResolution(libID, hResolution, vResolution)
}

//go:linkname scePvfGetNumFontList scePvfGetNumFontList
func scePvfGetNumFontList(libID LibId, errorCode *Error) Int

func GetNumFontList(libID LibId, errorCode *Error) Int { return scePvfGetNumFontList(libID, errorCode) }

//go:linkname scePvfGetFontList scePvfGetFontList
func scePvfGetFontList(libID LibId, fontStyleInfo *FontStyleInfo, arraySize Int) Error

func GetFontList(libID LibId, fontStyleInfo *FontStyleInfo, arraySize Int) Error {
	return scePvfGetFontList(libID, fontStyleInfo, arraySize)
}

//go:linkname scePvfFindOptimumFont scePvfFindOptimumFont
func scePvfFindOptimumFont(libID LibId, fontStyleInfo *FontStyleInfo, errorCode *Error) FontIndex

func FindOptimumFont(libID LibId, fontStyleInfo *FontStyleInfo, errorCode *Error) FontIndex {
	return scePvfFindOptimumFont(libID, fontStyleInfo, errorCode)
}

//go:linkname scePvfFindFont scePvfFindFont
func scePvfFindFont(libID LibId, fontStyleInfo *FontStyleInfo, errorCode *Error) FontIndex

func FindFont(libID LibId, fontStyleInfo *FontStyleInfo, errorCode *Error) FontIndex {
	return scePvfFindFont(libID, fontStyleInfo, errorCode)
}

//go:linkname scePvfGetFontInfoByIndexNumber scePvfGetFontInfoByIndexNumber
func scePvfGetFontInfoByIndexNumber(libID LibId, fontStyleInfo *FontStyleInfo, fontIndex FontIndex) Error

func GetFontInfoByIndexNumber(libID LibId, fontStyleInfo *FontStyleInfo, fontIndex FontIndex) Error {
	return scePvfGetFontInfoByIndexNumber(libID, fontStyleInfo, fontIndex)
}

//go:linkname scePvfOpen scePvfOpen
func scePvfOpen(libID LibId, fontIndex FontIndex, mode U32, errorCode *Error) FontId

func Open(libID LibId, fontIndex FontIndex, mode U32, errorCode *Error) FontId {
	return scePvfOpen(libID, fontIndex, mode, errorCode)
}

//go:linkname scePvfOpenUserFile scePvfOpenUserFile
func scePvfOpenUserFile(libID LibId, filename Pointer, mode U32, errorCode *Error) FontId

func OpenUserFile(libID LibId, filename Pointer, mode U32, errorCode *Error) FontId {
	return scePvfOpenUserFile(libID, filename, mode, errorCode)
}

//go:linkname scePvfOpenUserFileWithSubfontIndex scePvfOpenUserFileWithSubfontIndex
func scePvfOpenUserFileWithSubfontIndex(libID LibId, filename Pointer, mode U32, subFontIndex U32, errorCode *Error) FontId

func OpenUserFileWithSubfontIndex(libID LibId, filename Pointer, mode U32, subFontIndex U32, errorCode *Error) FontId {
	return scePvfOpenUserFileWithSubfontIndex(libID, filename, mode, subFontIndex, errorCode)
}

//go:linkname scePvfOpenUserMemory scePvfOpenUserMemory
func scePvfOpenUserMemory(libID LibId, addr Pointer, size U32, errorCode *Error) FontId

func OpenUserMemory(libID LibId, addr Pointer, size U32, errorCode *Error) FontId {
	return scePvfOpenUserMemory(libID, addr, size, errorCode)
}

//go:linkname scePvfOpenUserMemoryWithSubfontIndex scePvfOpenUserMemoryWithSubfontIndex
func scePvfOpenUserMemoryWithSubfontIndex(libID LibId, addr Pointer, size U32, subFontIndex U32, errorCode *Error) FontId

func OpenUserMemoryWithSubfontIndex(libID LibId, addr Pointer, size U32, subFontIndex U32, errorCode *Error) FontId {
	return scePvfOpenUserMemoryWithSubfontIndex(libID, addr, size, subFontIndex, errorCode)
}

//go:linkname scePvfOpenDefaultJapaneseFontOnSharedMemory scePvfOpenDefaultJapaneseFontOnSharedMemory
func scePvfOpenDefaultJapaneseFontOnSharedMemory(libID LibId, errorCode *Error) FontId

func OpenDefaultJapaneseFontOnSharedMemory(libID LibId, errorCode *Error) FontId {
	return scePvfOpenDefaultJapaneseFontOnSharedMemory(libID, errorCode)
}

//go:linkname scePvfOpenDefaultLatinFontOnSharedMemory scePvfOpenDefaultLatinFontOnSharedMemory
func scePvfOpenDefaultLatinFontOnSharedMemory(libID LibId, errorCode *Error) FontId

func OpenDefaultLatinFontOnSharedMemory(libID LibId, errorCode *Error) FontId {
	return scePvfOpenDefaultLatinFontOnSharedMemory(libID, errorCode)
}

//go:linkname scePvfClose scePvfClose
func scePvfClose(fontID FontId) Error

func Close(fontID FontId) Error { return scePvfClose(fontID) }

//go:linkname scePvfFlush scePvfFlush
func scePvfFlush(fontID FontId) Error

func Flush(fontID FontId) Error { return scePvfFlush(fontID) }

//go:linkname scePvfSetCharSize scePvfSetCharSize
func scePvfSetCharSize(fontID FontId, hSize Float32, vSize Float32) Error

func SetCharSize(fontID FontId, hSize Float32, vSize Float32) Error {
	return scePvfSetCharSize(fontID, hSize, vSize)
}

//go:linkname scePvfSetEmboldenRate scePvfSetEmboldenRate
func scePvfSetEmboldenRate(fontID FontId, emboldenRate Float32) Error

func SetEmboldenRate(fontID FontId, emboldenRate Float32) Error {
	return scePvfSetEmboldenRate(fontID, emboldenRate)
}

//go:linkname scePvfSetSkewValue scePvfSetSkewValue
func scePvfSetSkewValue(fontID FontId, angleX Float32, angleY Float32) Error

func SetSkewValue(fontID FontId, angleX Float32, angleY Float32) Error {
	return scePvfSetSkewValue(fontID, angleX, angleY)
}

//go:linkname scePvfIsElement scePvfIsElement
func scePvfIsElement(fontID FontId, charCode CharCode) Bool

func IsElement(fontID FontId, charCode CharCode) Bool { return scePvfIsElement(fontID, charCode) }

//go:linkname scePvfGetFontInfo scePvfGetFontInfo
func scePvfGetFontInfo(fontID FontId, fontInfo *FontInfo) Error

func GetFontInfo(fontID FontId, fontInfo *FontInfo) Error { return scePvfGetFontInfo(fontID, fontInfo) }

//go:linkname scePvfGetCharInfo scePvfGetCharInfo
func scePvfGetCharInfo(fontID FontId, charCode CharCode, charInfo *CharInfo) Error

func GetCharInfo(fontID FontId, charCode CharCode, charInfo *CharInfo) Error {
	return scePvfGetCharInfo(fontID, charCode, charInfo)
}

//go:linkname scePvfGetKerningInfo scePvfGetKerningInfo
func scePvfGetKerningInfo(fontID FontId, leftCharCode CharCode, rightCharCode CharCode, pKerningInfo *KerningInfo) Error

func GetKerningInfo(fontID FontId, leftCharCode CharCode, rightCharCode CharCode, pKerningInfo *KerningInfo) Error {
	return scePvfGetKerningInfo(fontID, leftCharCode, rightCharCode, pKerningInfo)
}

//go:linkname scePvfGetCharImageRect scePvfGetCharImageRect
func scePvfGetCharImageRect(fontID FontId, charCode CharCode, rect *Irect) Error

func GetCharImageRect(fontID FontId, charCode CharCode, rect *Irect) Error {
	return scePvfGetCharImageRect(fontID, charCode, rect)
}

//go:linkname scePvfGetCharGlyphImage scePvfGetCharGlyphImage
func scePvfGetCharGlyphImage(fontID FontId, charCode CharCode, imageBuffer *UserImageBufferRec) Error

func GetCharGlyphImage(fontID FontId, charCode CharCode, imageBuffer *UserImageBufferRec) Error {
	return scePvfGetCharGlyphImage(fontID, charCode, imageBuffer)
}

//go:linkname scePvfGetCharGlyphImage_Clip scePvfGetCharGlyphImage_Clip
func scePvfGetCharGlyphImage_Clip(fontID FontId, charCode CharCode, imageBuffer *UserImageBufferRec, clipX S32, clipY S32, clipWidth U32, clipHeight U32) Error

func GetcharglyphimageClip(fontID FontId, charCode CharCode, imageBuffer *UserImageBufferRec, clipX S32, clipY S32, clipWidth U32, clipHeight U32) Error {
	return scePvfGetCharGlyphImage_Clip(fontID, charCode, imageBuffer, clipX, clipY, clipWidth, clipHeight)
}

//go:linkname scePvfPixelToPointH scePvfPixelToPointH
func scePvfPixelToPointH(libID LibId, pixel Float32, errorCode *Error) Float32

func PixelToPointH(libID LibId, pixel Float32, errorCode *Error) Float32 {
	return scePvfPixelToPointH(libID, pixel, errorCode)
}

//go:linkname scePvfPixelToPointV scePvfPixelToPointV
func scePvfPixelToPointV(libID LibId, pixel Float32, errorCode *Error) Float32

func PixelToPointV(libID LibId, pixel Float32, errorCode *Error) Float32 {
	return scePvfPixelToPointV(libID, pixel, errorCode)
}

//go:linkname scePvfPointToPixelH scePvfPointToPixelH
func scePvfPointToPixelH(libID LibId, point Float32, errorCode *Error) Float32

func PointToPixelH(libID LibId, point Float32, errorCode *Error) Float32 {
	return scePvfPointToPixelH(libID, point, errorCode)
}

//go:linkname scePvfPointToPixelV scePvfPointToPixelV
func scePvfPointToPixelV(libID LibId, point Float32, errorCode *Error) Float32

func PointToPixelV(libID LibId, point Float32, errorCode *Error) Float32 {
	return scePvfPointToPixelV(libID, point, errorCode)
}

//go:linkname scePvfSetAltCharacterCode scePvfSetAltCharacterCode
func scePvfSetAltCharacterCode(libID LibId, charCode CharCode) Error

func SetAltCharacterCode(libID LibId, charCode CharCode) Error {
	return scePvfSetAltCharacterCode(libID, charCode)
}
