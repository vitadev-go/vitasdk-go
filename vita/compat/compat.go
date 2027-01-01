//go:build vita

// Generated from psp2/compat.h.
package compat

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
	"github.com/vitadev-go/vitasdk-go/vita/io"
	"github.com/vitadev-go/vitasdk-go/vita/rtc"
)

const (
	CacheNone       CacheMode = 0
	CacheInvalidate CacheMode = 1
	CacheWriteback  CacheMode = 2
)

const (
	PeripheralPowerIsSuspendRequired   PeripheralMode = 1
	PeripheralPowerGetBatteryLifetime  PeripheralMode = 2
	PeripheralPowerGetBatteryPercent   PeripheralMode = 3
	PeripheralHpremoteIsHeadphoneExist PeripheralMode = 4
)

// CacheMode matches SceCompatCacheMode from psp2/compat.h.
type CacheMode uint8

// PeripheralMode matches SceCompatPeripheralMode from psp2/compat.h.
type PeripheralMode uint8

// Cdram matches SceCompatCdram from psp2/compat.h.
type Cdram struct {
	CachedCDRAM   unsafe.Pointer
	UncachedCDRAM unsafe.Pointer
}

// CtrlDataPsp matches SceCtrlDataPsp from psp2/compat.h.
type CtrlDataPsp struct {
	TimeStamp uint32
	Buttons   uint32
	Lx        uint8
	Ly        uint8
	Rx        uint8
	Ry        uint8
	Rsrv      [4]uint8
}

//go:linkname sceCompatInitEx sceCompatInitEx
func sceCompatInitEx(unk int32) int32

func InitEx(unk int32) int32 { return sceCompatInitEx(unk) }

//go:linkname sceCompatUninit sceCompatUninit
func sceCompatUninit() int32

func Uninit() int32 { return sceCompatUninit() }

//go:linkname sceCompatStart sceCompatStart
func sceCompatStart() int32

func Start() int32 { return sceCompatStart() }

//go:linkname sceCompatStop sceCompatStop
func sceCompatStop() int32

func Stop() int32 { return sceCompatStop() }

//go:linkname sceCompatAllocCdramWithHole sceCompatAllocCdramWithHole
func sceCompatAllocCdramWithHole(cdram *Cdram) int32

func AllocCdramWithHole(cdram *Cdram) int32 { return sceCompatAllocCdramWithHole(cdram) }

//go:linkname sceCompatFrameBufferInit sceCompatFrameBufferInit
func sceCompatFrameBufferInit(framebuffer unsafe.Pointer) int32

func FrameBufferInit(framebuffer unsafe.Pointer) int32 { return sceCompatFrameBufferInit(framebuffer) }

//go:linkname sceCompatSetSuspendSema sceCompatSetSuspendSema
func sceCompatSetSuspendSema(semaid1 common.UID, semaid2 common.UID) int32

func SetSuspendSema(semaid1 common.UID, semaid2 common.UID) int32 {
	return sceCompatSetSuspendSema(semaid1, semaid2)
}

//go:linkname sceCompatSuspendResume sceCompatSuspendResume
func sceCompatSuspendResume(unk int32) int32

func SuspendResume(unk int32) int32 { return sceCompatSuspendResume(unk) }

//go:linkname sceCompatCache sceCompatCache
func sceCompatCache(mode int32, addr unsafe.Pointer, size common.Size) int32

func Cache(mode int32, addr unsafe.Pointer, size common.Size) int32 {
	return sceCompatCache(mode, addr, size)
}

//go:linkname sceCompatWaitSpecialRequest sceCompatWaitSpecialRequest
func sceCompatWaitSpecialRequest(unk int32) int32

func WaitSpecialRequest(unk int32) int32 { return sceCompatWaitSpecialRequest(unk) }

//go:linkname sceCompatInterrupt sceCompatInterrupt
func sceCompatInterrupt(intrCode int32) int32

func Interrupt(intrCode int32) int32 { return sceCompatInterrupt(intrCode) }

//go:linkname sceCompatLCDCSync sceCompatLCDCSync
func sceCompatLCDCSync() int32

func LCDCSync() int32 { return sceCompatLCDCSync() }

//go:linkname sceCompatGetPrimaryHead sceCompatGetPrimaryHead
func sceCompatGetPrimaryHead() int32

func GetPrimaryHead() int32 { return sceCompatGetPrimaryHead() }

//go:linkname sceCompatGetPeripheralState sceCompatGetPeripheralState
func sceCompatGetPeripheralState(mode int32) int32

func GetPeripheralState(mode int32) int32 { return sceCompatGetPeripheralState(mode) }

//go:linkname sceCompatGetStatus sceCompatGetStatus
func sceCompatGetStatus() int32

func GetStatus() int32 { return sceCompatGetStatus() }

//go:linkname sceCompatGetUpdateState sceCompatGetUpdateState
func sceCompatGetUpdateState() int32

func GetUpdateState() int32 { return sceCompatGetUpdateState() }

//go:linkname sceCompatSetUpdateState sceCompatSetUpdateState
func sceCompatSetUpdateState(state int32) int32

func SetUpdateState(state int32) int32 { return sceCompatSetUpdateState(state) }

//go:linkname sceCompatSetDisplayConfig sceCompatSetDisplayConfig
func sceCompatSetDisplayConfig(unk0 int32, unk1 int32) int32

func SetDisplayConfig(unk0 int32, unk1 int32) int32 { return sceCompatSetDisplayConfig(unk0, unk1) }

//go:linkname sceCompatSetRif sceCompatSetRif
func sceCompatSetRif(rif *byte) int32

func SetRif(rif *byte) int32 { return sceCompatSetRif(rif) }

//go:linkname sceCompatGetPspSystemSoftwareVersion sceCompatGetPspSystemSoftwareVersion
func sceCompatGetPspSystemSoftwareVersion() int32

func GetPspSystemSoftwareVersion() int32 { return sceCompatGetPspSystemSoftwareVersion() }

//go:linkname sceCompatAvailableColorSpaceSetting sceCompatAvailableColorSpaceSetting
func sceCompatAvailableColorSpaceSetting() int32

func AvailableColorSpaceSetting() int32 { return sceCompatAvailableColorSpaceSetting() }

//go:linkname sceCompatCheckPocketStation sceCompatCheckPocketStation
func sceCompatCheckPocketStation() int32

func CheckPocketStation() int32 { return sceCompatCheckPocketStation() }

//go:linkname sceCompatIsPocketStationTitle sceCompatIsPocketStationTitle
func sceCompatIsPocketStationTitle() int32

func IsPocketStationTitle() int32 { return sceCompatIsPocketStationTitle() }

//go:linkname sceCompatWaitAndGetRequest sceCompatWaitAndGetRequest
func sceCompatWaitAndGetRequest(mode int32, id int32) int32

func WaitAndGetRequest(mode int32, id int32) int32 { return sceCompatWaitAndGetRequest(mode, id) }

//go:linkname sceCompatReadShared32 sceCompatReadShared32
func sceCompatReadShared32(location int32, value *int32) int32

func ReadShared32(location int32, value *int32) int32 { return sceCompatReadShared32(location, value) }

//go:linkname sceCompatWriteShared32 sceCompatWriteShared32
func sceCompatWriteShared32(location int32, value int32) int32

func WriteShared32(location int32, value int32) int32 { return sceCompatWriteShared32(location, value) }

//go:linkname sceCompatWriteSharedCtrl sceCompatWriteSharedCtrl
func sceCompatWriteSharedCtrl(padData *CtrlDataPsp) int32

func WriteSharedCtrl(padData *CtrlDataPsp) int32 { return sceCompatWriteSharedCtrl(padData) }

//go:linkname sceCompatGetTitleList sceCompatGetTitleList
func sceCompatGetTitleList(buf unsafe.Pointer, length common.Size) int32

func GetTitleList(buf unsafe.Pointer, length common.Size) int32 {
	return sceCompatGetTitleList(buf, length)
}

//go:linkname sceCompatGetDevInf sceCompatGetDevInf
func sceCompatGetDevInf(info *io.DevInfo) int32

func GetDevInf(info *io.DevInfo) int32 { return sceCompatGetDevInf(info) }

//go:linkname sceCompatGetCurrentSecureTick sceCompatGetCurrentSecureTick
func sceCompatGetCurrentSecureTick(tick *rtc.Tick) int32

func GetCurrentSecureTick(tick *rtc.Tick) int32 { return sceCompatGetCurrentSecureTick(tick) }

//go:linkname sceCompatDatRead sceCompatDatRead
func sceCompatDatRead(index uint32, offset uint32, buffer unsafe.Pointer, size common.Size) int32

func DatRead(index uint32, offset uint32, buffer unsafe.Pointer, size common.Size) int32 {
	return sceCompatDatRead(index, offset, buffer, size)
}

//go:linkname sceCompatIdStorageLookup sceCompatIdStorageLookup
func sceCompatIdStorageLookup(key uint16, offset uint32, buffer unsafe.Pointer, size common.Size) int32

func IdStorageLookup(key uint16, offset uint32, buffer unsafe.Pointer, size common.Size) int32 {
	return sceCompatIdStorageLookup(key, offset, buffer, size)
}
