//go:build vita

// Generated from psp2/sharedfb.h.
package sharedfb

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// Info matches SceSharedFbInfo from psp2/sharedfb.h.
type Info struct {
	FbBase  unsafe.Pointer
	FbSize  int32
	FbBase2 unsafe.Pointer
	Unk0    [6]int32
	Stride  int32
	Width   int32
	Height  int32
	Unk1    int32
	Index   int32
	Unk2    [4]int32
	Vsync   int32
	Unk3    [3]int32
}

// Create matches SceSharedFbCreate from psp2/sharedfb.h.
type Create struct {
	AllocMemSize common.Size
	Reserved0    uint32
	Reserved     [4]uint32
}

// RenderInfo matches SceSharedFbRenderInfo from psp2/sharedfb.h.
type RenderInfo struct {
	FrameBufferBase    unsafe.Pointer
	Reserved04         uint32
	DepthStencilBuffer unsafe.Pointer
	Reserved0c         [4]uint32
	Stride             uint32
	Width              uint32
	Height             uint32
	PixelFormat        uint32
	BufferIndex        int32
	Reserved30         [4]uint32
}

//go:linkname _sceSharedFbOpen _sceSharedFbOpen
func _sceSharedFbOpen(index int32, sysver int32) common.UID

func OpenRaw(index int32, sysver int32) common.UID { return _sceSharedFbOpen(index, sysver) }

//go:linkname sceSharedFbClose sceSharedFbClose
func sceSharedFbClose(fbID common.UID) int32

func Close(fbID common.UID) int32 { return sceSharedFbClose(fbID) }

//go:linkname sceSharedFbBegin sceSharedFbBegin
func sceSharedFbBegin(fbID common.UID, info *Info) int32

func Begin(fbID common.UID, info *Info) int32 { return sceSharedFbBegin(fbID, info) }

//go:linkname sceSharedFbEnd sceSharedFbEnd
func sceSharedFbEnd(fbID common.UID) int32

func End(fbID common.UID) int32 { return sceSharedFbEnd(fbID) }

//go:linkname sceSharedFbGetInfo sceSharedFbGetInfo
func sceSharedFbGetInfo(fbID common.UID, info *Info) int32

func GetInfo(fbID common.UID, info *Info) int32 { return sceSharedFbGetInfo(fbID, info) }

//go:linkname sceSharedFbCreate sceSharedFbCreate
func sceSharedFbCreate(index int32, createParam *Create) common.UID

func CreateFn(index int32, createParam *Create) common.UID {
	return sceSharedFbCreate(index, createParam)
}

//go:linkname sceSharedFbGetShellRenderPort sceSharedFbGetShellRenderPort
func sceSharedFbGetShellRenderPort() int32

func GetShellRenderPort() int32 { return sceSharedFbGetShellRenderPort() }

//go:linkname sceSharedFbUpdateProcess sceSharedFbUpdateProcess
func sceSharedFbUpdateProcess() int32

func UpdateProcess() int32 { return sceSharedFbUpdateProcess() }

//go:linkname sceSharedFbUpdateProcessBegin sceSharedFbUpdateProcessBegin
func sceSharedFbUpdateProcessBegin(sharedFbID common.UID, renderInfo *RenderInfo, updateCount *uint32) int32

func UpdateProcessBegin(sharedFbID common.UID, renderInfo *RenderInfo, updateCount *uint32) int32 {
	return sceSharedFbUpdateProcessBegin(sharedFbID, renderInfo, updateCount)
}

//go:linkname sceSharedFbUpdateProcessEnd sceSharedFbUpdateProcessEnd
func sceSharedFbUpdateProcessEnd() int32

func UpdateProcessEnd() int32 { return sceSharedFbUpdateProcessEnd() }
