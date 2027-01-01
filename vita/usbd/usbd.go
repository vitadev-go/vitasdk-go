//go:build vita

// Generated from psp2/usbd.h.
package usbd

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// DeviceInfo matches SceUsbdDeviceInfo from psp2/usbd.h.
type DeviceInfo struct {
	Port      uint32
	DeviceNum uint32
	Unk3      uint32
}

// TransferData matches SceUsbdTransferData from psp2/usbd.h.
type TransferData struct {
	Pipe        uint32
	Data        unsafe.Pointer
	DataSize    uint32
	Transferred unsafe.Pointer
	Timeout     uint32
}

// ReceiveEvent matches SceUsbdReceiveEvent from psp2/usbd.h.
type ReceiveEvent struct {
	Unk0       uint32
	Unk1       uint32
	Unk2       uint32
	Unk3       uint32
	Unk4       uint32
	Unk5       uint32
	TransferID uint32
}

// TransferStatus matches SceUsbdTransferStatus from psp2/usbd.h.
type TransferStatus struct {
	Unk0 uint32
	Unk1 uint32
	Unk2 uint32
	Unk3 uint32
}

// IsochTransferStatus matches SceUsbdIsochTransferStatus from psp2/usbd.h.
type IsochTransferStatus struct {
	Unk0 uint32
	Unk1 uint32
	Unk2 *uintptr
	Unk3 uint32
}

// DevicePipe matches SceUsbdDevicePipe from psp2/usbd.h.
type DevicePipe struct {
	DeviceID uint32
	Unk1     uint32
	Unk2     uint32
	Unk3     uint32
	Unk4     uint32
	Unk5     uint32
}

// IsochTransfer matches SceUsbdIsochTransfer from psp2/usbd.h.
type IsochTransfer struct {
	Unk0 uint32
	Unk1 uint32
	Unk2 uint32
	Unk3 uint32
	Unk4 uint32
	Unk5 uint32
	Unk6 uint32
	Unk7 uint32
	Unk8 uint32
	Unk9 uint32
}

// AttachCompositeParam matches SceUsbdAttachCompositeParam from psp2/usbd.h.
type AttachCompositeParam struct {
	DriverID uint32
	Bus      uint32
	Device   uint32
	Unk3     uint32
	Unk4     uint32
}

//go:linkname sceUsbdInit sceUsbdInit
func sceUsbdInit(uid *common.UID) int32

func Init(uid *common.UID) int32 { return sceUsbdInit(uid) }

//go:linkname sceUsbdEnd sceUsbdEnd
func sceUsbdEnd(uid common.UID) int32

func End(uid common.UID) int32 { return sceUsbdEnd(uid) }

//go:linkname sceUsbdGetDeviceList sceUsbdGetDeviceList
func sceUsbdGetDeviceList(uid common.UID, num common.Size, info *DeviceInfo) int32

func GetDeviceList(uid common.UID, num common.Size, info *DeviceInfo) int32 {
	return sceUsbdGetDeviceList(uid, num, info)
}

//go:linkname sceUsbdGetDescriptorSize sceUsbdGetDescriptorSize
func sceUsbdGetDescriptorSize(uid common.UID, deviceID uint32) int32

func GetDescriptorSize(uid common.UID, deviceID uint32) int32 {
	return sceUsbdGetDescriptorSize(uid, deviceID)
}

//go:linkname sceUsbdGetDescriptor sceUsbdGetDescriptor
func sceUsbdGetDescriptor(uid common.UID, deviceID common.UID, descriptor *uint8, size common.Size) int32

func GetDescriptor(uid common.UID, deviceID common.UID, descriptor *uint8, size common.Size) int32 {
	return sceUsbdGetDescriptor(uid, deviceID, descriptor, size)
}

//go:linkname sceUsbdGetDeviceSpeed sceUsbdGetDeviceSpeed
func sceUsbdGetDeviceSpeed(uid common.UID, deviceID common.UID, speed *uint32) int32

func GetDeviceSpeed(uid common.UID, deviceID common.UID, speed *uint32) int32 {
	return sceUsbdGetDeviceSpeed(uid, deviceID, speed)
}

//go:linkname sceUsbdRegisterCallback sceUsbdRegisterCallback
func sceUsbdRegisterCallback(cbid common.UID, flag int32) int32

func RegisterCallback(cbid common.UID, flag int32) int32 { return sceUsbdRegisterCallback(cbid, flag) }

//go:linkname sceUsbdUnregisterCallback sceUsbdUnregisterCallback
func sceUsbdUnregisterCallback(cbid common.UID) int32

func UnregisterCallback(cbid common.UID) int32 { return sceUsbdUnregisterCallback(cbid) }

//go:linkname sceUsbdResetDevice sceUsbdResetDevice
func sceUsbdResetDevice(uid common.UID, deviceID common.UID) int32

func ResetDevice(uid common.UID, deviceID common.UID) int32 { return sceUsbdResetDevice(uid, deviceID) }

//go:linkname sceUsbdAttach sceUsbdAttach
func sceUsbdAttach(uid common.UID, driverID common.UID, bus uint32, device uint32) int32

func Attach(uid common.UID, driverID common.UID, bus uint32, device uint32) int32 {
	return sceUsbdAttach(uid, driverID, bus, device)
}

//go:linkname sceUsbdGetDeviceAddress sceUsbdGetDeviceAddress
func sceUsbdGetDeviceAddress(uid common.UID, deviceID common.UID, addr *DeviceAddress) int32

func GetDeviceAddress(uid common.UID, deviceID common.UID, addr *DeviceAddress) int32 {
	return sceUsbdGetDeviceAddress(uid, deviceID, addr)
}

//go:linkname sceUsbdGetTransferStatus sceUsbdGetTransferStatus
func sceUsbdGetTransferStatus(transferID common.UID, status *TransferStatus) int32

func GetTransferStatus(transferID common.UID, status *TransferStatus) int32 {
	return sceUsbdGetTransferStatus(transferID, status)
}

//go:linkname sceUsbdGetIsochTransferStatus sceUsbdGetIsochTransferStatus
func sceUsbdGetIsochTransferStatus(transferID common.UID, status *IsochTransferStatus) int32

func GetIsochTransferStatus(transferID common.UID, status *IsochTransferStatus) int32 {
	return sceUsbdGetIsochTransferStatus(transferID, status)
}

//go:linkname sceUsbdOpenPipe sceUsbdOpenPipe
func sceUsbdOpenPipe(uid common.UID, pipe *DevicePipe) common.UID

func OpenPipe(uid common.UID, pipe *DevicePipe) common.UID { return sceUsbdOpenPipe(uid, pipe) }

//go:linkname sceUsbdOpenDefaultPipe sceUsbdOpenDefaultPipe
func sceUsbdOpenDefaultPipe(uid common.UID, deviceID common.UID) common.UID

func OpenDefaultPipe(uid common.UID, deviceID common.UID) common.UID {
	return sceUsbdOpenDefaultPipe(uid, deviceID)
}

//go:linkname sceUsbdClosePipe sceUsbdClosePipe
func sceUsbdClosePipe(uid common.UID, pipeID common.UID) int32

func ClosePipe(uid common.UID, pipeID common.UID) int32 { return sceUsbdClosePipe(uid, pipeID) }

//go:linkname sceUsbdTransferData sceUsbdTransferData
func sceUsbdTransferData(uid common.UID, data *TransferData) common.UID

func TransferDataFn(uid common.UID, data *TransferData) common.UID {
	return sceUsbdTransferData(uid, data)
}

//go:linkname sceUsbdIsochTransferData sceUsbdIsochTransferData
func sceUsbdIsochTransferData(uid common.UID, pipeID common.UID, transfer *IsochTransfer) int32

func IsochTransferData(uid common.UID, pipeID common.UID, transfer *IsochTransfer) int32 {
	return sceUsbdIsochTransferData(uid, pipeID, transfer)
}

//go:linkname sceUsbdReceiveEvent sceUsbdReceiveEvent
func sceUsbdReceiveEvent(uid common.UID, event *ReceiveEvent) int32

func ReceiveEventFn(uid common.UID, event *ReceiveEvent) int32 {
	return sceUsbdReceiveEvent(uid, event)
}

//go:linkname sceUsbdRegisterLdd sceUsbdRegisterLdd
func sceUsbdRegisterLdd(uid common.UID, name *byte) common.UID

func RegisterLdd(uid common.UID, name *byte) common.UID { return sceUsbdRegisterLdd(uid, name) }

//go:linkname sceUsbdRegisterCompositeLdd sceUsbdRegisterCompositeLdd
func sceUsbdRegisterCompositeLdd(uid common.UID, name *byte) common.UID

func RegisterCompositeLdd(uid common.UID, name *byte) common.UID {
	return sceUsbdRegisterCompositeLdd(uid, name)
}

//go:linkname sceUsbdUnregisterLdd sceUsbdUnregisterLdd
func sceUsbdUnregisterLdd(uid common.UID, name *byte) int32

func UnregisterLdd(uid common.UID, name *byte) int32 { return sceUsbdUnregisterLdd(uid, name) }

//go:linkname sceUsbdAttachCompositeLdd sceUsbdAttachCompositeLdd
func sceUsbdAttachCompositeLdd(uid common.UID, param *AttachCompositeParam) int32

func AttachCompositeLdd(uid common.UID, param *AttachCompositeParam) int32 {
	return sceUsbdAttachCompositeLdd(uid, param)
}
