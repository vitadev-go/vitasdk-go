//go:build vita

// Generated from psp2/gxm.h.
package gxm

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	ErrorUninitialized                          ErrorCode = 0x805b0000
	ErrorAlreadyInitialized                     ErrorCode = 0x805b0001
	ErrorOutOfMemory                            ErrorCode = 0x805b0002
	ErrorInvalidValue                           ErrorCode = 0x805b0003
	ErrorInvalidPointer                         ErrorCode = 0x805b0004
	ErrorInvalidAlignment                       ErrorCode = 0x805b0005
	ErrorNotWithinScene                         ErrorCode = 0x805b0006
	ErrorWithinScene                            ErrorCode = 0x805b0007
	ErrorNullProgram                            ErrorCode = 0x805b0008
	ErrorUnsupported                            ErrorCode = 0x805b0009
	ErrorPatcherInternal                        ErrorCode = 0x805b000a
	ErrorReserveFailed                          ErrorCode = 0x805b000b
	ErrorProgramInUse                           ErrorCode = 0x805b000c
	ErrorInvalidIndexCount                      ErrorCode = 0x805b000d
	ErrorInvalidPolygonMode                     ErrorCode = 0x805b000e
	ErrorInvalidSamplerResultTypePrecision      ErrorCode = 0x805b000f
	ErrorInvalidSamplerResultTypeComponentCount ErrorCode = 0x805b0010
	ErrorUniformBufferNotReserved               ErrorCode = 0x805b0011
	ErrorInvalidPrecomputedDraw                 ErrorCode = 0x805b0014
	ErrorInvalidPrecomputedVertexState          ErrorCode = 0x805b0015
	ErrorInvalidPrecomputedFragmentState        ErrorCode = 0x805b0016
	ErrorDriver                                 ErrorCode = 0x805b0017
	ErrorInvalidTexture                         ErrorCode = 0x805b0018
	ErrorInvalidTextureDataPointer              ErrorCode = 0x805b0019
	ErrorInvalidTexturePalettePointer           ErrorCode = 0x805b001a
	ErrorOutOfRenderTargets                     ErrorCode = 0x805b0027
)

const (
	InitializeFlagDefault                        InitializeFlags = 0
	InitializeFlagPbLpddr                        InitializeFlags = 1
	InitializeFlagSharedSync                     InitializeFlags = 2
	InitializeFlagSharedpbCreate                 InitializeFlags = 4
	InitializeFlagSharedpbOpen                   InitializeFlags = 8
	InitializeFlagExtendedFormat                 InitializeFlags = 0x10
	InitializeFlagDisplayQueueThreadAffinityCPU1 InitializeFlags = 0x10000
	InitializeFlagDisplayQueueThreadAffinityCPU2 InitializeFlags = 0x20000
)

const (
	MemoryAttribRead  MemoryAttribFlags = 1
	MemoryAttribWrite MemoryAttribFlags = 2
	MemoryAttribRW    MemoryAttribFlags = 3
)

const (
	AttributeFormatU8      AttributeFormat = 0
	AttributeFormatS8      AttributeFormat = 1
	AttributeFormatU16     AttributeFormat = 2
	AttributeFormatS16     AttributeFormat = 3
	AttributeFormatU8n     AttributeFormat = 4
	AttributeFormatS8n     AttributeFormat = 5
	AttributeFormatU16n    AttributeFormat = 6
	AttributeFormatS16n    AttributeFormat = 7
	AttributeFormatF16     AttributeFormat = 8
	AttributeFormatF32     AttributeFormat = 9
	AttributeFormatUntyped AttributeFormat = 10
)

const (
	DepthStencilFormatDf32    DepthStencilFormat = 0x44000
	DepthStencilFormatS8      DepthStencilFormat = 0x22000
	DepthStencilFormatDf32S8  DepthStencilFormat = 0x66000
	DepthStencilFormatDf32m   DepthStencilFormat = 0xcc000
	DepthStencilFormatDf32mS8 DepthStencilFormat = 0xee000
	DepthStencilFormatS8d24   DepthStencilFormat = 0x1266000
	DepthStencilFormatD16     DepthStencilFormat = 0x2444000
)

const (
	PrimitiveTriangles     PrimitiveType = 0
	PrimitiveLines         PrimitiveType = 0x4000000
	PrimitivePoints        PrimitiveType = 0x8000000
	PrimitiveTriangleStrip PrimitiveType = 0xc000000
	PrimitiveTriangleFan   PrimitiveType = 0x10000000
	PrimitiveTriangleEdges PrimitiveType = 0x14000000
)

const (
	EdgeEnable01 EdgeEnableFlags = 0x100
	EdgeEnable12 EdgeEnableFlags = 0x200
	EdgeEnable20 EdgeEnableFlags = 0x400
)

const (
	RegionClipNone    RegionClipMode = 0
	RegionClipAll     RegionClipMode = 0x40000000
	RegionClipOutside RegionClipMode = 0x80000000
	RegionClipInside  RegionClipMode = 0xc0000000
)

const (
	DepthFuncNever        DepthFunc = 0
	DepthFuncLess         DepthFunc = 0x400000
	DepthFuncEqual        DepthFunc = 0x800000
	DepthFuncLessEqual    DepthFunc = 0xc00000
	DepthFuncGreater      DepthFunc = 0x1000000
	DepthFuncNotEqual     DepthFunc = 0x1400000
	DepthFuncGreaterEqual DepthFunc = 0x1800000
	DepthFuncAlways       DepthFunc = 0x1c00000
)

const (
	StencilFuncNever        StencilFunc = 0
	StencilFuncLess         StencilFunc = 0x2000000
	StencilFuncEqual        StencilFunc = 0x4000000
	StencilFuncLessEqual    StencilFunc = 0x6000000
	StencilFuncGreater      StencilFunc = 0x8000000
	StencilFuncNotEqual     StencilFunc = 0xa000000
	StencilFuncGreaterEqual StencilFunc = 0xc000000
	StencilFuncAlways       StencilFunc = 0xe000000
)

const (
	StencilOpKeep     StencilOp = 0
	StencilOpZero     StencilOp = 1
	StencilOpReplace  StencilOp = 2
	StencilOpIncr     StencilOp = 3
	StencilOpDecr     StencilOp = 4
	StencilOpInvert   StencilOp = 5
	StencilOpIncrWrap StencilOp = 6
	StencilOpDecrWrap StencilOp = 7
)

const (
	CullNone CullMode = 0
	CullCw   CullMode = 1
	CullCcw  CullMode = 2
)

const (
	PassTypeOpaque       PassType = 0
	PassTypeTranslucent  PassType = 0x2000000
	PassTypeDiscard      PassType = 0x4000000
	PassTypeMaskUpdate   PassType = 0x6000000
	PassTypeDepthReplace PassType = 0xa000000
)

const (
	PolygonModeTriangleFill  PolygonMode = 0
	PolygonModeLine          PolygonMode = 0x8000
	PolygonModePoint10uv     PolygonMode = 0x10000
	PolygonModePoint         PolygonMode = 0x18000
	PolygonModePoint01uv     PolygonMode = 0x20000
	PolygonModeTriangleLine  PolygonMode = 0x28000
	PolygonModeTrianglePoint PolygonMode = 0x30000
)

const (
	ColorSwizzle4ABGR ColorSwizzle4Mode = 0
	ColorSwizzle4ARGB ColorSwizzle4Mode = 0x100000
	ColorSwizzle4RGBA ColorSwizzle4Mode = 0x200000
	ColorSwizzle4BGRA ColorSwizzle4Mode = 0x300000
)

const (
	ColorSwizzle3Bgr ColorSwizzle3Mode = 0
	ColorSwizzle3RGB ColorSwizzle3Mode = 0x100000
)

const (
	ColorSwizzle2Gr ColorSwizzle2Mode = 0
	ColorSwizzle2Rg ColorSwizzle2Mode = 0x100000
	ColorSwizzle2Ra ColorSwizzle2Mode = 0x200000
	ColorSwizzle2Ar ColorSwizzle2Mode = 0x300000
)

const (
	ColorSwizzle1R ColorSwizzle1Mode = 0
	ColorSwizzle1G ColorSwizzle1Mode = 0x100000
	ColorSwizzle1A ColorSwizzle1Mode = 0x100000
)

const (
	ColorBaseFormatU8u8u8u8     ColorBaseFormat = 0
	ColorBaseFormatU8u8u8       ColorBaseFormat = 0x10000000
	ColorBaseFormatU5u6u5       ColorBaseFormat = 0x30000000
	ColorBaseFormatU1u5u5u5     ColorBaseFormat = 0x40000000
	ColorBaseFormatU4u4u4u4     ColorBaseFormat = 0x50000000
	ColorBaseFormatU8u3u3u2     ColorBaseFormat = 0x60000000
	ColorBaseFormatF16          ColorBaseFormat = 0xf0000000
	ColorBaseFormatF16f16       ColorBaseFormat = 0x800000
	ColorBaseFormatF32          ColorBaseFormat = 0x10800000
	ColorBaseFormatS16          ColorBaseFormat = 0x20800000
	ColorBaseFormatS16s16       ColorBaseFormat = 0x30800000
	ColorBaseFormatU16          ColorBaseFormat = 0x40800000
	ColorBaseFormatU16u16       ColorBaseFormat = 0x50800000
	ColorBaseFormatU2u10u10u10  ColorBaseFormat = 0x60800000
	ColorBaseFormatU8           ColorBaseFormat = 0x80800000
	ColorBaseFormatS8           ColorBaseFormat = 0x90800000
	ColorBaseFormatS5s5u6       ColorBaseFormat = 0xa0800000
	ColorBaseFormatU8u8         ColorBaseFormat = 0xb0800000
	ColorBaseFormatS8s8         ColorBaseFormat = 0xc0800000
	ColorBaseFormatU8s8s8u8     ColorBaseFormat = 0xd0800000
	ColorBaseFormatS8s8s8s8     ColorBaseFormat = 0xe0800000
	ColorBaseFormatF16f16f16f16 ColorBaseFormat = 0x1000000
	ColorBaseFormatF32f32       ColorBaseFormat = 0x11000000
	ColorBaseFormatF11f11f10    ColorBaseFormat = 0x21000000
	ColorBaseFormatSe5m9m9m9    ColorBaseFormat = 0x31000000
	ColorBaseFormatU2f10f10f10  ColorBaseFormat = 0x41000000
)

const (
	ColorFormatU8u8u8u8ABGR     ColorFormat = 0
	ColorFormatU8u8u8u8ARGB     ColorFormat = 0x100000
	ColorFormatU8u8u8u8RGBA     ColorFormat = 0x200000
	ColorFormatU8u8u8u8BGRA     ColorFormat = 0x300000
	ColorFormatU8u8u8Bgr        ColorFormat = 0x10000000
	ColorFormatU8u8u8RGB        ColorFormat = 0x10100000
	ColorFormatU5u6u5Bgr        ColorFormat = 0x30000000
	ColorFormatU5u6u5RGB        ColorFormat = 0x30100000
	ColorFormatU1u5u5u5ABGR     ColorFormat = 0x40000000
	ColorFormatU1u5u5u5ARGB     ColorFormat = 0x40100000
	ColorFormatU5u5u5u1RGBA     ColorFormat = 0x40200000
	ColorFormatU5u5u5u1BGRA     ColorFormat = 0x40300000
	ColorFormatU4u4u4u4ABGR     ColorFormat = 0x50000000
	ColorFormatU4u4u4u4ARGB     ColorFormat = 0x50100000
	ColorFormatU4u4u4u4RGBA     ColorFormat = 0x50200000
	ColorFormatU4u4u4u4BGRA     ColorFormat = 0x50300000
	ColorFormatU8u3u3u2ARGB     ColorFormat = 0x60000000
	ColorFormatF16R             ColorFormat = 0xf0000000
	ColorFormatF16G             ColorFormat = 0xf0100000
	ColorFormatF16f16Gr         ColorFormat = 0x800000
	ColorFormatF16f16Rg         ColorFormat = 0x900000
	ColorFormatF32R             ColorFormat = 0x10800000
	ColorFormatS16R             ColorFormat = 0x20800000
	ColorFormatS16G             ColorFormat = 0x20900000
	ColorFormatS16s16Gr         ColorFormat = 0x30800000
	ColorFormatS16s16Rg         ColorFormat = 0x30900000
	ColorFormatU16R             ColorFormat = 0x40800000
	ColorFormatU16G             ColorFormat = 0x40900000
	ColorFormatU16u16Gr         ColorFormat = 0x50800000
	ColorFormatU16u16Rg         ColorFormat = 0x50900000
	ColorFormatU2u10u10u10ABGR  ColorFormat = 0x60800000
	ColorFormatU2u10u10u10ARGB  ColorFormat = 0x60900000
	ColorFormatU10u10u10u2RGBA  ColorFormat = 0x60a00000
	ColorFormatU10u10u10u2BGRA  ColorFormat = 0x60b00000
	ColorFormatU8R              ColorFormat = 0x80800000
	ColorFormatU8A              ColorFormat = 0x80900000
	ColorFormatS8R              ColorFormat = 0x90800000
	ColorFormatS8A              ColorFormat = 0x90900000
	ColorFormatU6s5s5Bgr        ColorFormat = 0xa0800000
	ColorFormatS5s5u6RGB        ColorFormat = 0xa0900000
	ColorFormatU8u8Gr           ColorFormat = 0xb0800000
	ColorFormatU8u8Rg           ColorFormat = 0xb0900000
	ColorFormatU8u8Ra           ColorFormat = 0xb0a00000
	ColorFormatU8u8Ar           ColorFormat = 0xb0b00000
	ColorFormatS8s8Gr           ColorFormat = 0xc0800000
	ColorFormatS8s8Rg           ColorFormat = 0xc0900000
	ColorFormatS8s8Ra           ColorFormat = 0xc0a00000
	ColorFormatS8s8Ar           ColorFormat = 0xc0b00000
	ColorFormatU8s8s8u8ABGR     ColorFormat = 0xd0800000
	ColorFormatU8u8s8s8ARGB     ColorFormat = 0xd0900000
	ColorFormatU8s8s8u8RGBA     ColorFormat = 0xd0a00000
	ColorFormatS8s8u8u8BGRA     ColorFormat = 0xd0b00000
	ColorFormatS8s8s8s8ABGR     ColorFormat = 0xe0800000
	ColorFormatS8s8s8s8ARGB     ColorFormat = 0xe0900000
	ColorFormatS8s8s8s8RGBA     ColorFormat = 0xe0a00000
	ColorFormatS8s8s8s8BGRA     ColorFormat = 0xe0b00000
	ColorFormatF16f16f16f16ABGR ColorFormat = 0x1000000
	ColorFormatF16f16f16f16ARGB ColorFormat = 0x1100000
	ColorFormatF16f16f16f16RGBA ColorFormat = 0x1200000
	ColorFormatF16f16f16f16BGRA ColorFormat = 0x1300000
	ColorFormatF32f32Gr         ColorFormat = 0x11000000
	ColorFormatF32f32Rg         ColorFormat = 0x11100000
	ColorFormatF10f11f11Bgr     ColorFormat = 0x21000000
	ColorFormatF11f11f10RGB     ColorFormat = 0x21100000
	ColorFormatSe5m9m9m9Bgr     ColorFormat = 0x31000000
	ColorFormatSe5m9m9m9RGB     ColorFormat = 0x31100000
	ColorFormatU2f10f10f10ABGR  ColorFormat = 0x41000000
	ColorFormatU2f10f10f10ARGB  ColorFormat = 0x41100000
	ColorFormatF10f10f10u2RGBA  ColorFormat = 0x41200000
	ColorFormatF10f10f10u2BGRA  ColorFormat = 0x41300000
	ColorFormatA8b8g8r8         ColorFormat = 0
	ColorFormatA8r8g8b8         ColorFormat = 0x100000
	ColorFormatR5g6b5           ColorFormat = 0x30100000
	ColorFormatA1r5g5b5         ColorFormat = 0x40100000
	ColorFormatA4r4g4b4         ColorFormat = 0x50100000
	ColorFormatA8               ColorFormat = 0x80900000
)

const (
	ColorSurfaceLinear   ColorSurfaceType = 0
	ColorSurfaceTiled    ColorSurfaceType = 0x4000000
	ColorSurfaceSwizzled ColorSurfaceType = 0x8000000
)

const (
	ColorSurfaceGammaNone ColorSurfaceGammaMode = 0
	ColorSurfaceGammaR    ColorSurfaceGammaMode = 0x1000
	ColorSurfaceGammaGr   ColorSurfaceGammaMode = 0x3000
	ColorSurfaceGammaBgr  ColorSurfaceGammaMode = 0x1000
)

const (
	ColorSurfaceDitherDisabled ColorSurfaceDitherMode = 0
	ColorSurfaceDitherEnabled  ColorSurfaceDitherMode = 8
)

const (
	DepthStencilSurfaceLinear DepthStencilSurfaceType = 0
	DepthStencilSurfaceTiled  DepthStencilSurfaceType = 0x11000
)

const (
	OutputRegisterFormatDeclared OutputRegisterFormat = 0
	OutputRegisterFormatUchar4   OutputRegisterFormat = 1
	OutputRegisterFormatChar4    OutputRegisterFormat = 2
	OutputRegisterFormatUshort2  OutputRegisterFormat = 3
	OutputRegisterFormatShort2   OutputRegisterFormat = 4
	OutputRegisterFormatHalf4    OutputRegisterFormat = 5
	OutputRegisterFormatHalf2    OutputRegisterFormat = 6
	OutputRegisterFormatFloat2   OutputRegisterFormat = 7
	OutputRegisterFormatFloat    OutputRegisterFormat = 8
)

const (
	MultisampleNone MultisampleMode = 0
	Multisample2x   MultisampleMode = 1
	Multisample4x   MultisampleMode = 2
)

const (
	TextureSwizzle4ABGR TextureSwizzle4Mode = 0
	TextureSwizzle4ARGB TextureSwizzle4Mode = 0x1000
	TextureSwizzle4RGBA TextureSwizzle4Mode = 0x2000
	TextureSwizzle4BGRA TextureSwizzle4Mode = 0x3000
	TextureSwizzle41bgr TextureSwizzle4Mode = 0x4000
	TextureSwizzle41rgb TextureSwizzle4Mode = 0x5000
	TextureSwizzle4Rgb1 TextureSwizzle4Mode = 0x6000
	TextureSwizzle4Bgr1 TextureSwizzle4Mode = 0x7000
)

const (
	TextureSwizzle3Bgr TextureSwizzle3Mode = 0
	TextureSwizzle3RGB TextureSwizzle3Mode = 0x1000
)

const (
	TextureSwizzle2Gr   TextureSwizzle2Mode = 0
	TextureSwizzle200gr TextureSwizzle2Mode = 0x1000
	TextureSwizzle2Grrr TextureSwizzle2Mode = 0x2000
	TextureSwizzle2Rggg TextureSwizzle2Mode = 0x3000
	TextureSwizzle2Grgr TextureSwizzle2Mode = 0x4000
	TextureSwizzle200rg TextureSwizzle2Mode = 0x5000
)

const (
	TextureSwizzle2SD TextureSwizzle2ModeAlt = 0
	TextureSwizzle2Ds TextureSwizzle2ModeAlt = 0x1000
)

const (
	TextureSwizzle1R    TextureSwizzle1Mode = 0
	TextureSwizzle1000r TextureSwizzle1Mode = 0x1000
	TextureSwizzle1111r TextureSwizzle1Mode = 0x2000
	TextureSwizzle1Rrrr TextureSwizzle1Mode = 0x3000
	TextureSwizzle10rrr TextureSwizzle1Mode = 0x4000
	TextureSwizzle11rrr TextureSwizzle1Mode = 0x5000
	TextureSwizzle1R000 TextureSwizzle1Mode = 0x6000
	TextureSwizzle1R111 TextureSwizzle1Mode = 0x7000
)

const (
	TextureSwizzleYuyvCsc0 TextureSwizzleYUV422Mode = 0
	TextureSwizzleYvyuCsc0 TextureSwizzleYUV422Mode = 0x1000
	TextureSwizzleUyvyCsc0 TextureSwizzleYUV422Mode = 0x2000
	TextureSwizzleVyuyCsc0 TextureSwizzleYUV422Mode = 0x3000
	TextureSwizzleYuyvCsc1 TextureSwizzleYUV422Mode = 0x4000
	TextureSwizzleYvyuCsc1 TextureSwizzleYUV422Mode = 0x5000
	TextureSwizzleUyvyCsc1 TextureSwizzleYUV422Mode = 0x6000
	TextureSwizzleVyuyCsc1 TextureSwizzleYUV422Mode = 0x7000
)

const (
	TextureSwizzleYUVCsc0 TextureSwizzleYUV420Mode = 0
	TextureSwizzleYvuCsc0 TextureSwizzleYUV420Mode = 0x1000
	TextureSwizzleYUVCsc1 TextureSwizzleYUV420Mode = 0x2000
	TextureSwizzleYvuCsc1 TextureSwizzleYUV420Mode = 0x3000
)

const (
	TextureBaseFormatU8           TextureBaseFormat = 0
	TextureBaseFormatS8           TextureBaseFormat = 0x1000000
	TextureBaseFormatU4u4u4u4     TextureBaseFormat = 0x2000000
	TextureBaseFormatU8u3u3u2     TextureBaseFormat = 0x3000000
	TextureBaseFormatU1u5u5u5     TextureBaseFormat = 0x4000000
	TextureBaseFormatU5u6u5       TextureBaseFormat = 0x5000000
	TextureBaseFormatS5s5u6       TextureBaseFormat = 0x6000000
	TextureBaseFormatU8u8         TextureBaseFormat = 0x7000000
	TextureBaseFormatS8s8         TextureBaseFormat = 0x8000000
	TextureBaseFormatU16          TextureBaseFormat = 0x9000000
	TextureBaseFormatS16          TextureBaseFormat = 0xa000000
	TextureBaseFormatF16          TextureBaseFormat = 0xb000000
	TextureBaseFormatU8u8u8u8     TextureBaseFormat = 0xc000000
	TextureBaseFormatS8s8s8s8     TextureBaseFormat = 0xd000000
	TextureBaseFormatU2u10u10u10  TextureBaseFormat = 0xe000000
	TextureBaseFormatU16u16       TextureBaseFormat = 0xf000000
	TextureBaseFormatS16s16       TextureBaseFormat = 0x10000000
	TextureBaseFormatF16f16       TextureBaseFormat = 0x11000000
	TextureBaseFormatF32          TextureBaseFormat = 0x12000000
	TextureBaseFormatF32m         TextureBaseFormat = 0x13000000
	TextureBaseFormatX8s8s8u8     TextureBaseFormat = 0x14000000
	TextureBaseFormatX8u24        TextureBaseFormat = 0x15000000
	TextureBaseFormatU32          TextureBaseFormat = 0x17000000
	TextureBaseFormatS32          TextureBaseFormat = 0x18000000
	TextureBaseFormatSe5m9m9m9    TextureBaseFormat = 0x19000000
	TextureBaseFormatF11f11f10    TextureBaseFormat = 0x1a000000
	TextureBaseFormatF16f16f16f16 TextureBaseFormat = 0x1b000000
	TextureBaseFormatU16u16u16u16 TextureBaseFormat = 0x1c000000
	TextureBaseFormatS16s16s16s16 TextureBaseFormat = 0x1d000000
	TextureBaseFormatF32f32       TextureBaseFormat = 0x1e000000
	TextureBaseFormatU32u32       TextureBaseFormat = 0x1f000000
	TextureBaseFormatPvrt2bpp     TextureBaseFormat = 0x80000000
	TextureBaseFormatPvrt4bpp     TextureBaseFormat = 0x81000000
	TextureBaseFormatPvrtii2bpp   TextureBaseFormat = 0x82000000
	TextureBaseFormatPvrtii4bpp   TextureBaseFormat = 0x83000000
	TextureBaseFormatEtc1         TextureBaseFormat = 0x84000000
	TextureBaseFormatUbc1         TextureBaseFormat = 0x85000000
	TextureBaseFormatUbc2         TextureBaseFormat = 0x86000000
	TextureBaseFormatUbc3         TextureBaseFormat = 0x87000000
	TextureBaseFormatUbc4         TextureBaseFormat = 0x88000000
	TextureBaseFormatSbc4         TextureBaseFormat = 0x89000000
	TextureBaseFormatUbc5         TextureBaseFormat = 0x8a000000
	TextureBaseFormatSbc5         TextureBaseFormat = 0x8b000000
	TextureBaseFormatYuv420p2     TextureBaseFormat = 0x90000000
	TextureBaseFormatYuv420p3     TextureBaseFormat = 0x91000000
	TextureBaseFormatYUV422       TextureBaseFormat = 0x92000000
	TextureBaseFormatP4           TextureBaseFormat = 0x94000000
	TextureBaseFormatP8           TextureBaseFormat = 0x95000000
	TextureBaseFormatU8u8u8       TextureBaseFormat = 0x98000000
	TextureBaseFormatS8s8s8       TextureBaseFormat = 0x99000000
	TextureBaseFormatU2f10f10f10  TextureBaseFormat = 0x9a000000
)

const (
	TextureFormatU8000r           TextureFormat = 0x1000
	TextureFormatU8111r           TextureFormat = 0x2000
	TextureFormatU8Rrrr           TextureFormat = 0x3000
	TextureFormatU80rrr           TextureFormat = 0x4000
	TextureFormatU81rrr           TextureFormat = 0x5000
	TextureFormatU8R000           TextureFormat = 0x6000
	TextureFormatU8R111           TextureFormat = 0x7000
	TextureFormatU8R              TextureFormat = 0
	TextureFormatS8000r           TextureFormat = 0x1001000
	TextureFormatS8111r           TextureFormat = 0x1002000
	TextureFormatS8Rrrr           TextureFormat = 0x1003000
	TextureFormatS80rrr           TextureFormat = 0x1004000
	TextureFormatS81rrr           TextureFormat = 0x1005000
	TextureFormatS8R000           TextureFormat = 0x1006000
	TextureFormatS8R111           TextureFormat = 0x1007000
	TextureFormatS8R              TextureFormat = 0x1000000
	TextureFormatU4u4u4u4ABGR     TextureFormat = 0x2000000
	TextureFormatU4u4u4u4ARGB     TextureFormat = 0x2001000
	TextureFormatU4u4u4u4RGBA     TextureFormat = 0x2002000
	TextureFormatU4u4u4u4BGRA     TextureFormat = 0x2003000
	TextureFormatX4u4u4u41bgr     TextureFormat = 0x2004000
	TextureFormatX4u4u4u41rgb     TextureFormat = 0x2005000
	TextureFormatU4u4u4x4Rgb1     TextureFormat = 0x2006000
	TextureFormatU4u4u4x4Bgr1     TextureFormat = 0x2007000
	TextureFormatU8u3u3u2ARGB     TextureFormat = 0x3000000
	TextureFormatU1u5u5u5ABGR     TextureFormat = 0x4000000
	TextureFormatU1u5u5u5ARGB     TextureFormat = 0x4001000
	TextureFormatU5u5u5u1RGBA     TextureFormat = 0x4002000
	TextureFormatU5u5u5u1BGRA     TextureFormat = 0x4003000
	TextureFormatX1u5u5u51bgr     TextureFormat = 0x4004000
	TextureFormatX1u5u5u51rgb     TextureFormat = 0x4005000
	TextureFormatU5u5u5x1Rgb1     TextureFormat = 0x4006000
	TextureFormatU5u5u5x1Bgr1     TextureFormat = 0x4007000
	TextureFormatU5u6u5Bgr        TextureFormat = 0x5000000
	TextureFormatU5u6u5RGB        TextureFormat = 0x5001000
	TextureFormatU6s5s5Bgr        TextureFormat = 0x6000000
	TextureFormatS5s5u6RGB        TextureFormat = 0x6001000
	TextureFormatU8u800gr         TextureFormat = 0x7001000
	TextureFormatU8u8Grrr         TextureFormat = 0x7002000
	TextureFormatU8u8Rggg         TextureFormat = 0x7003000
	TextureFormatU8u8Grgr         TextureFormat = 0x7004000
	TextureFormatU8u800rg         TextureFormat = 0x7005000
	TextureFormatU8u8Gr           TextureFormat = 0x7000000
	TextureFormatS8s800gr         TextureFormat = 0x8001000
	TextureFormatS8s8Grrr         TextureFormat = 0x8002000
	TextureFormatS8s8Rggg         TextureFormat = 0x8003000
	TextureFormatS8s8Grgr         TextureFormat = 0x8004000
	TextureFormatS8s800rg         TextureFormat = 0x8005000
	TextureFormatS8s8Gr           TextureFormat = 0x8000000
	TextureFormatU16000r          TextureFormat = 0x9001000
	TextureFormatU16111r          TextureFormat = 0x9002000
	TextureFormatU16Rrrr          TextureFormat = 0x9003000
	TextureFormatU160rrr          TextureFormat = 0x9004000
	TextureFormatU161rrr          TextureFormat = 0x9005000
	TextureFormatU16R000          TextureFormat = 0x9006000
	TextureFormatU16R111          TextureFormat = 0x9007000
	TextureFormatU16R             TextureFormat = 0x9000000
	TextureFormatS16000r          TextureFormat = 0xa001000
	TextureFormatS16111r          TextureFormat = 0xa002000
	TextureFormatS16Rrrr          TextureFormat = 0xa003000
	TextureFormatS160rrr          TextureFormat = 0xa004000
	TextureFormatS161rrr          TextureFormat = 0xa005000
	TextureFormatS16R000          TextureFormat = 0xa006000
	TextureFormatS16R111          TextureFormat = 0xa007000
	TextureFormatS16R             TextureFormat = 0xa000000
	TextureFormatF16000r          TextureFormat = 0xb001000
	TextureFormatF16111r          TextureFormat = 0xb002000
	TextureFormatF16Rrrr          TextureFormat = 0xb003000
	TextureFormatF160rrr          TextureFormat = 0xb004000
	TextureFormatF161rrr          TextureFormat = 0xb005000
	TextureFormatF16R000          TextureFormat = 0xb006000
	TextureFormatF16R111          TextureFormat = 0xb007000
	TextureFormatF16R             TextureFormat = 0xb000000
	TextureFormatU8u8u8u8ABGR     TextureFormat = 0xc000000
	TextureFormatU8u8u8u8ARGB     TextureFormat = 0xc001000
	TextureFormatU8u8u8u8RGBA     TextureFormat = 0xc002000
	TextureFormatU8u8u8u8BGRA     TextureFormat = 0xc003000
	TextureFormatX8u8u8u81bgr     TextureFormat = 0xc004000
	TextureFormatX8u8u8u81rgb     TextureFormat = 0xc005000
	TextureFormatU8u8u8x8Rgb1     TextureFormat = 0xc006000
	TextureFormatU8u8u8x8Bgr1     TextureFormat = 0xc007000
	TextureFormatS8s8s8s8ABGR     TextureFormat = 0xd000000
	TextureFormatS8s8s8s8ARGB     TextureFormat = 0xd001000
	TextureFormatS8s8s8s8RGBA     TextureFormat = 0xd002000
	TextureFormatS8s8s8s8BGRA     TextureFormat = 0xd003000
	TextureFormatX8s8s8s81bgr     TextureFormat = 0xd004000
	TextureFormatX8s8s8s81rgb     TextureFormat = 0xd005000
	TextureFormatS8s8s8x8Rgb1     TextureFormat = 0xd006000
	TextureFormatS8s8s8x8Bgr1     TextureFormat = 0xd007000
	TextureFormatU2u10u10u10ABGR  TextureFormat = 0xe000000
	TextureFormatU2u10u10u10ARGB  TextureFormat = 0xe001000
	TextureFormatU10u10u10u2RGBA  TextureFormat = 0xe002000
	TextureFormatU10u10u10u2BGRA  TextureFormat = 0xe003000
	TextureFormatX2u10u10u101bgr  TextureFormat = 0xe004000
	TextureFormatX2u10u10u101rgb  TextureFormat = 0xe005000
	TextureFormatU10u10u10x2Rgb1  TextureFormat = 0xe006000
	TextureFormatU10u10u10x2Bgr1  TextureFormat = 0xe007000
	TextureFormatU16u1600gr       TextureFormat = 0xf001000
	TextureFormatU16u16Grrr       TextureFormat = 0xf002000
	TextureFormatU16u16Rggg       TextureFormat = 0xf003000
	TextureFormatU16u16Grgr       TextureFormat = 0xf004000
	TextureFormatU16u1600rg       TextureFormat = 0xf005000
	TextureFormatU16u16Gr         TextureFormat = 0xf000000
	TextureFormatS16s1600gr       TextureFormat = 0x10001000
	TextureFormatS16s16Grrr       TextureFormat = 0x10002000
	TextureFormatS16s16Rggg       TextureFormat = 0x10003000
	TextureFormatS16s16Grgr       TextureFormat = 0x10004000
	TextureFormatS16s1600rg       TextureFormat = 0x10005000
	TextureFormatS16s16Gr         TextureFormat = 0x10000000
	TextureFormatF16f1600gr       TextureFormat = 0x11001000
	TextureFormatF16f16Grrr       TextureFormat = 0x11002000
	TextureFormatF16f16Rggg       TextureFormat = 0x11003000
	TextureFormatF16f16Grgr       TextureFormat = 0x11004000
	TextureFormatF16f1600rg       TextureFormat = 0x11005000
	TextureFormatF16f16Gr         TextureFormat = 0x11000000
	TextureFormatF32000r          TextureFormat = 0x12001000
	TextureFormatF32111r          TextureFormat = 0x12002000
	TextureFormatF32Rrrr          TextureFormat = 0x12003000
	TextureFormatF320rrr          TextureFormat = 0x12004000
	TextureFormatF321rrr          TextureFormat = 0x12005000
	TextureFormatF32R000          TextureFormat = 0x12006000
	TextureFormatF32R111          TextureFormat = 0x12007000
	TextureFormatF32R             TextureFormat = 0x12000000
	TextureFormatF32m000r         TextureFormat = 0x13001000
	TextureFormatF32m111r         TextureFormat = 0x13002000
	TextureFormatF32mRrrr         TextureFormat = 0x13003000
	TextureFormatF32m0rrr         TextureFormat = 0x13004000
	TextureFormatF32m1rrr         TextureFormat = 0x13005000
	TextureFormatF32mR000         TextureFormat = 0x13006000
	TextureFormatF32mR111         TextureFormat = 0x13007000
	TextureFormatF32mR            TextureFormat = 0x13000000
	TextureFormatX8s8s8u81bgr     TextureFormat = 0x14000000
	TextureFormatX8u8s8s81rgb     TextureFormat = 0x14001000
	TextureFormatX8u24SD          TextureFormat = 0x15000000
	TextureFormatU24x8Ds          TextureFormat = 0x15001000
	TextureFormatU32000r          TextureFormat = 0x17001000
	TextureFormatU32111r          TextureFormat = 0x17002000
	TextureFormatU32Rrrr          TextureFormat = 0x17003000
	TextureFormatU320rrr          TextureFormat = 0x17004000
	TextureFormatU321rrr          TextureFormat = 0x17005000
	TextureFormatU32R000          TextureFormat = 0x17006000
	TextureFormatU32R111          TextureFormat = 0x17007000
	TextureFormatU32R             TextureFormat = 0x17000000
	TextureFormatS32000r          TextureFormat = 0x18001000
	TextureFormatS32111r          TextureFormat = 0x18002000
	TextureFormatS32Rrrr          TextureFormat = 0x18003000
	TextureFormatS320rrr          TextureFormat = 0x18004000
	TextureFormatS321rrr          TextureFormat = 0x18005000
	TextureFormatS32R000          TextureFormat = 0x18006000
	TextureFormatS32R111          TextureFormat = 0x18007000
	TextureFormatS32R             TextureFormat = 0x18000000
	TextureFormatSe5m9m9m9Bgr     TextureFormat = 0x19000000
	TextureFormatSe5m9m9m9RGB     TextureFormat = 0x19001000
	TextureFormatF10f11f11Bgr     TextureFormat = 0x1a000000
	TextureFormatF11f11f10RGB     TextureFormat = 0x1a001000
	TextureFormatF16f16f16f16ABGR TextureFormat = 0x1b000000
	TextureFormatF16f16f16f16ARGB TextureFormat = 0x1b001000
	TextureFormatF16f16f16f16RGBA TextureFormat = 0x1b002000
	TextureFormatF16f16f16f16BGRA TextureFormat = 0x1b003000
	TextureFormatX16f16f16f161bgr TextureFormat = 0x1b004000
	TextureFormatX16f16f16f161rgb TextureFormat = 0x1b005000
	TextureFormatF16f16f16x16Rgb1 TextureFormat = 0x1b006000
	TextureFormatF16f16f16x16Bgr1 TextureFormat = 0x1b007000
	TextureFormatU16u16u16u16ABGR TextureFormat = 0x1c000000
	TextureFormatU16u16u16u16ARGB TextureFormat = 0x1c001000
	TextureFormatU16u16u16u16RGBA TextureFormat = 0x1c002000
	TextureFormatU16u16u16u16BGRA TextureFormat = 0x1c003000
	TextureFormatX16u16u16u161bgr TextureFormat = 0x1c004000
	TextureFormatX16u16u16u161rgb TextureFormat = 0x1c005000
	TextureFormatU16u16u16x16Rgb1 TextureFormat = 0x1c006000
	TextureFormatU16u16u16x16Bgr1 TextureFormat = 0x1c007000
	TextureFormatS16s16s16s16ABGR TextureFormat = 0x1d000000
	TextureFormatS16s16s16s16ARGB TextureFormat = 0x1d001000
	TextureFormatS16s16s16s16RGBA TextureFormat = 0x1d002000
	TextureFormatS16s16s16s16BGRA TextureFormat = 0x1d003000
	TextureFormatX16s16s16s161bgr TextureFormat = 0x1d004000
	TextureFormatX16s16s16s161rgb TextureFormat = 0x1d005000
	TextureFormatS16s16s16x16Rgb1 TextureFormat = 0x1d006000
	TextureFormatS16s16s16x16Bgr1 TextureFormat = 0x1d007000
	TextureFormatF32f3200gr       TextureFormat = 0x1e001000
	TextureFormatF32f32Grrr       TextureFormat = 0x1e002000
	TextureFormatF32f32Rggg       TextureFormat = 0x1e003000
	TextureFormatF32f32Grgr       TextureFormat = 0x1e004000
	TextureFormatF32f3200rg       TextureFormat = 0x1e005000
	TextureFormatF32f32Gr         TextureFormat = 0x1e000000
	TextureFormatU32u3200gr       TextureFormat = 0x1f001000
	TextureFormatU32u32Grrr       TextureFormat = 0x1f002000
	TextureFormatU32u32Rggg       TextureFormat = 0x1f003000
	TextureFormatU32u32Grgr       TextureFormat = 0x1f004000
	TextureFormatU32u3200rg       TextureFormat = 0x1f005000
	TextureFormatU32u32Gr         TextureFormat = 0x1f000000
	TextureFormatPvrt2bppABGR     TextureFormat = 0x80000000
	TextureFormatPvrt2bpp1bgr     TextureFormat = 0x80004000
	TextureFormatPvrt4bppABGR     TextureFormat = 0x81000000
	TextureFormatPvrt4bpp1bgr     TextureFormat = 0x81004000
	TextureFormatPvrtii2bppABGR   TextureFormat = 0x82000000
	TextureFormatPvrtii2bpp1bgr   TextureFormat = 0x82004000
	TextureFormatPvrtii4bppABGR   TextureFormat = 0x83000000
	TextureFormatPvrtii4bpp1bgr   TextureFormat = 0x83004000
	TextureFormatEtc11bgr         TextureFormat = 0x84000000
	TextureFormatUbc1ABGR         TextureFormat = 0x85000000
	TextureFormatUbc11bgr         TextureFormat = 0x85004000
	TextureFormatUbc2ABGR         TextureFormat = 0x86000000
	TextureFormatUbc21bgr         TextureFormat = 0x86004000
	TextureFormatUbc3ABGR         TextureFormat = 0x87000000
	TextureFormatUbc31bgr         TextureFormat = 0x87004000
	TextureFormatUbc4000r         TextureFormat = 0x88001000
	TextureFormatUbc4111r         TextureFormat = 0x88002000
	TextureFormatUbc4Rrrr         TextureFormat = 0x88003000
	TextureFormatUbc40rrr         TextureFormat = 0x88004000
	TextureFormatUbc41rrr         TextureFormat = 0x88005000
	TextureFormatUbc4R000         TextureFormat = 0x88006000
	TextureFormatUbc4R111         TextureFormat = 0x88007000
	TextureFormatUbc4R            TextureFormat = 0x88000000
	TextureFormatSbc4000r         TextureFormat = 0x89001000
	TextureFormatSbc4111r         TextureFormat = 0x89002000
	TextureFormatSbc4Rrrr         TextureFormat = 0x89003000
	TextureFormatSbc40rrr         TextureFormat = 0x89004000
	TextureFormatSbc41rrr         TextureFormat = 0x89005000
	TextureFormatSbc4R000         TextureFormat = 0x89006000
	TextureFormatSbc4R111         TextureFormat = 0x89007000
	TextureFormatSbc4R            TextureFormat = 0x89000000
	TextureFormatUbc500gr         TextureFormat = 0x8a001000
	TextureFormatUbc5Grrr         TextureFormat = 0x8a002000
	TextureFormatUbc5Rggg         TextureFormat = 0x8a003000
	TextureFormatUbc5Grgr         TextureFormat = 0x8a004000
	TextureFormatUbc500rg         TextureFormat = 0x8a005000
	TextureFormatUbc5Gr           TextureFormat = 0x8a000000
	TextureFormatSbc500gr         TextureFormat = 0x8b001000
	TextureFormatSbc5Grrr         TextureFormat = 0x8b002000
	TextureFormatSbc5Rggg         TextureFormat = 0x8b003000
	TextureFormatSbc5Grgr         TextureFormat = 0x8b004000
	TextureFormatSbc500rg         TextureFormat = 0x8b005000
	TextureFormatSbc5Gr           TextureFormat = 0x8b000000
	TextureFormatYuv420p2Csc0     TextureFormat = 0x90000000
	TextureFormatYvu420p2Csc0     TextureFormat = 0x90001000
	TextureFormatYuv420p2Csc1     TextureFormat = 0x90002000
	TextureFormatYvu420p2Csc1     TextureFormat = 0x90003000
	TextureFormatYuv420p3Csc0     TextureFormat = 0x91000000
	TextureFormatYvu420p3Csc0     TextureFormat = 0x91001000
	TextureFormatYuv420p3Csc1     TextureFormat = 0x91002000
	TextureFormatYvu420p3Csc1     TextureFormat = 0x91003000
	TextureFormatYuyv422Csc0      TextureFormat = 0x92000000
	TextureFormatYvyu422Csc0      TextureFormat = 0x92001000
	TextureFormatUyvy422Csc0      TextureFormat = 0x92002000
	TextureFormatVyuy422Csc0      TextureFormat = 0x92003000
	TextureFormatYuyv422Csc1      TextureFormat = 0x92004000
	TextureFormatYvyu422Csc1      TextureFormat = 0x92005000
	TextureFormatUyvy422Csc1      TextureFormat = 0x92006000
	TextureFormatVyuy422Csc1      TextureFormat = 0x92007000
	TextureFormatP4ABGR           TextureFormat = 0x94000000
	TextureFormatP4ARGB           TextureFormat = 0x94001000
	TextureFormatP4RGBA           TextureFormat = 0x94002000
	TextureFormatP4BGRA           TextureFormat = 0x94003000
	TextureFormatP41bgr           TextureFormat = 0x94004000
	TextureFormatP41rgb           TextureFormat = 0x94005000
	TextureFormatP4Rgb1           TextureFormat = 0x94006000
	TextureFormatP4Bgr1           TextureFormat = 0x94007000
	TextureFormatP8ABGR           TextureFormat = 0x95000000
	TextureFormatP8ARGB           TextureFormat = 0x95001000
	TextureFormatP8RGBA           TextureFormat = 0x95002000
	TextureFormatP8BGRA           TextureFormat = 0x95003000
	TextureFormatP81bgr           TextureFormat = 0x95004000
	TextureFormatP81rgb           TextureFormat = 0x95005000
	TextureFormatP8Rgb1           TextureFormat = 0x95006000
	TextureFormatP8Bgr1           TextureFormat = 0x95007000
	TextureFormatU8u8u8Bgr        TextureFormat = 0x98000000
	TextureFormatU8u8u8RGB        TextureFormat = 0x98001000
	TextureFormatS8s8s8Bgr        TextureFormat = 0x99000000
	TextureFormatS8s8s8RGB        TextureFormat = 0x99001000
	TextureFormatU2f10f10f10ABGR  TextureFormat = 0x9a000000
	TextureFormatU2f10f10f10ARGB  TextureFormat = 0x9a001000
	TextureFormatF10f10f10u2RGBA  TextureFormat = 0x9a002000
	TextureFormatF10f10f10u2BGRA  TextureFormat = 0x9a003000
	TextureFormatX2f10f10f101bgr  TextureFormat = 0x9a004000
	TextureFormatX2f10f10f101rgb  TextureFormat = 0x9a005000
	TextureFormatF10f10f10x2Rgb1  TextureFormat = 0x9a006000
	TextureFormatF10f10f10x2Bgr1  TextureFormat = 0x9a007000
	TextureFormatL8               TextureFormat = 0x5000
	TextureFormatA8               TextureFormat = 0x6000
	TextureFormatR8               TextureFormat = 0x1000
	TextureFormatA4r4g4b4         TextureFormat = 0x2001000
	TextureFormatA1r5g5b5         TextureFormat = 0x4001000
	TextureFormatR5g6b5           TextureFormat = 0x5001000
	TextureFormatA8l8             TextureFormat = 0x7002000
	TextureFormatL8a8             TextureFormat = 0x7003000
	TextureFormatG8r8             TextureFormat = 0x7001000
	TextureFormatL16              TextureFormat = 0x9005000
	TextureFormatA16              TextureFormat = 0x9006000
	TextureFormatR16              TextureFormat = 0x9001000
	TextureFormatD16              TextureFormat = 0x9000000
	TextureFormatLf16             TextureFormat = 0xb005000
	TextureFormatAf16             TextureFormat = 0xb006000
	TextureFormatRf16             TextureFormat = 0xb001000
	TextureFormatA8r8g8b8         TextureFormat = 0xc001000
	TextureFormatA8b8g8r8         TextureFormat = 0xc000000
	TextureFormatAf16lf16         TextureFormat = 0x11002000
	TextureFormatLf16af16         TextureFormat = 0x11003000
	TextureFormatGf16rf16         TextureFormat = 0x11001000
	TextureFormatLf32m            TextureFormat = 0x13005000
	TextureFormatAf32m            TextureFormat = 0x13006000
	TextureFormatRf32m            TextureFormat = 0x13001000
	TextureFormatDf32m            TextureFormat = 0x13000000
	TextureFormatVyuy             TextureFormat = 0x92003000
	TextureFormatYvyu             TextureFormat = 0x92001000
	TextureFormatUbc1             TextureFormat = 0x85000000
	TextureFormatUbc2             TextureFormat = 0x86000000
	TextureFormatUbc3             TextureFormat = 0x87000000
	TextureFormatPvrt2bpp         TextureFormat = 0x80000000
	TextureFormatPvrt4bpp         TextureFormat = 0x81000000
	TextureFormatPvrtii2bpp       TextureFormat = 0x82000000
	TextureFormatPvrtii4bpp       TextureFormat = 0x83000000
)

const (
	TextureSwizzled          TextureType = 0
	TextureCube              TextureType = 0x40000000
	TextureLinear            TextureType = 0x60000000
	TextureTiled             TextureType = 0x80000000
	TextureSwizzledArbitrary TextureType = 0xa0000000
	TextureLinearStrided     TextureType = 0xc0000000
	TextureCubeArbitrary     TextureType = 0xe0000000
)

const (
	TextureFilterPoint        TextureFilter = 0
	TextureFilterLinear       TextureFilter = 1
	TextureFilterMipmapLinear TextureFilter = 2
	TextureFilterMipmapPoint  TextureFilter = 3
)

const (
	TextureMipFilterDisabled TextureMipFilter = 0
	TextureMipFilterEnabled  TextureMipFilter = 0x200
)

const (
	TextureAddrRepeat             TextureAddrMode = 0
	TextureAddrMirror             TextureAddrMode = 1
	TextureAddrClamp              TextureAddrMode = 2
	TextureAddrMirrorClamp        TextureAddrMode = 3
	TextureAddrRepeatIgnoreBorder TextureAddrMode = 4
	TextureAddrClampFullBorder    TextureAddrMode = 5
	TextureAddrClampIgnoreBorder  TextureAddrMode = 6
	TextureAddrClampHalfBorder    TextureAddrMode = 7
)

const (
	TextureGammaNone TextureGammaMode = 0
	TextureGammaR    TextureGammaMode = 0x8000000
	TextureGammaGr   TextureGammaMode = 0x18000000
	TextureGammaBgr  TextureGammaMode = 0x8000000
)

const (
	TextureNormalizeDisabled TextureNormalizeMode = 0
	TextureNormalizeEnabled  TextureNormalizeMode = 0x80000000
)

const (
	IndexFormatU16 IndexFormat = 0
	IndexFormatU32 IndexFormat = 0x1000000
)

const (
	IndexSourceIndex16bit    IndexSource = 0
	IndexSourceIndex32bit    IndexSource = 1
	IndexSourceInstance16bit IndexSource = 2
	IndexSourceInstance32bit IndexSource = 3
)

const (
	FragmentProgramDisabled FragmentProgramMode = 0x200000
	FragmentProgramEnabled  FragmentProgramMode = 0
)

const (
	DepthWriteDisabled DepthWriteMode = 0x100000
	DepthWriteEnabled  DepthWriteMode = 0
)

const (
	LineFillLastPixelDisabled LineFillLastPixelMode = 0
	LineFillLastPixelEnabled  LineFillLastPixelMode = 0x80000
)

const (
	TwoSidedDisabled TwoSidedMode = 0
	TwoSidedEnabled  TwoSidedMode = 0x800
)

const (
	WclampModeDisabled WClampMode = 0
	WclampModeEnabled  WClampMode = 0x8000
)

const (
	ViewportDisabled ViewportMode = 0x10000
	ViewportEnabled  ViewportMode = 0
)

const (
	WbufferDisabled WBufferMode = 0
	WbufferEnabled  WBufferMode = 0x4000
)

const (
	DepthStencilForceLoadDisabled DepthStencilForceLoadMode = 0
	DepthStencilForceLoadEnabled  DepthStencilForceLoadMode = 2
)

const (
	DepthStencilForceStoreDisabled DepthStencilForceStoreMode = 0
	DepthStencilForceStoreEnabled  DepthStencilForceStoreMode = 4
)

const (
	SceneFragmentSetDependency   SceneFlags = 1
	SceneVertexWaitForDependency SceneFlags = 2
	SceneFragmentTransferSync    SceneFlags = 4
	SceneVertexTransferSync      SceneFlags = 8
)

const (
	MidscenePreserveDefaultUniformBuffers MidSceneFlags = 1
)

const (
	ColorSurfaceScaleNone          ColorSurfaceScaleMode = 0
	ColorSurfaceScaleMsaaDownscale ColorSurfaceScaleMode = 1
)

const (
	OutputRegisterSize32bit OutputRegisterSize = 0
	OutputRegisterSize64bit OutputRegisterSize = 1
)

const (
	VisibilityTestDisabled VisibilityTestMode = 0
	VisibilityTestEnabled  VisibilityTestMode = 0x4000
)

const (
	VisibilityTestOpIncrement VisibilityTestOp = 0
	VisibilityTestOpSet       VisibilityTestOp = 0x40000
)

const (
	YUVProfileBt601Standard  YuvProfile = 0
	YUVProfileBt709Standard  YuvProfile = 1
	YUVProfileBt601FullRange YuvProfile = 2
	YUVProfileBt709FullRange YuvProfile = 3
)

const (
	BlendFuncNone            BlendFunc = 0
	BlendFuncAdd             BlendFunc = 1
	BlendFuncSubtract        BlendFunc = 2
	BlendFuncReverseSubtract BlendFunc = 3
	BlendFuncMin             BlendFunc = 4
	BlendFuncMax             BlendFunc = 5
)

const (
	BlendFactorZero             BlendFactor = 0
	BlendFactorOne              BlendFactor = 1
	BlendFactorSrcColor         BlendFactor = 2
	BlendFactorOneMinusSrcColor BlendFactor = 3
	BlendFactorSrcAlpha         BlendFactor = 4
	BlendFactorOneMinusSrcAlpha BlendFactor = 5
	BlendFactorDstColor         BlendFactor = 6
	BlendFactorOneMinusDstColor BlendFactor = 7
	BlendFactorDstAlpha         BlendFactor = 8
	BlendFactorOneMinusDstAlpha BlendFactor = 9
	BlendFactorSrcAlphaSaturate BlendFactor = 10
	BlendFactorDstAlphaSaturate BlendFactor = 11
)

const (
	ColorMaskNone ColorMask = 0
	ColorMaskA    ColorMask = 1
	ColorMaskR    ColorMask = 2
	ColorMaskG    ColorMask = 4
	ColorMaskB    ColorMask = 8
	ColorMaskAll  ColorMask = 15
)

const (
	TransferFormatU8R             TransferFormat = 0
	TransferFormatU4u4u4u4ABGR    TransferFormat = 0x10000
	TransferFormatU1u5u5u5ABGR    TransferFormat = 0x20000
	TransferFormatU5u6u5Bgr       TransferFormat = 0x30000
	TransferFormatU8u8Gr          TransferFormat = 0x40000
	TransferFormatU8u8u8Bgr       TransferFormat = 0x50000
	TransferFormatU8u8u8u8ABGR    TransferFormat = 0x60000
	TransferFormatVyuy422         TransferFormat = 0x70000
	TransferFormatYvyu422         TransferFormat = 0x80000
	TransferFormatUyvy422         TransferFormat = 0x90000
	TransferFormatYuyv422         TransferFormat = 0xa0000
	TransferFormatU2u10u10u10ABGR TransferFormat = 0xd0000
	TransferFormatRaw16           TransferFormat = 0xf0000
	TransferFormatRaw32           TransferFormat = 0x110000
	TransferFormatRaw64           TransferFormat = 0x120000
	TransferFormatRaw128          TransferFormat = 0x130000
)

const (
	TransferFragmentSync TransferFlags = 1
	TransferVertexSync   TransferFlags = 2
)

const (
	TransferColorkeyNone   TransferColorKeyMode = 0
	TransferColorkeyPass   TransferColorKeyMode = 1
	TransferColorkeyReject TransferColorKeyMode = 2
)

const (
	TransferLinear   TransferType = 0
	TransferTiled    TransferType = 0x400000
	TransferSwizzled TransferType = 0x800000
)

const (
	PrecomputedVertexStateWordCount   PrecomputedWordCount = 7
	PrecomputedFragmentStateWordCount PrecomputedWordCount = 9
	PrecomputedDrawWordCount          PrecomputedWordCount = 11
)

const (
	VertexProgramConst   ProgramType = 0
	FragmentProgramConst ProgramType = 1
)

const (
	ParameterCategoryAttribute     ParameterCategory = 0
	ParameterCategoryUniform       ParameterCategory = 1
	ParameterCategorySampler       ParameterCategory = 2
	ParameterCategoryUniformBuffer ParameterCategory = 4
)

const (
	ParameterTypeF32       ParameterType = 0
	ParameterTypeF16       ParameterType = 1
	ParameterTypeC10       ParameterType = 2
	ParameterTypeU32       ParameterType = 3
	ParameterTypeS32       ParameterType = 4
	ParameterTypeU16       ParameterType = 5
	ParameterTypeS16       ParameterType = 6
	ParameterTypeU8        ParameterType = 7
	ParameterTypeS8        ParameterType = 8
	ParameterTypeAggregate ParameterType = 9
)

const (
	ParameterSemanticNone         ParameterSemantic = 0
	ParameterSemanticAttr         ParameterSemantic = 1
	ParameterSemanticBcol         ParameterSemantic = 2
	ParameterSemanticBinormal     ParameterSemantic = 3
	ParameterSemanticBlendindices ParameterSemantic = 4
	ParameterSemanticBlendweight  ParameterSemantic = 5
	ParameterSemanticColor        ParameterSemantic = 6
	ParameterSemanticDiffuse      ParameterSemantic = 7
	ParameterSemanticFogcoord     ParameterSemantic = 8
	ParameterSemanticNormal       ParameterSemantic = 9
	ParameterSemanticPointsize    ParameterSemantic = 10
	ParameterSemanticPosition     ParameterSemantic = 11
	ParameterSemanticSpecular     ParameterSemantic = 12
	ParameterSemanticTangent      ParameterSemantic = 13
	ParameterSemanticTexcoord     ParameterSemantic = 14
)

const (
	RenderTargetCustomMultisampleLocations RenderTargetFlags = 1
)

const (
	MaxVertexAttributes          int32 = 0x10
	MaxVertexStreams             int32 = 0x10
	MaxTextureUnits              int32 = 0x10
	MaxUniformBuffers            int32 = 14
	TileShiftx                   int32 = 5
	TileShifty                   int32 = 5
	ColorSurfaceAlignment        int32 = 4
	TextureAlignment             int32 = 0x10
	DepthstencilSurfaceAlignment int32 = 0x10
	PaletteAlignment             int32 = 0x40
)

// ErrorCode matches SceGxmErrorCode from psp2/gxm.h.
type ErrorCode uint32

// DisplayQueueCallback matches SceGxmDisplayQueueCallback from psp2/gxm.h.
type DisplayQueueCallback = unsafe.Pointer

// InitializeFlags matches SceGxmInitializeFlags from psp2/gxm.h.
type InitializeFlags uint32

// InitializeParams matches SceGxmInitializeParams from psp2/gxm.h.
type InitializeParams struct {
	Flags                        uint32
	DisplayQueueMaxPendingCount  uint32
	DisplayQueueCallback         *DisplayQueueCallback
	DisplayQueueCallbackDataSize uint32
	ParameterBufferSize          common.Size
}

// MemoryAttribFlags matches SceGxmMemoryAttribFlags from psp2/gxm.h.
type MemoryAttribFlags uint8

// AttributeFormat matches SceGxmAttributeFormat from psp2/gxm.h.
type AttributeFormat uint8

// DepthStencilFormat matches SceGxmDepthStencilFormat from psp2/gxm.h.
type DepthStencilFormat uint32

// PrimitiveType matches SceGxmPrimitiveType from psp2/gxm.h.
type PrimitiveType uint32

// EdgeEnableFlags matches SceGxmEdgeEnableFlags from psp2/gxm.h.
type EdgeEnableFlags uint16

// RegionClipMode matches SceGxmRegionClipMode from psp2/gxm.h.
type RegionClipMode uint32

// DepthFunc matches SceGxmDepthFunc from psp2/gxm.h.
type DepthFunc uint32

// StencilFunc matches SceGxmStencilFunc from psp2/gxm.h.
type StencilFunc uint32

// StencilOp matches SceGxmStencilOp from psp2/gxm.h.
type StencilOp uint8

// CullMode matches SceGxmCullMode from psp2/gxm.h.
type CullMode uint8

// PassType matches SceGxmPassType from psp2/gxm.h.
type PassType uint32

// PolygonMode matches SceGxmPolygonMode from psp2/gxm.h.
type PolygonMode uint32

// ColorSwizzle4Mode matches SceGxmColorSwizzle4Mode from psp2/gxm.h.
type ColorSwizzle4Mode uint32

// ColorSwizzle3Mode matches SceGxmColorSwizzle3Mode from psp2/gxm.h.
type ColorSwizzle3Mode uint32

// ColorSwizzle2Mode matches SceGxmColorSwizzle2Mode from psp2/gxm.h.
type ColorSwizzle2Mode uint32

// ColorSwizzle1Mode matches SceGxmColorSwizzle1Mode from psp2/gxm.h.
type ColorSwizzle1Mode uint32

// ColorBaseFormat matches SceGxmColorBaseFormat from psp2/gxm.h.
type ColorBaseFormat uint32

// ColorFormat matches SceGxmColorFormat from psp2/gxm.h.
type ColorFormat uint32

// ColorSurfaceType matches SceGxmColorSurfaceType from psp2/gxm.h.
type ColorSurfaceType uint32

// ColorSurfaceGammaMode matches SceGxmColorSurfaceGammaMode from psp2/gxm.h.
type ColorSurfaceGammaMode uint16

// ColorSurfaceDitherMode matches SceGxmColorSurfaceDitherMode from psp2/gxm.h.
type ColorSurfaceDitherMode uint8

// DepthStencilSurfaceType matches SceGxmDepthStencilSurfaceType from psp2/gxm.h.
type DepthStencilSurfaceType uint32

// OutputRegisterFormat matches SceGxmOutputRegisterFormat from psp2/gxm.h.
type OutputRegisterFormat uint8

// MultisampleMode matches SceGxmMultisampleMode from psp2/gxm.h.
type MultisampleMode uint8

// TextureSwizzle4Mode matches SceGxmTextureSwizzle4Mode from psp2/gxm.h.
type TextureSwizzle4Mode uint16

// TextureSwizzle3Mode matches SceGxmTextureSwizzle3Mode from psp2/gxm.h.
type TextureSwizzle3Mode uint16

// TextureSwizzle2Mode matches SceGxmTextureSwizzle2Mode from psp2/gxm.h.
type TextureSwizzle2Mode uint16

// TextureSwizzle2ModeAlt matches SceGxmTextureSwizzle2ModeAlt from psp2/gxm.h.
type TextureSwizzle2ModeAlt uint16

// TextureSwizzle1Mode matches SceGxmTextureSwizzle1Mode from psp2/gxm.h.
type TextureSwizzle1Mode uint16

// TextureSwizzleYUV422Mode matches SceGxmTextureSwizzleYUV422Mode from psp2/gxm.h.
type TextureSwizzleYUV422Mode uint16

// TextureSwizzleYUV420Mode matches SceGxmTextureSwizzleYUV420Mode from psp2/gxm.h.
type TextureSwizzleYUV420Mode uint16

// TextureBaseFormat matches SceGxmTextureBaseFormat from psp2/gxm.h.
type TextureBaseFormat uint32

// TextureFormat matches SceGxmTextureFormat from psp2/gxm.h.
type TextureFormat uint32

// TextureType matches SceGxmTextureType from psp2/gxm.h.
type TextureType uint32

// TextureFilter matches SceGxmTextureFilter from psp2/gxm.h.
type TextureFilter uint8

// TextureMipFilter matches SceGxmTextureMipFilter from psp2/gxm.h.
type TextureMipFilter uint16

// TextureAddrMode matches SceGxmTextureAddrMode from psp2/gxm.h.
type TextureAddrMode uint8

// TextureGammaMode matches SceGxmTextureGammaMode from psp2/gxm.h.
type TextureGammaMode uint32

// TextureNormalizeMode matches SceGxmTextureNormalizeMode from psp2/gxm.h.
type TextureNormalizeMode uint32

// IndexFormat matches SceGxmIndexFormat from psp2/gxm.h.
type IndexFormat uint32

// IndexSource matches SceGxmIndexSource from psp2/gxm.h.
type IndexSource uint8

// FragmentProgramMode matches SceGxmFragmentProgramMode from psp2/gxm.h.
type FragmentProgramMode uint32

// DepthWriteMode matches SceGxmDepthWriteMode from psp2/gxm.h.
type DepthWriteMode uint32

// LineFillLastPixelMode matches SceGxmLineFillLastPixelMode from psp2/gxm.h.
type LineFillLastPixelMode uint32

// TwoSidedMode matches SceGxmTwoSidedMode from psp2/gxm.h.
type TwoSidedMode uint16

// WClampMode matches SceGxmWClampMode from psp2/gxm.h.
type WClampMode uint16

// ViewportMode matches SceGxmViewportMode from psp2/gxm.h.
type ViewportMode uint32

// WBufferMode matches SceGxmWBufferMode from psp2/gxm.h.
type WBufferMode uint16

// DepthStencilForceLoadMode matches SceGxmDepthStencilForceLoadMode from psp2/gxm.h.
type DepthStencilForceLoadMode uint8

// DepthStencilForceStoreMode matches SceGxmDepthStencilForceStoreMode from psp2/gxm.h.
type DepthStencilForceStoreMode uint8

// SceneFlags matches SceGxmSceneFlags from psp2/gxm.h.
type SceneFlags uint8

// MidSceneFlags matches SceGxmMidSceneFlags from psp2/gxm.h.
type MidSceneFlags uint8

// ColorSurfaceScaleMode matches SceGxmColorSurfaceScaleMode from psp2/gxm.h.
type ColorSurfaceScaleMode uint8

// OutputRegisterSize matches SceGxmOutputRegisterSize from psp2/gxm.h.
type OutputRegisterSize uint8

// VisibilityTestMode matches SceGxmVisibilityTestMode from psp2/gxm.h.
type VisibilityTestMode uint16

// VisibilityTestOp matches SceGxmVisibilityTestOp from psp2/gxm.h.
type VisibilityTestOp uint32

// YuvProfile matches SceGxmYuvProfile from psp2/gxm.h.
type YuvProfile uint8

// BlendFunc matches SceGxmBlendFunc from psp2/gxm.h.
type BlendFunc uint8

// BlendFactor matches SceGxmBlendFactor from psp2/gxm.h.
type BlendFactor uint8

// ColorMask matches SceGxmColorMask from psp2/gxm.h.
type ColorMask uint8

// TransferFormat matches SceGxmTransferFormat from psp2/gxm.h.
type TransferFormat uint32

// TransferFlags matches SceGxmTransferFlags from psp2/gxm.h.
type TransferFlags uint8

// TransferColorKeyMode matches SceGxmTransferColorKeyMode from psp2/gxm.h.
type TransferColorKeyMode uint8

// TransferType matches SceGxmTransferType from psp2/gxm.h.
type TransferType uint32

// BlendInfo matches SceGxmBlendInfo from psp2/gxm.h.
type BlendInfo struct {
	ColorMask uint8
	Bits0     [3]byte // colorFunc:4, alphaFunc:4, colorSrc:4, colorDst:4
}

// RenderTarget is an opaque type matching struct SceGxmRenderTarget from psp2/gxm.h.
type RenderTarget struct{}

// SyncObject is an opaque type matching struct SceGxmSyncObject from psp2/gxm.h.
type SyncObject struct{}

// VertexAttribute matches SceGxmVertexAttribute from psp2/gxm.h.
type VertexAttribute struct {
	StreamIndex    uint16
	Offset         uint16
	Format         uint8
	ComponentCount uint8
	RegIndex       uint16
}

// VertexStream matches SceGxmVertexStream from psp2/gxm.h.
type VertexStream struct {
	Stride      uint16
	IndexSource uint16
}

// Texture matches SceGxmTexture from psp2/gxm.h.
type Texture struct {
	Anon0 [1]uint32
	Anon1 [1]uint32
	Bits0 [2]uint32 // lod_min0:2, data_addr:30, palette_addr:26, lod_min1:2
}

// CommandList matches SceGxmCommandList from psp2/gxm.h.
type CommandList struct {
	Words [8]uint32
}

// ColorSurface matches SceGxmColorSurface from psp2/gxm.h.
type ColorSurface struct {
	PbeSidebandWord    uint32
	PbeEmitWords       [6]uint32
	OutputRegisterSize uint32
	BackgroundTex      Texture
}

// DepthStencilSurface matches SceGxmDepthStencilSurface from psp2/gxm.h.
type DepthStencilSurface struct {
	ZlsControl        uint32
	DepthData         unsafe.Pointer
	StencilData       unsafe.Pointer
	BackgroundDepth   float32
	BackgroundControl uint32
}

// Notification matches SceGxmNotification from psp2/gxm.h.
type Notification struct {
	Address *uint32
	Value   uint32
}

// ValidRegion matches SceGxmValidRegion from psp2/gxm.h.
type ValidRegion struct {
	XMax uint32
	YMax uint32
}

// Context is an opaque type matching struct SceGxmContext from psp2/gxm.h.
type Context struct{}

// ContextParams matches SceGxmContextParams from psp2/gxm.h.
type ContextParams struct {
	HostMem                       unsafe.Pointer
	HostMemSize                   common.Size
	VdmRingBufferMem              unsafe.Pointer
	VdmRingBufferMemSize          common.Size
	VertexRingBufferMem           unsafe.Pointer
	VertexRingBufferMemSize       common.Size
	FragmentRingBufferMem         unsafe.Pointer
	FragmentRingBufferMemSize     common.Size
	FragmentUsseRingBufferMem     unsafe.Pointer
	FragmentUsseRingBufferMemSize common.Size
	FragmentUsseRingBufferOffset  uint32
}

// DeferredContextParams matches SceGxmDeferredContextParams from psp2/gxm.h.
type DeferredContextParams struct {
	HostMem                   unsafe.Pointer
	HostMemSize               common.Size
	VdmCallback               unsafe.Pointer
	VertexCallback            unsafe.Pointer
	FragmentCallback          unsafe.Pointer
	CallbackData              unsafe.Pointer
	VdmRingBufferMem          unsafe.Pointer
	VdmRingBufferMemSize      common.Size
	VertexRingBufferMem       unsafe.Pointer
	VertexRingBufferMemSize   common.Size
	FragmentRingBufferMem     unsafe.Pointer
	FragmentRingBufferMemSize common.Size
}

// VertexProgram is an opaque type matching struct SceGxmVertexProgram from psp2/gxm.h.
type VertexProgram struct{}

// FragmentProgram is an opaque type matching struct SceGxmFragmentProgram from psp2/gxm.h.
type FragmentProgram struct{}

// PrecomputedWordCount matches SceGxmPrecomputedWordCount from psp2/gxm.h.
type PrecomputedWordCount uint8

// PrecomputedVertexState matches SceGxmPrecomputedVertexState from psp2/gxm.h.
type PrecomputedVertexState struct {
	Data [7]uint32
}

// PrecomputedFragmentState matches SceGxmPrecomputedFragmentState from psp2/gxm.h.
type PrecomputedFragmentState struct {
	Data [9]uint32
}

// PrecomputedDraw matches SceGxmPrecomputedDraw from psp2/gxm.h.
type PrecomputedDraw struct {
	Data [11]uint32
}

// Program is an opaque type matching struct SceGxmProgram from psp2/gxm.h.
type Program struct{}

// ProgramParameter is an opaque type matching struct SceGxmProgramParameter from psp2/gxm.h.
type ProgramParameter struct{}

// ProgramType matches SceGxmProgramType from psp2/gxm.h.
type ProgramType uint8

// ParameterCategory matches SceGxmParameterCategory from psp2/gxm.h.
type ParameterCategory uint8

// ParameterType matches SceGxmParameterType from psp2/gxm.h.
type ParameterType uint8

// ParameterSemantic matches SceGxmParameterSemantic from psp2/gxm.h.
type ParameterSemantic uint8

// ShaderPatcher is an opaque type matching struct SceGxmShaderPatcher from psp2/gxm.h.
type ShaderPatcher struct{}

// RegisteredProgram is an opaque type matching struct SceGxmRegisteredProgram from psp2/gxm.h.
type RegisteredProgram struct{}

// ShaderPatcherId matches SceGxmShaderPatcherId from psp2/gxm.h.
type ShaderPatcherId = *RegisteredProgram

// ShaderPatcherHostAllocCallback matches SceGxmShaderPatcherHostAllocCallback from psp2/gxm.h.
type ShaderPatcherHostAllocCallback = unsafe.Pointer

// ShaderPatcherHostFreeCallback matches SceGxmShaderPatcherHostFreeCallback from psp2/gxm.h.
type ShaderPatcherHostFreeCallback = unsafe.Pointer

// ShaderPatcherBufferAllocCallback matches SceGxmShaderPatcherBufferAllocCallback from psp2/gxm.h.
type ShaderPatcherBufferAllocCallback = unsafe.Pointer

// ShaderPatcherBufferFreeCallback matches SceGxmShaderPatcherBufferFreeCallback from psp2/gxm.h.
type ShaderPatcherBufferFreeCallback = unsafe.Pointer

// ShaderPatcherUsseAllocCallback matches SceGxmShaderPatcherUsseAllocCallback from psp2/gxm.h.
type ShaderPatcherUsseAllocCallback = unsafe.Pointer

// ShaderPatcherUsseFreeCallback matches SceGxmShaderPatcherUsseFreeCallback from psp2/gxm.h.
type ShaderPatcherUsseFreeCallback = unsafe.Pointer

// ShaderPatcherParams matches SceGxmShaderPatcherParams from psp2/gxm.h.
type ShaderPatcherParams struct {
	UserData                  unsafe.Pointer
	HostAllocCallback         *ShaderPatcherHostAllocCallback
	HostFreeCallback          *ShaderPatcherHostFreeCallback
	BufferAllocCallback       *ShaderPatcherBufferAllocCallback
	BufferFreeCallback        *ShaderPatcherBufferFreeCallback
	BufferMem                 unsafe.Pointer
	BufferMemSize             common.Size
	VertexUsseAllocCallback   *ShaderPatcherUsseAllocCallback
	VertexUsseFreeCallback    *ShaderPatcherUsseFreeCallback
	VertexUsseMem             unsafe.Pointer
	VertexUsseMemSize         common.Size
	VertexUsseOffset          uint32
	FragmentUsseAllocCallback *ShaderPatcherUsseAllocCallback
	FragmentUsseFreeCallback  *ShaderPatcherUsseFreeCallback
	FragmentUsseMem           unsafe.Pointer
	FragmentUsseMemSize       common.Size
	FragmentUsseOffset        uint32
}

// RenderTargetFlags matches SceGxmRenderTargetFlags from psp2/gxm.h.
type RenderTargetFlags uint8

// RenderTargetParams matches SceGxmRenderTargetParams from psp2/gxm.h.
type RenderTargetParams struct {
	Flags                uint32
	Width                uint16
	Height               uint16
	ScenesPerFrame       uint16
	MultisampleMode      uint16
	MultisampleLocations uint32
	DriverMemBlock       common.UID
}

//go:linkname sceGxmInitialize sceGxmInitialize
func sceGxmInitialize(params *InitializeParams) int32

func Initialize(params *InitializeParams) int32 { return sceGxmInitialize(params) }

//go:linkname sceGxmVshInitialize sceGxmVshInitialize
func sceGxmVshInitialize(params *InitializeParams) int32

func VshInitialize(params *InitializeParams) int32 { return sceGxmVshInitialize(params) }

//go:linkname sceGxmTerminate sceGxmTerminate
func sceGxmTerminate() int32

func Terminate() int32 { return sceGxmTerminate() }

//go:linkname sceGxmGetNotificationRegion sceGxmGetNotificationRegion
func sceGxmGetNotificationRegion() *uint32

func GetNotificationRegion() *uint32 { return sceGxmGetNotificationRegion() }

//go:linkname sceGxmNotificationWait sceGxmNotificationWait
func sceGxmNotificationWait(notification *Notification) int32

func NotificationWait(notification *Notification) int32 { return sceGxmNotificationWait(notification) }

//go:linkname sceGxmMapMemory sceGxmMapMemory
func sceGxmMapMemory(base unsafe.Pointer, size common.Size, attr MemoryAttribFlags) int32

func MapMemory(base unsafe.Pointer, size common.Size, attr MemoryAttribFlags) int32 {
	return sceGxmMapMemory(base, size, attr)
}

//go:linkname sceGxmUnmapMemory sceGxmUnmapMemory
func sceGxmUnmapMemory(base unsafe.Pointer) int32

func UnmapMemory(base unsafe.Pointer) int32 { return sceGxmUnmapMemory(base) }

//go:linkname sceGxmMapVertexUsseMemory sceGxmMapVertexUsseMemory
func sceGxmMapVertexUsseMemory(base unsafe.Pointer, size common.Size, offset *uint32) int32

func MapVertexUsseMemory(base unsafe.Pointer, size common.Size, offset *uint32) int32 {
	return sceGxmMapVertexUsseMemory(base, size, offset)
}

//go:linkname sceGxmUnmapVertexUsseMemory sceGxmUnmapVertexUsseMemory
func sceGxmUnmapVertexUsseMemory(base unsafe.Pointer) int32

func UnmapVertexUsseMemory(base unsafe.Pointer) int32 { return sceGxmUnmapVertexUsseMemory(base) }

//go:linkname sceGxmMapFragmentUsseMemory sceGxmMapFragmentUsseMemory
func sceGxmMapFragmentUsseMemory(base unsafe.Pointer, size common.Size, offset *uint32) int32

func MapFragmentUsseMemory(base unsafe.Pointer, size common.Size, offset *uint32) int32 {
	return sceGxmMapFragmentUsseMemory(base, size, offset)
}

//go:linkname sceGxmUnmapFragmentUsseMemory sceGxmUnmapFragmentUsseMemory
func sceGxmUnmapFragmentUsseMemory(base unsafe.Pointer) int32

func UnmapFragmentUsseMemory(base unsafe.Pointer) int32 { return sceGxmUnmapFragmentUsseMemory(base) }

//go:linkname sceGxmDisplayQueueAddEntry sceGxmDisplayQueueAddEntry
func sceGxmDisplayQueueAddEntry(oldBuffer *SyncObject, newBuffer *SyncObject, callbackData unsafe.Pointer) int32

func DisplayQueueAddEntry(oldBuffer *SyncObject, newBuffer *SyncObject, callbackData unsafe.Pointer) int32 {
	return sceGxmDisplayQueueAddEntry(oldBuffer, newBuffer, callbackData)
}

//go:linkname sceGxmDisplayQueueFinish sceGxmDisplayQueueFinish
func sceGxmDisplayQueueFinish() int32

func DisplayQueueFinish() int32 { return sceGxmDisplayQueueFinish() }

//go:linkname sceGxmSyncObjectCreate sceGxmSyncObjectCreate
func sceGxmSyncObjectCreate(syncObject **SyncObject) int32

func SyncObjectCreate(syncObject **SyncObject) int32 { return sceGxmSyncObjectCreate(syncObject) }

//go:linkname sceGxmSyncObjectDestroy sceGxmSyncObjectDestroy
func sceGxmSyncObjectDestroy(syncObject *SyncObject) int32

func SyncObjectDestroy(syncObject *SyncObject) int32 { return sceGxmSyncObjectDestroy(syncObject) }

//go:linkname sceGxmCreateContext sceGxmCreateContext
func sceGxmCreateContext(params *ContextParams, context **Context) int32

func CreateContext(params *ContextParams, context **Context) int32 {
	return sceGxmCreateContext(params, context)
}

//go:linkname sceGxmDestroyContext sceGxmDestroyContext
func sceGxmDestroyContext(context *Context) int32

func DestroyContext(context *Context) int32 { return sceGxmDestroyContext(context) }

//go:linkname sceGxmCreateDeferredContext sceGxmCreateDeferredContext
func sceGxmCreateDeferredContext(params *DeferredContextParams, context **Context) int32

func CreateDeferredContext(params *DeferredContextParams, context **Context) int32 {
	return sceGxmCreateDeferredContext(params, context)
}

//go:linkname sceGxmDestroyDeferredContext sceGxmDestroyDeferredContext
func sceGxmDestroyDeferredContext(context *Context) int32

func DestroyDeferredContext(context *Context) int32 { return sceGxmDestroyDeferredContext(context) }

//go:linkname sceGxmSetDeferredContextVdmBuffer sceGxmSetDeferredContextVdmBuffer
func sceGxmSetDeferredContextVdmBuffer(context *Context, mem unsafe.Pointer, size uint32) int32

func SetDeferredContextVdmBuffer(context *Context, mem unsafe.Pointer, size uint32) int32 {
	return sceGxmSetDeferredContextVdmBuffer(context, mem, size)
}

//go:linkname sceGxmSetDeferredContextVertexBuffer sceGxmSetDeferredContextVertexBuffer
func sceGxmSetDeferredContextVertexBuffer(context *Context, mem unsafe.Pointer, size uint32) int32

func SetDeferredContextVertexBuffer(context *Context, mem unsafe.Pointer, size uint32) int32 {
	return sceGxmSetDeferredContextVertexBuffer(context, mem, size)
}

//go:linkname sceGxmSetDeferredContextFragmentBuffer sceGxmSetDeferredContextFragmentBuffer
func sceGxmSetDeferredContextFragmentBuffer(context *Context, mem unsafe.Pointer, size uint32) int32

func SetDeferredContextFragmentBuffer(context *Context, mem unsafe.Pointer, size uint32) int32 {
	return sceGxmSetDeferredContextFragmentBuffer(context, mem, size)
}

//go:linkname sceGxmGetDeferredContextVdmBuffer sceGxmGetDeferredContextVdmBuffer
func sceGxmGetDeferredContextVdmBuffer(context *Context, mem *unsafe.Pointer) int32

func GetDeferredContextVdmBuffer(context *Context, mem *unsafe.Pointer) int32 {
	return sceGxmGetDeferredContextVdmBuffer(context, mem)
}

//go:linkname sceGxmGetDeferredContextVertexBuffer sceGxmGetDeferredContextVertexBuffer
func sceGxmGetDeferredContextVertexBuffer(context *Context, mem *unsafe.Pointer) int32

func GetDeferredContextVertexBuffer(context *Context, mem *unsafe.Pointer) int32 {
	return sceGxmGetDeferredContextVertexBuffer(context, mem)
}

//go:linkname sceGxmGetDeferredContextFragmentBuffer sceGxmGetDeferredContextFragmentBuffer
func sceGxmGetDeferredContextFragmentBuffer(context *Context, mem *unsafe.Pointer) int32

func GetDeferredContextFragmentBuffer(context *Context, mem *unsafe.Pointer) int32 {
	return sceGxmGetDeferredContextFragmentBuffer(context, mem)
}

//go:linkname sceGxmSetValidationEnable sceGxmSetValidationEnable
func sceGxmSetValidationEnable(context *Context, enable int32)

func SetValidationEnable(context *Context, enable int32) { sceGxmSetValidationEnable(context, enable) }

//go:linkname sceGxmSetVertexProgram sceGxmSetVertexProgram
func sceGxmSetVertexProgram(context *Context, vertexProgram *VertexProgram)

func SetVertexProgram(context *Context, vertexProgram *VertexProgram) {
	sceGxmSetVertexProgram(context, vertexProgram)
}

//go:linkname sceGxmSetFragmentProgram sceGxmSetFragmentProgram
func sceGxmSetFragmentProgram(context *Context, fragmentProgram *FragmentProgram)

func SetFragmentProgram(context *Context, fragmentProgram *FragmentProgram) {
	sceGxmSetFragmentProgram(context, fragmentProgram)
}

//go:linkname sceGxmReserveVertexDefaultUniformBuffer sceGxmReserveVertexDefaultUniformBuffer
func sceGxmReserveVertexDefaultUniformBuffer(context *Context, uniformBuffer *unsafe.Pointer) int32

func ReserveVertexDefaultUniformBuffer(context *Context, uniformBuffer *unsafe.Pointer) int32 {
	return sceGxmReserveVertexDefaultUniformBuffer(context, uniformBuffer)
}

//go:linkname sceGxmReserveFragmentDefaultUniformBuffer sceGxmReserveFragmentDefaultUniformBuffer
func sceGxmReserveFragmentDefaultUniformBuffer(context *Context, uniformBuffer *unsafe.Pointer) int32

func ReserveFragmentDefaultUniformBuffer(context *Context, uniformBuffer *unsafe.Pointer) int32 {
	return sceGxmReserveFragmentDefaultUniformBuffer(context, uniformBuffer)
}

//go:linkname sceGxmSetVertexDefaultUniformBuffer sceGxmSetVertexDefaultUniformBuffer
func sceGxmSetVertexDefaultUniformBuffer(context *Context, uniformBuffer unsafe.Pointer) int32

func SetVertexDefaultUniformBuffer(context *Context, uniformBuffer unsafe.Pointer) int32 {
	return sceGxmSetVertexDefaultUniformBuffer(context, uniformBuffer)
}

//go:linkname sceGxmSetFragmentDefaultUniformBuffer sceGxmSetFragmentDefaultUniformBuffer
func sceGxmSetFragmentDefaultUniformBuffer(context *Context, uniformBuffer unsafe.Pointer) int32

func SetFragmentDefaultUniformBuffer(context *Context, uniformBuffer unsafe.Pointer) int32 {
	return sceGxmSetFragmentDefaultUniformBuffer(context, uniformBuffer)
}

//go:linkname sceGxmSetVertexStream sceGxmSetVertexStream
func sceGxmSetVertexStream(context *Context, streamIndex uint32, streamData unsafe.Pointer) int32

func SetVertexStream(context *Context, streamIndex uint32, streamData unsafe.Pointer) int32 {
	return sceGxmSetVertexStream(context, streamIndex, streamData)
}

//go:linkname sceGxmSetVertexTexture sceGxmSetVertexTexture
func sceGxmSetVertexTexture(context *Context, textureIndex uint32, texture *Texture) int32

func SetVertexTexture(context *Context, textureIndex uint32, texture *Texture) int32 {
	return sceGxmSetVertexTexture(context, textureIndex, texture)
}

//go:linkname sceGxmSetFragmentTexture sceGxmSetFragmentTexture
func sceGxmSetFragmentTexture(context *Context, textureIndex uint32, texture *Texture) int32

func SetFragmentTexture(context *Context, textureIndex uint32, texture *Texture) int32 {
	return sceGxmSetFragmentTexture(context, textureIndex, texture)
}

//go:linkname sceGxmSetVertexUniformBuffer sceGxmSetVertexUniformBuffer
func sceGxmSetVertexUniformBuffer(context *Context, bufferIndex uint32, bufferData unsafe.Pointer) int32

func SetVertexUniformBuffer(context *Context, bufferIndex uint32, bufferData unsafe.Pointer) int32 {
	return sceGxmSetVertexUniformBuffer(context, bufferIndex, bufferData)
}

//go:linkname sceGxmSetFragmentUniformBuffer sceGxmSetFragmentUniformBuffer
func sceGxmSetFragmentUniformBuffer(context *Context, bufferIndex uint32, bufferData unsafe.Pointer) int32

func SetFragmentUniformBuffer(context *Context, bufferIndex uint32, bufferData unsafe.Pointer) int32 {
	return sceGxmSetFragmentUniformBuffer(context, bufferIndex, bufferData)
}

//go:linkname sceGxmSetPrecomputedFragmentState sceGxmSetPrecomputedFragmentState
func sceGxmSetPrecomputedFragmentState(context *Context, precomputedState *PrecomputedFragmentState)

func SetPrecomputedFragmentState(context *Context, precomputedState *PrecomputedFragmentState) {
	sceGxmSetPrecomputedFragmentState(context, precomputedState)
}

//go:linkname sceGxmSetPrecomputedVertexState sceGxmSetPrecomputedVertexState
func sceGxmSetPrecomputedVertexState(context *Context, precomputedState *PrecomputedVertexState)

func SetPrecomputedVertexState(context *Context, precomputedState *PrecomputedVertexState) {
	sceGxmSetPrecomputedVertexState(context, precomputedState)
}

//go:linkname sceGxmDrawPrecomputed sceGxmDrawPrecomputed
func sceGxmDrawPrecomputed(context *Context, precomputedDraw *PrecomputedDraw) int32

func DrawPrecomputed(context *Context, precomputedDraw *PrecomputedDraw) int32 {
	return sceGxmDrawPrecomputed(context, precomputedDraw)
}

//go:linkname sceGxmDraw sceGxmDraw
func sceGxmDraw(context *Context, primType PrimitiveType, indexType IndexFormat, indexData unsafe.Pointer, indexCount uint32) int32

func Draw(context *Context, primType PrimitiveType, indexType IndexFormat, indexData unsafe.Pointer, indexCount uint32) int32 {
	return sceGxmDraw(context, primType, indexType, indexData, indexCount)
}

//go:linkname sceGxmDrawInstanced sceGxmDrawInstanced
func sceGxmDrawInstanced(context *Context, primType PrimitiveType, indexType IndexFormat, indexData unsafe.Pointer, indexCount uint32, indexWrap uint32) int32

func DrawInstanced(context *Context, primType PrimitiveType, indexType IndexFormat, indexData unsafe.Pointer, indexCount uint32, indexWrap uint32) int32 {
	return sceGxmDrawInstanced(context, primType, indexType, indexData, indexCount, indexWrap)
}

//go:linkname sceGxmSetVisibilityBuffer sceGxmSetVisibilityBuffer
func sceGxmSetVisibilityBuffer(context *Context, bufferBase unsafe.Pointer, stridePerCore uint32) int32

func SetVisibilityBuffer(context *Context, bufferBase unsafe.Pointer, stridePerCore uint32) int32 {
	return sceGxmSetVisibilityBuffer(context, bufferBase, stridePerCore)
}

//go:linkname sceGxmBeginScene sceGxmBeginScene
func sceGxmBeginScene(context *Context, flags uint32, renderTarget *RenderTarget, validRegion *ValidRegion, vertexSyncObject *SyncObject, fragmentSyncObject *SyncObject, colorSurface *ColorSurface, depthStencil *DepthStencilSurface) int32

func BeginScene(context *Context, flags uint32, renderTarget *RenderTarget, validRegion *ValidRegion, vertexSyncObject *SyncObject, fragmentSyncObject *SyncObject, colorSurface *ColorSurface, depthStencil *DepthStencilSurface) int32 {
	return sceGxmBeginScene(context, flags, renderTarget, validRegion, vertexSyncObject, fragmentSyncObject, colorSurface, depthStencil)
}

//go:linkname sceGxmMidSceneFlush sceGxmMidSceneFlush
func sceGxmMidSceneFlush(context *Context, flags uint32, vertexSyncObject *SyncObject, vertexNotification *Notification) int32

func MidSceneFlush(context *Context, flags uint32, vertexSyncObject *SyncObject, vertexNotification *Notification) int32 {
	return sceGxmMidSceneFlush(context, flags, vertexSyncObject, vertexNotification)
}

//go:linkname sceGxmEndScene sceGxmEndScene
func sceGxmEndScene(context *Context, vertexNotification *Notification, fragmentNotification *Notification) int32

func EndScene(context *Context, vertexNotification *Notification, fragmentNotification *Notification) int32 {
	return sceGxmEndScene(context, vertexNotification, fragmentNotification)
}

//go:linkname sceGxmBeginCommandList sceGxmBeginCommandList
func sceGxmBeginCommandList(context *Context) int32

func BeginCommandList(context *Context) int32 { return sceGxmBeginCommandList(context) }

//go:linkname sceGxmExecuteCommandList sceGxmExecuteCommandList
func sceGxmExecuteCommandList(context *Context, list *CommandList) int32

func ExecuteCommandList(context *Context, list *CommandList) int32 {
	return sceGxmExecuteCommandList(context, list)
}

//go:linkname sceGxmEndCommandList sceGxmEndCommandList
func sceGxmEndCommandList(context *Context, list *CommandList) int32

func EndCommandList(context *Context, list *CommandList) int32 {
	return sceGxmEndCommandList(context, list)
}

//go:linkname sceGxmSetFrontDepthFunc sceGxmSetFrontDepthFunc
func sceGxmSetFrontDepthFunc(context *Context, depthFunc DepthFunc)

func SetFrontDepthFunc(context *Context, depthFunc DepthFunc) {
	sceGxmSetFrontDepthFunc(context, depthFunc)
}

//go:linkname sceGxmSetBackDepthFunc sceGxmSetBackDepthFunc
func sceGxmSetBackDepthFunc(context *Context, depthFunc DepthFunc)

func SetBackDepthFunc(context *Context, depthFunc DepthFunc) {
	sceGxmSetBackDepthFunc(context, depthFunc)
}

//go:linkname sceGxmSetFrontFragmentProgramEnable sceGxmSetFrontFragmentProgramEnable
func sceGxmSetFrontFragmentProgramEnable(context *Context, enable FragmentProgramMode)

func SetFrontFragmentProgramEnable(context *Context, enable FragmentProgramMode) {
	sceGxmSetFrontFragmentProgramEnable(context, enable)
}

//go:linkname sceGxmSetBackFragmentProgramEnable sceGxmSetBackFragmentProgramEnable
func sceGxmSetBackFragmentProgramEnable(context *Context, enable FragmentProgramMode)

func SetBackFragmentProgramEnable(context *Context, enable FragmentProgramMode) {
	sceGxmSetBackFragmentProgramEnable(context, enable)
}

//go:linkname sceGxmSetFrontDepthWriteEnable sceGxmSetFrontDepthWriteEnable
func sceGxmSetFrontDepthWriteEnable(context *Context, enable DepthWriteMode)

func SetFrontDepthWriteEnable(context *Context, enable DepthWriteMode) {
	sceGxmSetFrontDepthWriteEnable(context, enable)
}

//go:linkname sceGxmSetBackDepthWriteEnable sceGxmSetBackDepthWriteEnable
func sceGxmSetBackDepthWriteEnable(context *Context, enable DepthWriteMode)

func SetBackDepthWriteEnable(context *Context, enable DepthWriteMode) {
	sceGxmSetBackDepthWriteEnable(context, enable)
}

//go:linkname sceGxmSetFrontLineFillLastPixelEnable sceGxmSetFrontLineFillLastPixelEnable
func sceGxmSetFrontLineFillLastPixelEnable(context *Context, enable LineFillLastPixelMode)

func SetFrontLineFillLastPixelEnable(context *Context, enable LineFillLastPixelMode) {
	sceGxmSetFrontLineFillLastPixelEnable(context, enable)
}

//go:linkname sceGxmSetBackLineFillLastPixelEnable sceGxmSetBackLineFillLastPixelEnable
func sceGxmSetBackLineFillLastPixelEnable(context *Context, enable LineFillLastPixelMode)

func SetBackLineFillLastPixelEnable(context *Context, enable LineFillLastPixelMode) {
	sceGxmSetBackLineFillLastPixelEnable(context, enable)
}

//go:linkname sceGxmSetFrontStencilRef sceGxmSetFrontStencilRef
func sceGxmSetFrontStencilRef(context *Context, sref uint32)

func SetFrontStencilRef(context *Context, sref uint32) { sceGxmSetFrontStencilRef(context, sref) }

//go:linkname sceGxmSetBackStencilRef sceGxmSetBackStencilRef
func sceGxmSetBackStencilRef(context *Context, sref uint32)

func SetBackStencilRef(context *Context, sref uint32) { sceGxmSetBackStencilRef(context, sref) }

//go:linkname sceGxmSetFrontPointLineWidth sceGxmSetFrontPointLineWidth
func sceGxmSetFrontPointLineWidth(context *Context, width uint32)

func SetFrontPointLineWidth(context *Context, width uint32) {
	sceGxmSetFrontPointLineWidth(context, width)
}

//go:linkname sceGxmSetBackPointLineWidth sceGxmSetBackPointLineWidth
func sceGxmSetBackPointLineWidth(context *Context, width uint32)

func SetBackPointLineWidth(context *Context, width uint32) {
	sceGxmSetBackPointLineWidth(context, width)
}

//go:linkname sceGxmSetFrontPolygonMode sceGxmSetFrontPolygonMode
func sceGxmSetFrontPolygonMode(context *Context, mode PolygonMode)

func SetFrontPolygonMode(context *Context, mode PolygonMode) {
	sceGxmSetFrontPolygonMode(context, mode)
}

//go:linkname sceGxmSetBackPolygonMode sceGxmSetBackPolygonMode
func sceGxmSetBackPolygonMode(context *Context, mode PolygonMode)

func SetBackPolygonMode(context *Context, mode PolygonMode) { sceGxmSetBackPolygonMode(context, mode) }

//go:linkname sceGxmSetFrontStencilFunc sceGxmSetFrontStencilFunc
func sceGxmSetFrontStencilFunc(context *Context, func_ StencilFunc, stencilFail StencilOp, depthFail StencilOp, depthPass StencilOp, compareMask uint8, writeMask uint8)

func SetFrontStencilFunc(context *Context, func_ StencilFunc, stencilFail StencilOp, depthFail StencilOp, depthPass StencilOp, compareMask uint8, writeMask uint8) {
	sceGxmSetFrontStencilFunc(context, func_, stencilFail, depthFail, depthPass, compareMask, writeMask)
}

//go:linkname sceGxmSetBackStencilFunc sceGxmSetBackStencilFunc
func sceGxmSetBackStencilFunc(context *Context, func_ StencilFunc, stencilFail StencilOp, depthFail StencilOp, depthPass StencilOp, compareMask uint8, writeMask uint8)

func SetBackStencilFunc(context *Context, func_ StencilFunc, stencilFail StencilOp, depthFail StencilOp, depthPass StencilOp, compareMask uint8, writeMask uint8) {
	sceGxmSetBackStencilFunc(context, func_, stencilFail, depthFail, depthPass, compareMask, writeMask)
}

//go:linkname sceGxmSetFrontDepthBias sceGxmSetFrontDepthBias
func sceGxmSetFrontDepthBias(context *Context, factor int32, units int32)

func SetFrontDepthBias(context *Context, factor int32, units int32) {
	sceGxmSetFrontDepthBias(context, factor, units)
}

//go:linkname sceGxmSetBackDepthBias sceGxmSetBackDepthBias
func sceGxmSetBackDepthBias(context *Context, factor int32, units int32)

func SetBackDepthBias(context *Context, factor int32, units int32) {
	sceGxmSetBackDepthBias(context, factor, units)
}

//go:linkname sceGxmSetTwoSidedEnable sceGxmSetTwoSidedEnable
func sceGxmSetTwoSidedEnable(context *Context, enable TwoSidedMode)

func SetTwoSidedEnable(context *Context, enable TwoSidedMode) {
	sceGxmSetTwoSidedEnable(context, enable)
}

//go:linkname sceGxmSetViewport sceGxmSetViewport
func sceGxmSetViewport(context *Context, xOffset float32, xScale float32, yOffset float32, yScale float32, zOffset float32, zScale float32)

func SetViewport(context *Context, xOffset float32, xScale float32, yOffset float32, yScale float32, zOffset float32, zScale float32) {
	sceGxmSetViewport(context, xOffset, xScale, yOffset, yScale, zOffset, zScale)
}

//go:linkname sceGxmSetWClampValue sceGxmSetWClampValue
func sceGxmSetWClampValue(context *Context, clampValue float32)

func SetWClampValue(context *Context, clampValue float32) { sceGxmSetWClampValue(context, clampValue) }

//go:linkname sceGxmSetWClampEnable sceGxmSetWClampEnable
func sceGxmSetWClampEnable(context *Context, enable WClampMode)

func SetWClampEnable(context *Context, enable WClampMode) { sceGxmSetWClampEnable(context, enable) }

//go:linkname sceGxmSetRegionClip sceGxmSetRegionClip
func sceGxmSetRegionClip(context *Context, mode RegionClipMode, xMin uint32, yMin uint32, xMax uint32, yMax uint32)

func SetRegionClip(context *Context, mode RegionClipMode, xMin uint32, yMin uint32, xMax uint32, yMax uint32) {
	sceGxmSetRegionClip(context, mode, xMin, yMin, xMax, yMax)
}

//go:linkname sceGxmSetDefaultRegionClipAndViewport sceGxmSetDefaultRegionClipAndViewport
func sceGxmSetDefaultRegionClipAndViewport(context *Context, xMax uint32, yMax uint32)

func SetDefaultRegionClipAndViewport(context *Context, xMax uint32, yMax uint32) {
	sceGxmSetDefaultRegionClipAndViewport(context, xMax, yMax)
}

//go:linkname sceGxmSetCullMode sceGxmSetCullMode
func sceGxmSetCullMode(context *Context, mode CullMode)

func SetCullMode(context *Context, mode CullMode) { sceGxmSetCullMode(context, mode) }

//go:linkname sceGxmSetViewportEnable sceGxmSetViewportEnable
func sceGxmSetViewportEnable(context *Context, enable ViewportMode)

func SetViewportEnable(context *Context, enable ViewportMode) {
	sceGxmSetViewportEnable(context, enable)
}

//go:linkname sceGxmSetWBufferEnable sceGxmSetWBufferEnable
func sceGxmSetWBufferEnable(context *Context, enable WBufferMode)

func SetWBufferEnable(context *Context, enable WBufferMode) { sceGxmSetWBufferEnable(context, enable) }

//go:linkname sceGxmSetFrontVisibilityTestIndex sceGxmSetFrontVisibilityTestIndex
func sceGxmSetFrontVisibilityTestIndex(context *Context, index uint32)

func SetFrontVisibilityTestIndex(context *Context, index uint32) {
	sceGxmSetFrontVisibilityTestIndex(context, index)
}

//go:linkname sceGxmSetBackVisibilityTestIndex sceGxmSetBackVisibilityTestIndex
func sceGxmSetBackVisibilityTestIndex(context *Context, index uint32)

func SetBackVisibilityTestIndex(context *Context, index uint32) {
	sceGxmSetBackVisibilityTestIndex(context, index)
}

//go:linkname sceGxmSetFrontVisibilityTestOp sceGxmSetFrontVisibilityTestOp
func sceGxmSetFrontVisibilityTestOp(context *Context, op VisibilityTestOp)

func SetFrontVisibilityTestOp(context *Context, op VisibilityTestOp) {
	sceGxmSetFrontVisibilityTestOp(context, op)
}

//go:linkname sceGxmSetBackVisibilityTestOp sceGxmSetBackVisibilityTestOp
func sceGxmSetBackVisibilityTestOp(context *Context, op VisibilityTestOp)

func SetBackVisibilityTestOp(context *Context, op VisibilityTestOp) {
	sceGxmSetBackVisibilityTestOp(context, op)
}

//go:linkname sceGxmSetFrontVisibilityTestEnable sceGxmSetFrontVisibilityTestEnable
func sceGxmSetFrontVisibilityTestEnable(context *Context, enable VisibilityTestMode)

func SetFrontVisibilityTestEnable(context *Context, enable VisibilityTestMode) {
	sceGxmSetFrontVisibilityTestEnable(context, enable)
}

//go:linkname sceGxmSetBackVisibilityTestEnable sceGxmSetBackVisibilityTestEnable
func sceGxmSetBackVisibilityTestEnable(context *Context, enable VisibilityTestMode)

func SetBackVisibilityTestEnable(context *Context, enable VisibilityTestMode) {
	sceGxmSetBackVisibilityTestEnable(context, enable)
}

//go:linkname sceGxmSetYuvProfile sceGxmSetYuvProfile
func sceGxmSetYuvProfile(context *Context, index uint32, profile YuvProfile) int32

func SetYuvProfile(context *Context, index uint32, profile YuvProfile) int32 {
	return sceGxmSetYuvProfile(context, index, profile)
}

//go:linkname sceGxmFinish sceGxmFinish
func sceGxmFinish(context *Context)

func Finish(context *Context) { sceGxmFinish(context) }

//go:linkname sceGxmPushUserMarker sceGxmPushUserMarker
func sceGxmPushUserMarker(context *Context, tag *byte) int32

func PushUserMarker(context *Context, tag *byte) int32 { return sceGxmPushUserMarker(context, tag) }

//go:linkname sceGxmPopUserMarker sceGxmPopUserMarker
func sceGxmPopUserMarker(context *Context) int32

func PopUserMarker(context *Context) int32 { return sceGxmPopUserMarker(context) }

//go:linkname sceGxmSetUserMarker sceGxmSetUserMarker
func sceGxmSetUserMarker(context *Context, tag *byte) int32

func SetUserMarker(context *Context, tag *byte) int32 { return sceGxmSetUserMarker(context, tag) }

//go:linkname sceGxmPadHeartbeat sceGxmPadHeartbeat
func sceGxmPadHeartbeat(displaySurface *ColorSurface, displaySyncObject *SyncObject) int32

func PadHeartbeat(displaySurface *ColorSurface, displaySyncObject *SyncObject) int32 {
	return sceGxmPadHeartbeat(displaySurface, displaySyncObject)
}

//go:linkname sceGxmPadTriggerGpuPaTrace sceGxmPadTriggerGpuPaTrace
func sceGxmPadTriggerGpuPaTrace() int32

func PadTriggerGpuPaTrace() int32 { return sceGxmPadTriggerGpuPaTrace() }

//go:linkname sceGxmColorSurfaceInit sceGxmColorSurfaceInit
func sceGxmColorSurfaceInit(surface *ColorSurface, colorFormat ColorFormat, surfaceType ColorSurfaceType, scaleMode ColorSurfaceScaleMode, outputRegisterSize OutputRegisterSize, width uint32, height uint32, strideInPixels uint32, data unsafe.Pointer) int32

func ColorSurfaceInit(surface *ColorSurface, colorFormat ColorFormat, surfaceType ColorSurfaceType, scaleMode ColorSurfaceScaleMode, outputRegisterSize OutputRegisterSize, width uint32, height uint32, strideInPixels uint32, data unsafe.Pointer) int32 {
	return sceGxmColorSurfaceInit(surface, colorFormat, surfaceType, scaleMode, outputRegisterSize, width, height, strideInPixels, data)
}

//go:linkname sceGxmColorSurfaceInitDisabled sceGxmColorSurfaceInitDisabled
func sceGxmColorSurfaceInitDisabled(surface *ColorSurface) int32

func ColorSurfaceInitDisabled(surface *ColorSurface) int32 {
	return sceGxmColorSurfaceInitDisabled(surface)
}

//go:linkname sceGxmColorSurfaceIsEnabled sceGxmColorSurfaceIsEnabled
func sceGxmColorSurfaceIsEnabled(surface *ColorSurface) int32

func ColorSurfaceIsEnabled(surface *ColorSurface) int32 { return sceGxmColorSurfaceIsEnabled(surface) }

//go:linkname sceGxmColorSurfaceGetClip sceGxmColorSurfaceGetClip
func sceGxmColorSurfaceGetClip(surface *ColorSurface, xMin *uint32, yMin *uint32, xMax *uint32, yMax *uint32)

func ColorSurfaceGetClip(surface *ColorSurface, xMin *uint32, yMin *uint32, xMax *uint32, yMax *uint32) {
	sceGxmColorSurfaceGetClip(surface, xMin, yMin, xMax, yMax)
}

//go:linkname sceGxmColorSurfaceSetClip sceGxmColorSurfaceSetClip
func sceGxmColorSurfaceSetClip(surface *ColorSurface, xMin uint32, yMin uint32, xMax uint32, yMax uint32)

func ColorSurfaceSetClip(surface *ColorSurface, xMin uint32, yMin uint32, xMax uint32, yMax uint32) {
	sceGxmColorSurfaceSetClip(surface, xMin, yMin, xMax, yMax)
}

//go:linkname sceGxmColorSurfaceGetScaleMode sceGxmColorSurfaceGetScaleMode
func sceGxmColorSurfaceGetScaleMode(surface *ColorSurface) ColorSurfaceScaleMode

func ColorSurfaceGetScaleMode(surface *ColorSurface) ColorSurfaceScaleMode {
	return sceGxmColorSurfaceGetScaleMode(surface)
}

//go:linkname sceGxmColorSurfaceSetScaleMode sceGxmColorSurfaceSetScaleMode
func sceGxmColorSurfaceSetScaleMode(surface *ColorSurface, scaleMode ColorSurfaceScaleMode)

func ColorSurfaceSetScaleMode(surface *ColorSurface, scaleMode ColorSurfaceScaleMode) {
	sceGxmColorSurfaceSetScaleMode(surface, scaleMode)
}

//go:linkname sceGxmColorSurfaceGetData sceGxmColorSurfaceGetData
func sceGxmColorSurfaceGetData(surface *ColorSurface) unsafe.Pointer

func ColorSurfaceGetData(surface *ColorSurface) unsafe.Pointer {
	return sceGxmColorSurfaceGetData(surface)
}

//go:linkname sceGxmColorSurfaceSetData sceGxmColorSurfaceSetData
func sceGxmColorSurfaceSetData(surface *ColorSurface, data unsafe.Pointer) int32

func ColorSurfaceSetData(surface *ColorSurface, data unsafe.Pointer) int32 {
	return sceGxmColorSurfaceSetData(surface, data)
}

//go:linkname sceGxmColorSurfaceGetFormat sceGxmColorSurfaceGetFormat
func sceGxmColorSurfaceGetFormat(surface *ColorSurface) ColorFormat

func ColorSurfaceGetFormat(surface *ColorSurface) ColorFormat {
	return sceGxmColorSurfaceGetFormat(surface)
}

//go:linkname sceGxmColorSurfaceSetFormat sceGxmColorSurfaceSetFormat
func sceGxmColorSurfaceSetFormat(surface *ColorSurface, format ColorFormat) int32

func ColorSurfaceSetFormat(surface *ColorSurface, format ColorFormat) int32 {
	return sceGxmColorSurfaceSetFormat(surface, format)
}

//go:linkname sceGxmColorSurfaceGetType sceGxmColorSurfaceGetType
func sceGxmColorSurfaceGetType(surface *ColorSurface) ColorSurfaceType

func ColorSurfaceGetType(surface *ColorSurface) ColorSurfaceType {
	return sceGxmColorSurfaceGetType(surface)
}

//go:linkname sceGxmColorSurfaceGetStrideInPixels sceGxmColorSurfaceGetStrideInPixels
func sceGxmColorSurfaceGetStrideInPixels(surface *ColorSurface) uint32

func ColorSurfaceGetStrideInPixels(surface *ColorSurface) uint32 {
	return sceGxmColorSurfaceGetStrideInPixels(surface)
}

//go:linkname sceGxmDepthStencilSurfaceInit sceGxmDepthStencilSurfaceInit
func sceGxmDepthStencilSurfaceInit(surface *DepthStencilSurface, depthStencilFormat DepthStencilFormat, surfaceType DepthStencilSurfaceType, strideInSamples uint32, depthData unsafe.Pointer, stencilData unsafe.Pointer) int32

func DepthStencilSurfaceInit(surface *DepthStencilSurface, depthStencilFormat DepthStencilFormat, surfaceType DepthStencilSurfaceType, strideInSamples uint32, depthData unsafe.Pointer, stencilData unsafe.Pointer) int32 {
	return sceGxmDepthStencilSurfaceInit(surface, depthStencilFormat, surfaceType, strideInSamples, depthData, stencilData)
}

//go:linkname sceGxmDepthStencilSurfaceInitDisabled sceGxmDepthStencilSurfaceInitDisabled
func sceGxmDepthStencilSurfaceInitDisabled(surface *DepthStencilSurface) int32

func DepthStencilSurfaceInitDisabled(surface *DepthStencilSurface) int32 {
	return sceGxmDepthStencilSurfaceInitDisabled(surface)
}

//go:linkname sceGxmDepthStencilSurfaceGetBackgroundDepth sceGxmDepthStencilSurfaceGetBackgroundDepth
func sceGxmDepthStencilSurfaceGetBackgroundDepth(surface *DepthStencilSurface) float32

func DepthStencilSurfaceGetBackgroundDepth(surface *DepthStencilSurface) float32 {
	return sceGxmDepthStencilSurfaceGetBackgroundDepth(surface)
}

//go:linkname sceGxmDepthStencilSurfaceSetBackgroundDepth sceGxmDepthStencilSurfaceSetBackgroundDepth
func sceGxmDepthStencilSurfaceSetBackgroundDepth(surface *DepthStencilSurface, backgroundDepth float32)

func DepthStencilSurfaceSetBackgroundDepth(surface *DepthStencilSurface, backgroundDepth float32) {
	sceGxmDepthStencilSurfaceSetBackgroundDepth(surface, backgroundDepth)
}

//go:linkname sceGxmDepthStencilSurfaceGetBackgroundStencil sceGxmDepthStencilSurfaceGetBackgroundStencil
func sceGxmDepthStencilSurfaceGetBackgroundStencil(surface *DepthStencilSurface) uint8

func DepthStencilSurfaceGetBackgroundStencil(surface *DepthStencilSurface) uint8 {
	return sceGxmDepthStencilSurfaceGetBackgroundStencil(surface)
}

//go:linkname sceGxmDepthStencilSurfaceSetBackgroundStencil sceGxmDepthStencilSurfaceSetBackgroundStencil
func sceGxmDepthStencilSurfaceSetBackgroundStencil(surface *DepthStencilSurface, backgroundStencil uint8)

func DepthStencilSurfaceSetBackgroundStencil(surface *DepthStencilSurface, backgroundStencil uint8) {
	sceGxmDepthStencilSurfaceSetBackgroundStencil(surface, backgroundStencil)
}

//go:linkname sceGxmDepthStencilSurfaceIsEnabled sceGxmDepthStencilSurfaceIsEnabled
func sceGxmDepthStencilSurfaceIsEnabled(surface *DepthStencilSurface) int32

func DepthStencilSurfaceIsEnabled(surface *DepthStencilSurface) int32 {
	return sceGxmDepthStencilSurfaceIsEnabled(surface)
}

//go:linkname sceGxmDepthStencilSurfaceSetForceLoadMode sceGxmDepthStencilSurfaceSetForceLoadMode
func sceGxmDepthStencilSurfaceSetForceLoadMode(surface *DepthStencilSurface, forceLoad DepthStencilForceLoadMode)

func DepthStencilSurfaceSetForceLoadMode(surface *DepthStencilSurface, forceLoad DepthStencilForceLoadMode) {
	sceGxmDepthStencilSurfaceSetForceLoadMode(surface, forceLoad)
}

//go:linkname sceGxmDepthStencilSurfaceGetForceLoadMode sceGxmDepthStencilSurfaceGetForceLoadMode
func sceGxmDepthStencilSurfaceGetForceLoadMode(surface *DepthStencilSurface) DepthStencilForceLoadMode

func DepthStencilSurfaceGetForceLoadMode(surface *DepthStencilSurface) DepthStencilForceLoadMode {
	return sceGxmDepthStencilSurfaceGetForceLoadMode(surface)
}

//go:linkname sceGxmDepthStencilSurfaceSetForceStoreMode sceGxmDepthStencilSurfaceSetForceStoreMode
func sceGxmDepthStencilSurfaceSetForceStoreMode(surface *DepthStencilSurface, forceStore DepthStencilForceStoreMode)

func DepthStencilSurfaceSetForceStoreMode(surface *DepthStencilSurface, forceStore DepthStencilForceStoreMode) {
	sceGxmDepthStencilSurfaceSetForceStoreMode(surface, forceStore)
}

//go:linkname sceGxmDepthStencilSurfaceGetForceStoreMode sceGxmDepthStencilSurfaceGetForceStoreMode
func sceGxmDepthStencilSurfaceGetForceStoreMode(surface *DepthStencilSurface) DepthStencilForceStoreMode

func DepthStencilSurfaceGetForceStoreMode(surface *DepthStencilSurface) DepthStencilForceStoreMode {
	return sceGxmDepthStencilSurfaceGetForceStoreMode(surface)
}

//go:linkname sceGxmColorSurfaceGetGammaMode sceGxmColorSurfaceGetGammaMode
func sceGxmColorSurfaceGetGammaMode(surface *ColorSurface) ColorSurfaceGammaMode

func ColorSurfaceGetGammaMode(surface *ColorSurface) ColorSurfaceGammaMode {
	return sceGxmColorSurfaceGetGammaMode(surface)
}

//go:linkname sceGxmColorSurfaceSetGammaMode sceGxmColorSurfaceSetGammaMode
func sceGxmColorSurfaceSetGammaMode(surface *ColorSurface, gammaMode ColorSurfaceGammaMode) int32

func ColorSurfaceSetGammaMode(surface *ColorSurface, gammaMode ColorSurfaceGammaMode) int32 {
	return sceGxmColorSurfaceSetGammaMode(surface, gammaMode)
}

//go:linkname sceGxmColorSurfaceGetDitherMode sceGxmColorSurfaceGetDitherMode
func sceGxmColorSurfaceGetDitherMode(surface *ColorSurface) ColorSurfaceDitherMode

func ColorSurfaceGetDitherMode(surface *ColorSurface) ColorSurfaceDitherMode {
	return sceGxmColorSurfaceGetDitherMode(surface)
}

//go:linkname sceGxmColorSurfaceSetDitherMode sceGxmColorSurfaceSetDitherMode
func sceGxmColorSurfaceSetDitherMode(surface *ColorSurface, ditherMode ColorSurfaceDitherMode) int32

func ColorSurfaceSetDitherMode(surface *ColorSurface, ditherMode ColorSurfaceDitherMode) int32 {
	return sceGxmColorSurfaceSetDitherMode(surface, ditherMode)
}

//go:linkname sceGxmDepthStencilSurfaceGetFormat sceGxmDepthStencilSurfaceGetFormat
func sceGxmDepthStencilSurfaceGetFormat(surface *DepthStencilSurface) DepthStencilFormat

func DepthStencilSurfaceGetFormat(surface *DepthStencilSurface) DepthStencilFormat {
	return sceGxmDepthStencilSurfaceGetFormat(surface)
}

//go:linkname sceGxmDepthStencilSurfaceGetStrideInSamples sceGxmDepthStencilSurfaceGetStrideInSamples
func sceGxmDepthStencilSurfaceGetStrideInSamples(surface *DepthStencilSurface) uint32

func DepthStencilSurfaceGetStrideInSamples(surface *DepthStencilSurface) uint32 {
	return sceGxmDepthStencilSurfaceGetStrideInSamples(surface)
}

//go:linkname sceGxmProgramCheck sceGxmProgramCheck
func sceGxmProgramCheck(program *Program) int32

func ProgramCheck(program *Program) int32 { return sceGxmProgramCheck(program) }

//go:linkname sceGxmProgramGetSize sceGxmProgramGetSize
func sceGxmProgramGetSize(program *Program) uint32

func ProgramGetSize(program *Program) uint32 { return sceGxmProgramGetSize(program) }

//go:linkname sceGxmProgramGetType sceGxmProgramGetType
func sceGxmProgramGetType(program *Program) ProgramType

func ProgramGetType(program *Program) ProgramType { return sceGxmProgramGetType(program) }

//go:linkname sceGxmProgramIsDiscardUsed sceGxmProgramIsDiscardUsed
func sceGxmProgramIsDiscardUsed(program *Program) int32

func ProgramIsDiscardUsed(program *Program) int32 { return sceGxmProgramIsDiscardUsed(program) }

//go:linkname sceGxmProgramIsDepthReplaceUsed sceGxmProgramIsDepthReplaceUsed
func sceGxmProgramIsDepthReplaceUsed(program *Program) int32

func ProgramIsDepthReplaceUsed(program *Program) int32 {
	return sceGxmProgramIsDepthReplaceUsed(program)
}

//go:linkname sceGxmProgramIsSpriteCoordUsed sceGxmProgramIsSpriteCoordUsed
func sceGxmProgramIsSpriteCoordUsed(program *Program) int32

func ProgramIsSpriteCoordUsed(program *Program) int32 { return sceGxmProgramIsSpriteCoordUsed(program) }

//go:linkname sceGxmProgramGetDefaultUniformBufferSize sceGxmProgramGetDefaultUniformBufferSize
func sceGxmProgramGetDefaultUniformBufferSize(program *Program) uint32

func ProgramGetDefaultUniformBufferSize(program *Program) uint32 {
	return sceGxmProgramGetDefaultUniformBufferSize(program)
}

//go:linkname sceGxmProgramGetParameterCount sceGxmProgramGetParameterCount
func sceGxmProgramGetParameterCount(program *Program) uint32

func ProgramGetParameterCount(program *Program) uint32 {
	return sceGxmProgramGetParameterCount(program)
}

//go:linkname sceGxmProgramGetParameter sceGxmProgramGetParameter
func sceGxmProgramGetParameter(program *Program, index uint32) *ProgramParameter

func ProgramGetParameter(program *Program, index uint32) *ProgramParameter {
	return sceGxmProgramGetParameter(program, index)
}

//go:linkname sceGxmProgramFindParameterByName sceGxmProgramFindParameterByName
func sceGxmProgramFindParameterByName(program *Program, name *byte) *ProgramParameter

func ProgramFindParameterByName(program *Program, name *byte) *ProgramParameter {
	return sceGxmProgramFindParameterByName(program, name)
}

//go:linkname sceGxmProgramFindParameterBySemantic sceGxmProgramFindParameterBySemantic
func sceGxmProgramFindParameterBySemantic(program *Program, semantic ParameterSemantic, index uint32) *ProgramParameter

func ProgramFindParameterBySemantic(program *Program, semantic ParameterSemantic, index uint32) *ProgramParameter {
	return sceGxmProgramFindParameterBySemantic(program, semantic, index)
}

//go:linkname sceGxmProgramParameterGetIndex sceGxmProgramParameterGetIndex
func sceGxmProgramParameterGetIndex(program *Program, parameter *ProgramParameter) uint32

func ProgramParameterGetIndex(program *Program, parameter *ProgramParameter) uint32 {
	return sceGxmProgramParameterGetIndex(program, parameter)
}

//go:linkname sceGxmProgramParameterGetCategory sceGxmProgramParameterGetCategory
func sceGxmProgramParameterGetCategory(parameter *ProgramParameter) ParameterCategory

func ProgramParameterGetCategory(parameter *ProgramParameter) ParameterCategory {
	return sceGxmProgramParameterGetCategory(parameter)
}

//go:linkname sceGxmProgramParameterGetName sceGxmProgramParameterGetName
func sceGxmProgramParameterGetName(parameter *ProgramParameter) *byte

func ProgramParameterGetName(parameter *ProgramParameter) *byte {
	return sceGxmProgramParameterGetName(parameter)
}

//go:linkname sceGxmProgramParameterGetSemantic sceGxmProgramParameterGetSemantic
func sceGxmProgramParameterGetSemantic(parameter *ProgramParameter) ParameterSemantic

func ProgramParameterGetSemantic(parameter *ProgramParameter) ParameterSemantic {
	return sceGxmProgramParameterGetSemantic(parameter)
}

//go:linkname sceGxmProgramParameterGetSemanticIndex sceGxmProgramParameterGetSemanticIndex
func sceGxmProgramParameterGetSemanticIndex(parameter *ProgramParameter) uint32

func ProgramParameterGetSemanticIndex(parameter *ProgramParameter) uint32 {
	return sceGxmProgramParameterGetSemanticIndex(parameter)
}

//go:linkname sceGxmProgramParameterGetType sceGxmProgramParameterGetType
func sceGxmProgramParameterGetType(parameter *ProgramParameter) ParameterType

func ProgramParameterGetType(parameter *ProgramParameter) ParameterType {
	return sceGxmProgramParameterGetType(parameter)
}

//go:linkname sceGxmProgramParameterGetComponentCount sceGxmProgramParameterGetComponentCount
func sceGxmProgramParameterGetComponentCount(parameter *ProgramParameter) uint32

func ProgramParameterGetComponentCount(parameter *ProgramParameter) uint32 {
	return sceGxmProgramParameterGetComponentCount(parameter)
}

//go:linkname sceGxmProgramParameterGetArraySize sceGxmProgramParameterGetArraySize
func sceGxmProgramParameterGetArraySize(parameter *ProgramParameter) uint32

func ProgramParameterGetArraySize(parameter *ProgramParameter) uint32 {
	return sceGxmProgramParameterGetArraySize(parameter)
}

//go:linkname sceGxmProgramParameterGetResourceIndex sceGxmProgramParameterGetResourceIndex
func sceGxmProgramParameterGetResourceIndex(parameter *ProgramParameter) uint32

func ProgramParameterGetResourceIndex(parameter *ProgramParameter) uint32 {
	return sceGxmProgramParameterGetResourceIndex(parameter)
}

//go:linkname sceGxmProgramParameterGetContainerIndex sceGxmProgramParameterGetContainerIndex
func sceGxmProgramParameterGetContainerIndex(parameter *ProgramParameter) uint32

func ProgramParameterGetContainerIndex(parameter *ProgramParameter) uint32 {
	return sceGxmProgramParameterGetContainerIndex(parameter)
}

//go:linkname sceGxmProgramParameterIsSamplerCube sceGxmProgramParameterIsSamplerCube
func sceGxmProgramParameterIsSamplerCube(parameter *ProgramParameter) int32

func ProgramParameterIsSamplerCube(parameter *ProgramParameter) int32 {
	return sceGxmProgramParameterIsSamplerCube(parameter)
}

//go:linkname sceGxmFragmentProgramGetProgram sceGxmFragmentProgramGetProgram
func sceGxmFragmentProgramGetProgram(fragmentProgram *FragmentProgram) *Program

func FragmentProgramGetProgram(fragmentProgram *FragmentProgram) *Program {
	return sceGxmFragmentProgramGetProgram(fragmentProgram)
}

//go:linkname sceGxmVertexProgramGetProgram sceGxmVertexProgramGetProgram
func sceGxmVertexProgramGetProgram(vertexProgram *VertexProgram) *Program

func VertexProgramGetProgram(vertexProgram *VertexProgram) *Program {
	return sceGxmVertexProgramGetProgram(vertexProgram)
}

//go:linkname sceGxmShaderPatcherCreate sceGxmShaderPatcherCreate
func sceGxmShaderPatcherCreate(params *ShaderPatcherParams, shaderPatcher **ShaderPatcher) int32

func ShaderPatcherCreate(params *ShaderPatcherParams, shaderPatcher **ShaderPatcher) int32 {
	return sceGxmShaderPatcherCreate(params, shaderPatcher)
}

//go:linkname sceGxmShaderPatcherSetUserData sceGxmShaderPatcherSetUserData
func sceGxmShaderPatcherSetUserData(shaderPatcher *ShaderPatcher, userData unsafe.Pointer) int32

func ShaderPatcherSetUserData(shaderPatcher *ShaderPatcher, userData unsafe.Pointer) int32 {
	return sceGxmShaderPatcherSetUserData(shaderPatcher, userData)
}

//go:linkname sceGxmShaderPatcherGetUserData sceGxmShaderPatcherGetUserData
func sceGxmShaderPatcherGetUserData(shaderPatcher *ShaderPatcher) unsafe.Pointer

func ShaderPatcherGetUserData(shaderPatcher *ShaderPatcher) unsafe.Pointer {
	return sceGxmShaderPatcherGetUserData(shaderPatcher)
}

//go:linkname sceGxmShaderPatcherDestroy sceGxmShaderPatcherDestroy
func sceGxmShaderPatcherDestroy(shaderPatcher *ShaderPatcher) int32

func ShaderPatcherDestroy(shaderPatcher *ShaderPatcher) int32 {
	return sceGxmShaderPatcherDestroy(shaderPatcher)
}

//go:linkname sceGxmShaderPatcherRegisterProgram sceGxmShaderPatcherRegisterProgram
func sceGxmShaderPatcherRegisterProgram(shaderPatcher *ShaderPatcher, programHeader *Program, programId *ShaderPatcherId) int32

func ShaderPatcherRegisterProgram(shaderPatcher *ShaderPatcher, programHeader *Program, programId *ShaderPatcherId) int32 {
	return sceGxmShaderPatcherRegisterProgram(shaderPatcher, programHeader, programId)
}

//go:linkname sceGxmShaderPatcherUnregisterProgram sceGxmShaderPatcherUnregisterProgram
func sceGxmShaderPatcherUnregisterProgram(shaderPatcher *ShaderPatcher, programId ShaderPatcherId) int32

func ShaderPatcherUnregisterProgram(shaderPatcher *ShaderPatcher, programId ShaderPatcherId) int32 {
	return sceGxmShaderPatcherUnregisterProgram(shaderPatcher, programId)
}

//go:linkname sceGxmShaderPatcherForceUnregisterProgram sceGxmShaderPatcherForceUnregisterProgram
func sceGxmShaderPatcherForceUnregisterProgram(shaderPatcher *ShaderPatcher, programId ShaderPatcherId) int32

func ShaderPatcherForceUnregisterProgram(shaderPatcher *ShaderPatcher, programId ShaderPatcherId) int32 {
	return sceGxmShaderPatcherForceUnregisterProgram(shaderPatcher, programId)
}

//go:linkname sceGxmShaderPatcherGetProgramFromId sceGxmShaderPatcherGetProgramFromId
func sceGxmShaderPatcherGetProgramFromId(programId ShaderPatcherId) *Program

func ShaderPatcherGetProgramFromId(programId ShaderPatcherId) *Program {
	return sceGxmShaderPatcherGetProgramFromId(programId)
}

//go:linkname sceGxmShaderPatcherCreateVertexProgram sceGxmShaderPatcherCreateVertexProgram
func sceGxmShaderPatcherCreateVertexProgram(shaderPatcher *ShaderPatcher, programId ShaderPatcherId, attributes *VertexAttribute, attributeCount uint32, streams *VertexStream, streamCount uint32, vertexProgram **VertexProgram) int32

func ShaderPatcherCreateVertexProgram(shaderPatcher *ShaderPatcher, programId ShaderPatcherId, attributes *VertexAttribute, attributeCount uint32, streams *VertexStream, streamCount uint32, vertexProgram **VertexProgram) int32 {
	return sceGxmShaderPatcherCreateVertexProgram(shaderPatcher, programId, attributes, attributeCount, streams, streamCount, vertexProgram)
}

//go:linkname sceGxmShaderPatcherCreateFragmentProgram sceGxmShaderPatcherCreateFragmentProgram
func sceGxmShaderPatcherCreateFragmentProgram(shaderPatcher *ShaderPatcher, programId ShaderPatcherId, outputFormat OutputRegisterFormat, multisampleMode MultisampleMode, blendInfo *BlendInfo, vertexProgram *Program, fragmentProgram **FragmentProgram) int32

func ShaderPatcherCreateFragmentProgram(shaderPatcher *ShaderPatcher, programId ShaderPatcherId, outputFormat OutputRegisterFormat, multisampleMode MultisampleMode, blendInfo *BlendInfo, vertexProgram *Program, fragmentProgram **FragmentProgram) int32 {
	return sceGxmShaderPatcherCreateFragmentProgram(shaderPatcher, programId, outputFormat, multisampleMode, blendInfo, vertexProgram, fragmentProgram)
}

//go:linkname sceGxmShaderPatcherCreateMaskUpdateFragmentProgram sceGxmShaderPatcherCreateMaskUpdateFragmentProgram
func sceGxmShaderPatcherCreateMaskUpdateFragmentProgram(shaderPatcher *ShaderPatcher, fragmentProgram **FragmentProgram) int32

func ShaderPatcherCreateMaskUpdateFragmentProgram(shaderPatcher *ShaderPatcher, fragmentProgram **FragmentProgram) int32 {
	return sceGxmShaderPatcherCreateMaskUpdateFragmentProgram(shaderPatcher, fragmentProgram)
}

//go:linkname sceGxmShaderPatcherAddRefVertexProgram sceGxmShaderPatcherAddRefVertexProgram
func sceGxmShaderPatcherAddRefVertexProgram(shaderPatcher *ShaderPatcher, vertexProgram *VertexProgram) int32

func ShaderPatcherAddRefVertexProgram(shaderPatcher *ShaderPatcher, vertexProgram *VertexProgram) int32 {
	return sceGxmShaderPatcherAddRefVertexProgram(shaderPatcher, vertexProgram)
}

//go:linkname sceGxmShaderPatcherAddRefFragmentProgram sceGxmShaderPatcherAddRefFragmentProgram
func sceGxmShaderPatcherAddRefFragmentProgram(shaderPatcher *ShaderPatcher, fragmentProgram *FragmentProgram) int32

func ShaderPatcherAddRefFragmentProgram(shaderPatcher *ShaderPatcher, fragmentProgram *FragmentProgram) int32 {
	return sceGxmShaderPatcherAddRefFragmentProgram(shaderPatcher, fragmentProgram)
}

//go:linkname sceGxmShaderPatcherGetVertexProgramRefCount sceGxmShaderPatcherGetVertexProgramRefCount
func sceGxmShaderPatcherGetVertexProgramRefCount(shaderPatcher *ShaderPatcher, fragmentProgram *VertexProgram, count *uint32) int32

func ShaderPatcherGetVertexProgramRefCount(shaderPatcher *ShaderPatcher, fragmentProgram *VertexProgram, count *uint32) int32 {
	return sceGxmShaderPatcherGetVertexProgramRefCount(shaderPatcher, fragmentProgram, count)
}

//go:linkname sceGxmShaderPatcherGetFragmentProgramRefCount sceGxmShaderPatcherGetFragmentProgramRefCount
func sceGxmShaderPatcherGetFragmentProgramRefCount(shaderPatcher *ShaderPatcher, fragmentProgram *FragmentProgram, count *uint32) int32

func ShaderPatcherGetFragmentProgramRefCount(shaderPatcher *ShaderPatcher, fragmentProgram *FragmentProgram, count *uint32) int32 {
	return sceGxmShaderPatcherGetFragmentProgramRefCount(shaderPatcher, fragmentProgram, count)
}

//go:linkname sceGxmShaderPatcherReleaseVertexProgram sceGxmShaderPatcherReleaseVertexProgram
func sceGxmShaderPatcherReleaseVertexProgram(shaderPatcher *ShaderPatcher, vertexProgram *VertexProgram) int32

func ShaderPatcherReleaseVertexProgram(shaderPatcher *ShaderPatcher, vertexProgram *VertexProgram) int32 {
	return sceGxmShaderPatcherReleaseVertexProgram(shaderPatcher, vertexProgram)
}

//go:linkname sceGxmShaderPatcherReleaseFragmentProgram sceGxmShaderPatcherReleaseFragmentProgram
func sceGxmShaderPatcherReleaseFragmentProgram(shaderPatcher *ShaderPatcher, fragmentProgram *FragmentProgram) int32

func ShaderPatcherReleaseFragmentProgram(shaderPatcher *ShaderPatcher, fragmentProgram *FragmentProgram) int32 {
	return sceGxmShaderPatcherReleaseFragmentProgram(shaderPatcher, fragmentProgram)
}

//go:linkname sceGxmShaderPatcherGetHostMemAllocated sceGxmShaderPatcherGetHostMemAllocated
func sceGxmShaderPatcherGetHostMemAllocated(shaderPatcher *ShaderPatcher) uint32

func ShaderPatcherGetHostMemAllocated(shaderPatcher *ShaderPatcher) uint32 {
	return sceGxmShaderPatcherGetHostMemAllocated(shaderPatcher)
}

//go:linkname sceGxmShaderPatcherGetBufferMemAllocated sceGxmShaderPatcherGetBufferMemAllocated
func sceGxmShaderPatcherGetBufferMemAllocated(shaderPatcher *ShaderPatcher) uint32

func ShaderPatcherGetBufferMemAllocated(shaderPatcher *ShaderPatcher) uint32 {
	return sceGxmShaderPatcherGetBufferMemAllocated(shaderPatcher)
}

//go:linkname sceGxmShaderPatcherGetVertexUsseMemAllocated sceGxmShaderPatcherGetVertexUsseMemAllocated
func sceGxmShaderPatcherGetVertexUsseMemAllocated(shaderPatcher *ShaderPatcher) uint32

func ShaderPatcherGetVertexUsseMemAllocated(shaderPatcher *ShaderPatcher) uint32 {
	return sceGxmShaderPatcherGetVertexUsseMemAllocated(shaderPatcher)
}

//go:linkname sceGxmShaderPatcherGetFragmentUsseMemAllocated sceGxmShaderPatcherGetFragmentUsseMemAllocated
func sceGxmShaderPatcherGetFragmentUsseMemAllocated(shaderPatcher *ShaderPatcher) uint32

func ShaderPatcherGetFragmentUsseMemAllocated(shaderPatcher *ShaderPatcher) uint32 {
	return sceGxmShaderPatcherGetFragmentUsseMemAllocated(shaderPatcher)
}

//go:linkname sceGxmTextureInitSwizzled sceGxmTextureInitSwizzled
func sceGxmTextureInitSwizzled(texture *Texture, data unsafe.Pointer, texFormat TextureFormat, width uint32, height uint32, mipCount uint32) int32

func TextureInitSwizzled(texture *Texture, data unsafe.Pointer, texFormat TextureFormat, width uint32, height uint32, mipCount uint32) int32 {
	return sceGxmTextureInitSwizzled(texture, data, texFormat, width, height, mipCount)
}

//go:linkname sceGxmTextureInitSwizzledArbitrary sceGxmTextureInitSwizzledArbitrary
func sceGxmTextureInitSwizzledArbitrary(texture *Texture, data unsafe.Pointer, texFormat TextureFormat, width uint32, height uint32, mipCount uint32) int32

func TextureInitSwizzledArbitrary(texture *Texture, data unsafe.Pointer, texFormat TextureFormat, width uint32, height uint32, mipCount uint32) int32 {
	return sceGxmTextureInitSwizzledArbitrary(texture, data, texFormat, width, height, mipCount)
}

//go:linkname sceGxmTextureInitLinear sceGxmTextureInitLinear
func sceGxmTextureInitLinear(texture *Texture, data unsafe.Pointer, texFormat TextureFormat, width uint32, height uint32, mipCount uint32) int32

func TextureInitLinear(texture *Texture, data unsafe.Pointer, texFormat TextureFormat, width uint32, height uint32, mipCount uint32) int32 {
	return sceGxmTextureInitLinear(texture, data, texFormat, width, height, mipCount)
}

//go:linkname sceGxmTextureInitLinearStrided sceGxmTextureInitLinearStrided
func sceGxmTextureInitLinearStrided(texture *Texture, data unsafe.Pointer, texFormat TextureFormat, width uint32, height uint32, byteStride uint32) int32

func TextureInitLinearStrided(texture *Texture, data unsafe.Pointer, texFormat TextureFormat, width uint32, height uint32, byteStride uint32) int32 {
	return sceGxmTextureInitLinearStrided(texture, data, texFormat, width, height, byteStride)
}

//go:linkname sceGxmTextureInitTiled sceGxmTextureInitTiled
func sceGxmTextureInitTiled(texture *Texture, data unsafe.Pointer, texFormat TextureFormat, width uint32, height uint32, mipCount uint32) int32

func TextureInitTiled(texture *Texture, data unsafe.Pointer, texFormat TextureFormat, width uint32, height uint32, mipCount uint32) int32 {
	return sceGxmTextureInitTiled(texture, data, texFormat, width, height, mipCount)
}

//go:linkname sceGxmTextureInitCube sceGxmTextureInitCube
func sceGxmTextureInitCube(texture *Texture, data unsafe.Pointer, texFormat TextureFormat, width uint32, height uint32, mipCount uint32) int32

func TextureInitCube(texture *Texture, data unsafe.Pointer, texFormat TextureFormat, width uint32, height uint32, mipCount uint32) int32 {
	return sceGxmTextureInitCube(texture, data, texFormat, width, height, mipCount)
}

//go:linkname sceGxmTextureGetType sceGxmTextureGetType
func sceGxmTextureGetType(texture *Texture) TextureType

func TextureGetType(texture *Texture) TextureType { return sceGxmTextureGetType(texture) }

//go:linkname sceGxmTextureValidate sceGxmTextureValidate
func sceGxmTextureValidate(texture *Texture) int32

func TextureValidate(texture *Texture) int32 { return sceGxmTextureValidate(texture) }

//go:linkname sceGxmTextureSetMinFilter sceGxmTextureSetMinFilter
func sceGxmTextureSetMinFilter(texture *Texture, minFilter TextureFilter) int32

func TextureSetMinFilter(texture *Texture, minFilter TextureFilter) int32 {
	return sceGxmTextureSetMinFilter(texture, minFilter)
}

//go:linkname sceGxmTextureGetMinFilter sceGxmTextureGetMinFilter
func sceGxmTextureGetMinFilter(texture *Texture) TextureFilter

func TextureGetMinFilter(texture *Texture) TextureFilter { return sceGxmTextureGetMinFilter(texture) }

//go:linkname sceGxmTextureSetMagFilter sceGxmTextureSetMagFilter
func sceGxmTextureSetMagFilter(texture *Texture, magFilter TextureFilter) int32

func TextureSetMagFilter(texture *Texture, magFilter TextureFilter) int32 {
	return sceGxmTextureSetMagFilter(texture, magFilter)
}

//go:linkname sceGxmTextureGetMagFilter sceGxmTextureGetMagFilter
func sceGxmTextureGetMagFilter(texture *Texture) TextureFilter

func TextureGetMagFilter(texture *Texture) TextureFilter { return sceGxmTextureGetMagFilter(texture) }

//go:linkname sceGxmTextureSetMipFilter sceGxmTextureSetMipFilter
func sceGxmTextureSetMipFilter(texture *Texture, mipFilter TextureMipFilter) int32

func TextureSetMipFilter(texture *Texture, mipFilter TextureMipFilter) int32 {
	return sceGxmTextureSetMipFilter(texture, mipFilter)
}

//go:linkname sceGxmTextureGetMipFilter sceGxmTextureGetMipFilter
func sceGxmTextureGetMipFilter(texture *Texture) TextureMipFilter

func TextureGetMipFilter(texture *Texture) TextureMipFilter {
	return sceGxmTextureGetMipFilter(texture)
}

//go:linkname sceGxmTextureSetUAddrMode sceGxmTextureSetUAddrMode
func sceGxmTextureSetUAddrMode(texture *Texture, addrMode TextureAddrMode) int32

func TextureSetUAddrMode(texture *Texture, addrMode TextureAddrMode) int32 {
	return sceGxmTextureSetUAddrMode(texture, addrMode)
}

//go:linkname sceGxmTextureGetUAddrMode sceGxmTextureGetUAddrMode
func sceGxmTextureGetUAddrMode(texture *Texture) TextureAddrMode

func TextureGetUAddrMode(texture *Texture) TextureAddrMode { return sceGxmTextureGetUAddrMode(texture) }

//go:linkname sceGxmTextureSetVAddrMode sceGxmTextureSetVAddrMode
func sceGxmTextureSetVAddrMode(texture *Texture, addrMode TextureAddrMode) int32

func TextureSetVAddrMode(texture *Texture, addrMode TextureAddrMode) int32 {
	return sceGxmTextureSetVAddrMode(texture, addrMode)
}

//go:linkname sceGxmTextureGetVAddrMode sceGxmTextureGetVAddrMode
func sceGxmTextureGetVAddrMode(texture *Texture) TextureAddrMode

func TextureGetVAddrMode(texture *Texture) TextureAddrMode { return sceGxmTextureGetVAddrMode(texture) }

//go:linkname sceGxmTextureSetFormat sceGxmTextureSetFormat
func sceGxmTextureSetFormat(texture *Texture, texFormat TextureFormat) int32

func TextureSetFormat(texture *Texture, texFormat TextureFormat) int32 {
	return sceGxmTextureSetFormat(texture, texFormat)
}

//go:linkname sceGxmTextureGetFormat sceGxmTextureGetFormat
func sceGxmTextureGetFormat(texture *Texture) TextureFormat

func TextureGetFormat(texture *Texture) TextureFormat { return sceGxmTextureGetFormat(texture) }

//go:linkname sceGxmTextureSetLodBias sceGxmTextureSetLodBias
func sceGxmTextureSetLodBias(texture *Texture, bias uint32) int32

func TextureSetLodBias(texture *Texture, bias uint32) int32 {
	return sceGxmTextureSetLodBias(texture, bias)
}

//go:linkname sceGxmTextureGetLodBias sceGxmTextureGetLodBias
func sceGxmTextureGetLodBias(texture *Texture) uint32

func TextureGetLodBias(texture *Texture) uint32 { return sceGxmTextureGetLodBias(texture) }

//go:linkname sceGxmTextureSetStride sceGxmTextureSetStride
func sceGxmTextureSetStride(texture *Texture, byteStride uint32) int32

func TextureSetStride(texture *Texture, byteStride uint32) int32 {
	return sceGxmTextureSetStride(texture, byteStride)
}

//go:linkname sceGxmTextureGetStride sceGxmTextureGetStride
func sceGxmTextureGetStride(texture *Texture) uint32

func TextureGetStride(texture *Texture) uint32 { return sceGxmTextureGetStride(texture) }

//go:linkname sceGxmTextureSetWidth sceGxmTextureSetWidth
func sceGxmTextureSetWidth(texture *Texture, width uint32) int32

func TextureSetWidth(texture *Texture, width uint32) int32 {
	return sceGxmTextureSetWidth(texture, width)
}

//go:linkname sceGxmTextureGetWidth sceGxmTextureGetWidth
func sceGxmTextureGetWidth(texture *Texture) uint32

func TextureGetWidth(texture *Texture) uint32 { return sceGxmTextureGetWidth(texture) }

//go:linkname sceGxmTextureSetHeight sceGxmTextureSetHeight
func sceGxmTextureSetHeight(texture *Texture, height uint32) int32

func TextureSetHeight(texture *Texture, height uint32) int32 {
	return sceGxmTextureSetHeight(texture, height)
}

//go:linkname sceGxmTextureGetHeight sceGxmTextureGetHeight
func sceGxmTextureGetHeight(texture *Texture) uint32

func TextureGetHeight(texture *Texture) uint32 { return sceGxmTextureGetHeight(texture) }

//go:linkname sceGxmTextureSetData sceGxmTextureSetData
func sceGxmTextureSetData(texture *Texture, data unsafe.Pointer) int32

func TextureSetData(texture *Texture, data unsafe.Pointer) int32 {
	return sceGxmTextureSetData(texture, data)
}

//go:linkname sceGxmTextureGetData sceGxmTextureGetData
func sceGxmTextureGetData(texture *Texture) unsafe.Pointer

func TextureGetData(texture *Texture) unsafe.Pointer { return sceGxmTextureGetData(texture) }

//go:linkname sceGxmTextureSetMipmapCount sceGxmTextureSetMipmapCount
func sceGxmTextureSetMipmapCount(texture *Texture, mipCount uint32) int32

func TextureSetMipmapCount(texture *Texture, mipCount uint32) int32 {
	return sceGxmTextureSetMipmapCount(texture, mipCount)
}

//go:linkname sceGxmTextureGetMipmapCount sceGxmTextureGetMipmapCount
func sceGxmTextureGetMipmapCount(texture *Texture) uint32

func TextureGetMipmapCount(texture *Texture) uint32 { return sceGxmTextureGetMipmapCount(texture) }

//go:linkname sceGxmTextureSetPalette sceGxmTextureSetPalette
func sceGxmTextureSetPalette(texture *Texture, paletteData unsafe.Pointer) int32

func TextureSetPalette(texture *Texture, paletteData unsafe.Pointer) int32 {
	return sceGxmTextureSetPalette(texture, paletteData)
}

//go:linkname sceGxmTextureGetPalette sceGxmTextureGetPalette
func sceGxmTextureGetPalette(texture *Texture) unsafe.Pointer

func TextureGetPalette(texture *Texture) unsafe.Pointer { return sceGxmTextureGetPalette(texture) }

//go:linkname sceGxmTextureGetGammaMode sceGxmTextureGetGammaMode
func sceGxmTextureGetGammaMode(texture *Texture) TextureGammaMode

func TextureGetGammaMode(texture *Texture) TextureGammaMode {
	return sceGxmTextureGetGammaMode(texture)
}

//go:linkname sceGxmTextureSetGammaMode sceGxmTextureSetGammaMode
func sceGxmTextureSetGammaMode(texture *Texture, gammaMode TextureGammaMode) int32

func TextureSetGammaMode(texture *Texture, gammaMode TextureGammaMode) int32 {
	return sceGxmTextureSetGammaMode(texture, gammaMode)
}

//go:linkname sceGxmGetPrecomputedVertexStateSize sceGxmGetPrecomputedVertexStateSize
func sceGxmGetPrecomputedVertexStateSize(vertexProgram *VertexProgram) uint32

func GetPrecomputedVertexStateSize(vertexProgram *VertexProgram) uint32 {
	return sceGxmGetPrecomputedVertexStateSize(vertexProgram)
}

//go:linkname sceGxmPrecomputedVertexStateInit sceGxmPrecomputedVertexStateInit
func sceGxmPrecomputedVertexStateInit(precomputedState *PrecomputedVertexState, vertexProgram *VertexProgram, memBlock unsafe.Pointer) int32

func PrecomputedVertexStateInit(precomputedState *PrecomputedVertexState, vertexProgram *VertexProgram, memBlock unsafe.Pointer) int32 {
	return sceGxmPrecomputedVertexStateInit(precomputedState, vertexProgram, memBlock)
}

//go:linkname sceGxmPrecomputedVertexStateSetDefaultUniformBuffer sceGxmPrecomputedVertexStateSetDefaultUniformBuffer
func sceGxmPrecomputedVertexStateSetDefaultUniformBuffer(precomputedState *PrecomputedVertexState, defaultBuffer unsafe.Pointer)

func PrecomputedVertexStateSetDefaultUniformBuffer(precomputedState *PrecomputedVertexState, defaultBuffer unsafe.Pointer) {
	sceGxmPrecomputedVertexStateSetDefaultUniformBuffer(precomputedState, defaultBuffer)
}

//go:linkname sceGxmPrecomputedVertexStateGetDefaultUniformBuffer sceGxmPrecomputedVertexStateGetDefaultUniformBuffer
func sceGxmPrecomputedVertexStateGetDefaultUniformBuffer(precomputedState *PrecomputedVertexState) unsafe.Pointer

func PrecomputedVertexStateGetDefaultUniformBuffer(precomputedState *PrecomputedVertexState) unsafe.Pointer {
	return sceGxmPrecomputedVertexStateGetDefaultUniformBuffer(precomputedState)
}

//go:linkname sceGxmPrecomputedVertexStateSetAllTextures sceGxmPrecomputedVertexStateSetAllTextures
func sceGxmPrecomputedVertexStateSetAllTextures(precomputedState *PrecomputedVertexState, textures *Texture) int32

func PrecomputedVertexStateSetAllTextures(precomputedState *PrecomputedVertexState, textures *Texture) int32 {
	return sceGxmPrecomputedVertexStateSetAllTextures(precomputedState, textures)
}

//go:linkname sceGxmPrecomputedVertexStateSetTexture sceGxmPrecomputedVertexStateSetTexture
func sceGxmPrecomputedVertexStateSetTexture(precomputedState *PrecomputedVertexState, textureIndex uint32, texture *Texture) int32

func PrecomputedVertexStateSetTexture(precomputedState *PrecomputedVertexState, textureIndex uint32, texture *Texture) int32 {
	return sceGxmPrecomputedVertexStateSetTexture(precomputedState, textureIndex, texture)
}

//go:linkname sceGxmPrecomputedVertexStateSetAllUniformBuffers sceGxmPrecomputedVertexStateSetAllUniformBuffers
func sceGxmPrecomputedVertexStateSetAllUniformBuffers(precomputedState *PrecomputedVertexState, bufferDataArray *unsafe.Pointer) int32

func PrecomputedVertexStateSetAllUniformBuffers(precomputedState *PrecomputedVertexState, bufferDataArray *unsafe.Pointer) int32 {
	return sceGxmPrecomputedVertexStateSetAllUniformBuffers(precomputedState, bufferDataArray)
}

//go:linkname sceGxmPrecomputedVertexStateSetUniformBuffer sceGxmPrecomputedVertexStateSetUniformBuffer
func sceGxmPrecomputedVertexStateSetUniformBuffer(precomputedState *PrecomputedVertexState, bufferIndex uint32, bufferData unsafe.Pointer) int32

func PrecomputedVertexStateSetUniformBuffer(precomputedState *PrecomputedVertexState, bufferIndex uint32, bufferData unsafe.Pointer) int32 {
	return sceGxmPrecomputedVertexStateSetUniformBuffer(precomputedState, bufferIndex, bufferData)
}

//go:linkname sceGxmGetPrecomputedFragmentStateSize sceGxmGetPrecomputedFragmentStateSize
func sceGxmGetPrecomputedFragmentStateSize(fragmentProgram *FragmentProgram) uint32

func GetPrecomputedFragmentStateSize(fragmentProgram *FragmentProgram) uint32 {
	return sceGxmGetPrecomputedFragmentStateSize(fragmentProgram)
}

//go:linkname sceGxmPrecomputedFragmentStateInit sceGxmPrecomputedFragmentStateInit
func sceGxmPrecomputedFragmentStateInit(precomputedState *PrecomputedFragmentState, fragmentProgram *FragmentProgram, memBlock unsafe.Pointer) int32

func PrecomputedFragmentStateInit(precomputedState *PrecomputedFragmentState, fragmentProgram *FragmentProgram, memBlock unsafe.Pointer) int32 {
	return sceGxmPrecomputedFragmentStateInit(precomputedState, fragmentProgram, memBlock)
}

//go:linkname sceGxmPrecomputedFragmentStateSetDefaultUniformBuffer sceGxmPrecomputedFragmentStateSetDefaultUniformBuffer
func sceGxmPrecomputedFragmentStateSetDefaultUniformBuffer(precomputedState *PrecomputedFragmentState, defaultBuffer unsafe.Pointer)

func PrecomputedFragmentStateSetDefaultUniformBuffer(precomputedState *PrecomputedFragmentState, defaultBuffer unsafe.Pointer) {
	sceGxmPrecomputedFragmentStateSetDefaultUniformBuffer(precomputedState, defaultBuffer)
}

//go:linkname sceGxmPrecomputedFragmentStateGetDefaultUniformBuffer sceGxmPrecomputedFragmentStateGetDefaultUniformBuffer
func sceGxmPrecomputedFragmentStateGetDefaultUniformBuffer(precomputedState *PrecomputedFragmentState) unsafe.Pointer

func PrecomputedFragmentStateGetDefaultUniformBuffer(precomputedState *PrecomputedFragmentState) unsafe.Pointer {
	return sceGxmPrecomputedFragmentStateGetDefaultUniformBuffer(precomputedState)
}

//go:linkname sceGxmPrecomputedFragmentStateSetAllTextures sceGxmPrecomputedFragmentStateSetAllTextures
func sceGxmPrecomputedFragmentStateSetAllTextures(precomputedState *PrecomputedFragmentState, textureArray *Texture) int32

func PrecomputedFragmentStateSetAllTextures(precomputedState *PrecomputedFragmentState, textureArray *Texture) int32 {
	return sceGxmPrecomputedFragmentStateSetAllTextures(precomputedState, textureArray)
}

//go:linkname sceGxmPrecomputedFragmentStateSetTexture sceGxmPrecomputedFragmentStateSetTexture
func sceGxmPrecomputedFragmentStateSetTexture(precomputedState *PrecomputedFragmentState, textureIndex uint32, texture *Texture) int32

func PrecomputedFragmentStateSetTexture(precomputedState *PrecomputedFragmentState, textureIndex uint32, texture *Texture) int32 {
	return sceGxmPrecomputedFragmentStateSetTexture(precomputedState, textureIndex, texture)
}

//go:linkname sceGxmPrecomputedFragmentStateSetAllUniformBuffers sceGxmPrecomputedFragmentStateSetAllUniformBuffers
func sceGxmPrecomputedFragmentStateSetAllUniformBuffers(precomputedState *PrecomputedFragmentState, bufferDataArray *unsafe.Pointer) int32

func PrecomputedFragmentStateSetAllUniformBuffers(precomputedState *PrecomputedFragmentState, bufferDataArray *unsafe.Pointer) int32 {
	return sceGxmPrecomputedFragmentStateSetAllUniformBuffers(precomputedState, bufferDataArray)
}

//go:linkname sceGxmPrecomputedFragmentStateSetUniformBuffer sceGxmPrecomputedFragmentStateSetUniformBuffer
func sceGxmPrecomputedFragmentStateSetUniformBuffer(precomputedState *PrecomputedFragmentState, bufferIndex uint32, bufferData unsafe.Pointer) int32

func PrecomputedFragmentStateSetUniformBuffer(precomputedState *PrecomputedFragmentState, bufferIndex uint32, bufferData unsafe.Pointer) int32 {
	return sceGxmPrecomputedFragmentStateSetUniformBuffer(precomputedState, bufferIndex, bufferData)
}

//go:linkname sceGxmGetPrecomputedDrawSize sceGxmGetPrecomputedDrawSize
func sceGxmGetPrecomputedDrawSize(vertexProgram *VertexProgram) uint32

func GetPrecomputedDrawSize(vertexProgram *VertexProgram) uint32 {
	return sceGxmGetPrecomputedDrawSize(vertexProgram)
}

//go:linkname sceGxmPrecomputedDrawInit sceGxmPrecomputedDrawInit
func sceGxmPrecomputedDrawInit(precomputedDraw *PrecomputedDraw, vertexProgram *VertexProgram, memBlock unsafe.Pointer) int32

func PrecomputedDrawInit(precomputedDraw *PrecomputedDraw, vertexProgram *VertexProgram, memBlock unsafe.Pointer) int32 {
	return sceGxmPrecomputedDrawInit(precomputedDraw, vertexProgram, memBlock)
}

//go:linkname sceGxmPrecomputedDrawSetAllVertexStreams sceGxmPrecomputedDrawSetAllVertexStreams
func sceGxmPrecomputedDrawSetAllVertexStreams(precomputedDraw *PrecomputedDraw, streamDataArray *unsafe.Pointer) int32

func PrecomputedDrawSetAllVertexStreams(precomputedDraw *PrecomputedDraw, streamDataArray *unsafe.Pointer) int32 {
	return sceGxmPrecomputedDrawSetAllVertexStreams(precomputedDraw, streamDataArray)
}

//go:linkname sceGxmPrecomputedDrawSetVertexStream sceGxmPrecomputedDrawSetVertexStream
func sceGxmPrecomputedDrawSetVertexStream(precomputedDraw *PrecomputedDraw, streamIndex uint32, streamData unsafe.Pointer) int32

func PrecomputedDrawSetVertexStream(precomputedDraw *PrecomputedDraw, streamIndex uint32, streamData unsafe.Pointer) int32 {
	return sceGxmPrecomputedDrawSetVertexStream(precomputedDraw, streamIndex, streamData)
}

//go:linkname sceGxmPrecomputedDrawSetParams sceGxmPrecomputedDrawSetParams
func sceGxmPrecomputedDrawSetParams(precomputedDraw *PrecomputedDraw, primType PrimitiveType, indexType IndexFormat, indexData unsafe.Pointer, indexCount uint32)

func PrecomputedDrawSetParams(precomputedDraw *PrecomputedDraw, primType PrimitiveType, indexType IndexFormat, indexData unsafe.Pointer, indexCount uint32) {
	sceGxmPrecomputedDrawSetParams(precomputedDraw, primType, indexType, indexData, indexCount)
}

//go:linkname sceGxmPrecomputedDrawSetParamsInstanced sceGxmPrecomputedDrawSetParamsInstanced
func sceGxmPrecomputedDrawSetParamsInstanced(precomputedDraw *PrecomputedDraw, primType PrimitiveType, indexType IndexFormat, indexData unsafe.Pointer, indexCount uint32, indexWrap uint32)

func PrecomputedDrawSetParamsInstanced(precomputedDraw *PrecomputedDraw, primType PrimitiveType, indexType IndexFormat, indexData unsafe.Pointer, indexCount uint32, indexWrap uint32) {
	sceGxmPrecomputedDrawSetParamsInstanced(precomputedDraw, primType, indexType, indexData, indexCount, indexWrap)
}

//go:linkname sceGxmGetRenderTargetMemSize sceGxmGetRenderTargetMemSize
func sceGxmGetRenderTargetMemSize(params *RenderTargetParams, driverMemSize *uint32) int32

func GetRenderTargetMemSize(params *RenderTargetParams, driverMemSize *uint32) int32 {
	return sceGxmGetRenderTargetMemSize(params, driverMemSize)
}

//go:linkname sceGxmCreateRenderTarget sceGxmCreateRenderTarget
func sceGxmCreateRenderTarget(params *RenderTargetParams, renderTarget **RenderTarget) int32

func CreateRenderTarget(params *RenderTargetParams, renderTarget **RenderTarget) int32 {
	return sceGxmCreateRenderTarget(params, renderTarget)
}

//go:linkname sceGxmRenderTargetGetDriverMemBlock sceGxmRenderTargetGetDriverMemBlock
func sceGxmRenderTargetGetDriverMemBlock(renderTarget *RenderTarget, driverMemBlock *common.UID) int32

func RenderTargetGetDriverMemBlock(renderTarget *RenderTarget, driverMemBlock *common.UID) int32 {
	return sceGxmRenderTargetGetDriverMemBlock(renderTarget, driverMemBlock)
}

//go:linkname sceGxmDestroyRenderTarget sceGxmDestroyRenderTarget
func sceGxmDestroyRenderTarget(renderTarget *RenderTarget) int32

func DestroyRenderTarget(renderTarget *RenderTarget) int32 {
	return sceGxmDestroyRenderTarget(renderTarget)
}

//go:linkname sceGxmSetUniformDataF sceGxmSetUniformDataF
func sceGxmSetUniformDataF(uniformBuffer unsafe.Pointer, parameter *ProgramParameter, componentOffset uint32, componentCount uint32, sourceData *float32) int32

func SetUniformDataF(uniformBuffer unsafe.Pointer, parameter *ProgramParameter, componentOffset uint32, componentCount uint32, sourceData *float32) int32 {
	return sceGxmSetUniformDataF(uniformBuffer, parameter, componentOffset, componentCount, sourceData)
}

//go:linkname sceGxmTransferCopy sceGxmTransferCopy
func sceGxmTransferCopy(width uint32, height uint32, colorKeyValue uint32, colorKeyMask uint32, colorKeyMode TransferColorKeyMode, srcFormat TransferFormat, srcType TransferType, srcAddress unsafe.Pointer, srcX uint32, srcY uint32, srcStride int32, destFormat TransferFormat, destType TransferType, destAddress unsafe.Pointer, destX uint32, destY uint32, destStride int32, syncObject *SyncObject, syncFlags uint32, notification *Notification) int32

func TransferCopy(width uint32, height uint32, colorKeyValue uint32, colorKeyMask uint32, colorKeyMode TransferColorKeyMode, srcFormat TransferFormat, srcType TransferType, srcAddress unsafe.Pointer, srcX uint32, srcY uint32, srcStride int32, destFormat TransferFormat, destType TransferType, destAddress unsafe.Pointer, destX uint32, destY uint32, destStride int32, syncObject *SyncObject, syncFlags uint32, notification *Notification) int32 {
	return sceGxmTransferCopy(width, height, colorKeyValue, colorKeyMask, colorKeyMode, srcFormat, srcType, srcAddress, srcX, srcY, srcStride, destFormat, destType, destAddress, destX, destY, destStride, syncObject, syncFlags, notification)
}

//go:linkname sceGxmTransferDownscale sceGxmTransferDownscale
func sceGxmTransferDownscale(srcFormat TransferFormat, srcAddress unsafe.Pointer, srcX uint32, srcY uint32, srcWidth uint32, srcHeight uint32, srcStride int32, destFormat TransferFormat, destAddress unsafe.Pointer, destX uint32, destY uint32, destStride int32, syncObject *SyncObject, syncFlags uint32, notification *Notification) int32

func TransferDownscale(srcFormat TransferFormat, srcAddress unsafe.Pointer, srcX uint32, srcY uint32, srcWidth uint32, srcHeight uint32, srcStride int32, destFormat TransferFormat, destAddress unsafe.Pointer, destX uint32, destY uint32, destStride int32, syncObject *SyncObject, syncFlags uint32, notification *Notification) int32 {
	return sceGxmTransferDownscale(srcFormat, srcAddress, srcX, srcY, srcWidth, srcHeight, srcStride, destFormat, destAddress, destX, destY, destStride, syncObject, syncFlags, notification)
}

//go:linkname sceGxmTransferFill sceGxmTransferFill
func sceGxmTransferFill(color uint32, destFormat TransferFormat, destAddress unsafe.Pointer, destX uint32, destY uint32, destWidth uint32, destHeight uint32, destStride int32, syncObject *SyncObject, syncFlags uint32, notification *Notification) int32

func TransferFill(color uint32, destFormat TransferFormat, destAddress unsafe.Pointer, destX uint32, destY uint32, destWidth uint32, destHeight uint32, destStride int32, syncObject *SyncObject, syncFlags uint32, notification *Notification) int32 {
	return sceGxmTransferFill(color, destFormat, destAddress, destX, destY, destWidth, destHeight, destStride, syncObject, syncFlags, notification)
}

//go:linkname sceGxmTransferFinish sceGxmTransferFinish
func sceGxmTransferFinish() int32

func TransferFinish() int32 { return sceGxmTransferFinish() }
