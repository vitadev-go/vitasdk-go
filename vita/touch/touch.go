//go:build vita

// Generated from psp2/touch.h.
package touch

import (
	_ "unsafe"
)

const (
	ErrorInvalidArg   ErrorCode = 0x80350001
	ErrorPrivRequired ErrorCode = 0x80350002
	ErrorFatal        ErrorCode = 0x803500ff
)

const (
	PortFront  PortType = 0
	PortBack   PortType = 1
	PortMaxNum PortType = 2
)

const (
	SamplingStateStop  SamplingState = 0
	SamplingStateStart SamplingState = 1
)

const (
	ReportInfoHideUpperLayer ReportInfo = 1
)

const (
	MaxReport int32 = 8
)

// ErrorCode matches SceTouchErrorCode from psp2/touch.h.
type ErrorCode uint32

// PortType matches SceTouchPortType from psp2/touch.h.
type PortType uint8

// SamplingState matches SceTouchSamplingState from psp2/touch.h.
type SamplingState uint8

// ReportInfo matches SceTouchReportInfo from psp2/touch.h.
type ReportInfo uint8

// PanelInfo matches SceTouchPanelInfo from psp2/touch.h.
type PanelInfo struct {
	MinAaX   int16
	MinAaY   int16
	MaxAaX   int16
	MaxAaY   int16
	MinDispX int16
	MinDispY int16
	MaxDispX int16
	MaxDispY int16
	MinForce uint8
	MaxForce uint8
	Reserved [30]uint8
}

// Report matches SceTouchReport from psp2/touch.h.
type Report struct {
	ID       uint8
	Force    uint8
	X        int16
	Y        int16
	Reserved [8]uint8
	Info     uint16
}

// Data matches SceTouchData from psp2/touch.h.
type Data struct {
	TimeStamp uint64
	Status    uint32
	ReportNum uint32
	Report    [8]Report
}

//go:linkname sceTouchGetPanelInfo sceTouchGetPanelInfo
func sceTouchGetPanelInfo(port uint32, pPanelInfo *PanelInfo) int32

func GetPanelInfo(port uint32, pPanelInfo *PanelInfo) int32 {
	return sceTouchGetPanelInfo(port, pPanelInfo)
}

//go:linkname sceTouchRead sceTouchRead
func sceTouchRead(port uint32, pData *Data, nBufs uint32) int32

func Read(port uint32, pData *Data, nBufs uint32) int32 { return sceTouchRead(port, pData, nBufs) }

//go:linkname sceTouchPeek sceTouchPeek
func sceTouchPeek(port uint32, pData *Data, nBufs uint32) int32

func Peek(port uint32, pData *Data, nBufs uint32) int32 { return sceTouchPeek(port, pData, nBufs) }

//go:linkname sceTouchSetSamplingState sceTouchSetSamplingState
func sceTouchSetSamplingState(port uint32, state SamplingState) int32

func SetSamplingState(port uint32, state SamplingState) int32 {
	return sceTouchSetSamplingState(port, state)
}

//go:linkname sceTouchGetSamplingState sceTouchGetSamplingState
func sceTouchGetSamplingState(port uint32, pState *SamplingState) int32

func GetSamplingState(port uint32, pState *SamplingState) int32 {
	return sceTouchGetSamplingState(port, pState)
}

//go:linkname sceTouchEnableTouchForce sceTouchEnableTouchForce
func sceTouchEnableTouchForce(port uint32) int32

func EnableTouchForce(port uint32) int32 { return sceTouchEnableTouchForce(port) }

//go:linkname sceTouchDisableTouchForce sceTouchDisableTouchForce
func sceTouchDisableTouchForce(port uint32) int32

func DisableTouchForce(port uint32) int32 { return sceTouchDisableTouchForce(port) }

//go:linkname sceTouchGetDeviceInfo sceTouchGetDeviceInfo
func sceTouchGetDeviceInfo(portType uint32, info *DeviceInfo) int32

func GetDeviceInfo(portType uint32, info *DeviceInfo) int32 {
	return sceTouchGetDeviceInfo(portType, info)
}
