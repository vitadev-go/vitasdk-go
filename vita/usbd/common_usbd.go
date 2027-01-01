//go:build vita

// Generated from psp2common/usbd.h.
package usbd

const (
	ErrorNotInitialized     ErrorCode = 0x80240001
	ErrorAlreadyInitialized ErrorCode = 0x80240002
	ErrorInvalidParam       ErrorCode = 0x80240003
	ErrorPipeNotFound       ErrorCode = 0x80240004
	ErrorNoMemory           ErrorCode = 0x80240005
	ErrorDeviceNotFound     ErrorCode = 0x80240006
	Error80240007           ErrorCode = 0x80240007
	Error80240009           ErrorCode = 0x80240009
	Error8024000a           ErrorCode = 0x8024000a
	ErrorFatal              ErrorCode = 0x802400ff
)

const (
	DescriptorDevice          DescriptorType = 1
	DescriptorConfiguration   DescriptorType = 2
	DescriptorString          DescriptorType = 3
	DescriptorInterface       DescriptorType = 4
	DescriptorEndpoint        DescriptorType = 5
	DescriptorDeviceQualifier DescriptorType = 6
	DescriptorOtherSpeed      DescriptorType = 7
	DescriptorInterfacePower  DescriptorType = 8
	DescriptorOtg             DescriptorType = 9
	DescriptorHID             DescriptorType = 0x21
	DescriptorReport          DescriptorType = 0x22
)

const (
	ClassPerInterface               int32 = 0
	ClassAudio                      int32 = 1
	ClassCommunications             int32 = 2
	ClassHID                        int32 = 3
	ClassMonitor                    int32 = 4
	ClassPhysical                   int32 = 5
	ClassPower                      int32 = 6
	ClassPrinter                    int32 = 7
	ClassStorage                    int32 = 8
	ClassHub                        int32 = 9
	ClassData                       int32 = 10
	ClassVendorSpecific             int32 = 0xff
	ConfigurationReservedZero       int32 = 0x1f
	ConfigurationRemoteWakeup       int32 = 0x20
	ConfigurationSelfPowered        int32 = 0x40
	ConfigurationReservedOne        int32 = 0x80
	EndpointTransferTypeBits        int32 = 3
	EndpointTransferTypeShift       int32 = 0
	EndpointTransferTypeControl     int32 = 0
	EndpointTransferTypeIsochronous int32 = 1
	EndpointTransferTypeBulk        int32 = 2
	EndpointTransferTypeInterrupt   int32 = 3
	EndpointNumberBits              int32 = 0x1f
	EndpointNumberShift             int32 = 0
	EndpointDirectionBits           int32 = 0x80
	EndpointDirectionShift          int32 = 7
	EndpointDirectionOut            int32 = 0
	EndpointDirectionIn             int32 = 0x80
)

// ErrorCode matches SceUsbdErrorCode from psp2common/usbd.h.
type ErrorCode uint32

// DescriptorType matches SceUsbdDescriptorType from psp2common/usbd.h.
type DescriptorType uint8

// DeviceDescriptor matches SceUsbdDeviceDescriptor from psp2common/usbd.h.
type DeviceDescriptor struct {
	BLength            uint8
	BDescriptorType    uint8
	BcdUSB             uint16
	BDeviceClass       uint8
	BDeviceSubclass    uint8
	BDeviceProtocol    uint8
	BMaxPacketSize0    uint8
	IdVendor           uint16
	IdProduct          uint16
	BcdDevice          uint16
	IManufacturer      uint8
	IProduct           uint8
	ISerialNumber      uint8
	BNumConfigurations uint8
}

// ConfigurationDescriptor matches SceUsbdConfigurationDescriptor from psp2common/usbd.h.
type ConfigurationDescriptor struct {
	BLength             uint8
	BDescriptorType     uint8
	WTotalLength        uint16
	BNumInterfaces      uint8
	BConfigurationValue uint8
	IConfiguration      uint8
	BmAttributes        uint8
	MaxPower            uint8
}

// InterfaceDescriptor matches SceUsbdInterfaceDescriptor from psp2common/usbd.h.
type InterfaceDescriptor struct {
	BLength            uint8
	BDescriptorType    uint8
	BInterfaceNumber   uint8
	BAlternateSetting  uint8
	BNumEndpoints      uint8
	BInterfaceClass    uint8
	BInterfaceSubclass uint8
	BInterfaceProtocol uint8
	IInterface         uint8
}

// EndpointDescriptor matches SceUsbdEndpointDescriptor from psp2common/usbd.h.
type EndpointDescriptor struct {
	BLength          uint8
	BDescriptorType  uint8
	BEndpointAddress uint8
	BmAttributes     uint8
	WMaxPacketSize   uint16
	BInterval        uint8
}

// StringDescriptor matches SceUsbdStringDescriptor from psp2common/usbd.h.
type StringDescriptor struct {
	BLength         uint8
	BDescriptorType uint8
	BString         [0]uint8
}

// HidSubDescriptorInfo matches SceUsbdHidSubDescriptorInfo from psp2common/usbd.h.
type HidSubDescriptorInfo struct {
	BDescriptorType    uint8
	WDescriptorLength0 uint8
	WDescriptorLength1 uint8
}

// HidDescriptor matches SceUsbdHidDescriptor from psp2common/usbd.h.
type HidDescriptor struct {
	BLength           uint8
	BDescriptorType   uint8
	BcdHID0           uint8
	BcdHID1           uint8
	BCountryCode      uint8
	BNumDescriptors   uint8
	SubDescriptorInfo [0]HidSubDescriptorInfo
}

// DeviceAddress matches SceUsbdDeviceAddress from psp2common/usbd.h.
type DeviceAddress struct {
	Unk0 uint32
	Unk1 uint16
}
