//go:build vita

// Generated from psp2/net/netctl.h.
package netctl

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/net"
)

const (
	InfoGetCnfName         InfoType = 1
	InfoGetDevice          InfoType = 2
	InfoGetEtherAddr       InfoType = 3
	InfoGetMTU             InfoType = 4
	InfoGetLink            InfoType = 5
	InfoGetBSSID           InfoType = 6
	InfoGetSSID            InfoType = 7
	InfoGetWifiSecurity    InfoType = 8
	InfoGetRssiDbm         InfoType = 9
	InfoGetRssiPercentage  InfoType = 10
	InfoGetChannel         InfoType = 11
	InfoGetIPConfig        InfoType = 12
	InfoGetDHCPHostname    InfoType = 13
	InfoGetPppoeAuthName   InfoType = 14
	InfoGetIPAddress       InfoType = 15
	InfoGetNetmask         InfoType = 0x10
	InfoGetDefaultRoute    InfoType = 0x11
	InfoGetPrimaryDNS      InfoType = 0x12
	InfoGetSecondaryDNS    InfoType = 0x13
	InfoGetHTTPProxyConfig InfoType = 0x14
	InfoGetHTTPProxyServer InfoType = 0x15
	InfoGetHTTPProxyPort   InfoType = 0x16
)

const (
	InfoConfigNameLenMax int32 = 0x40
	InfoSSIDLenMax       int32 = 0x20
)

// InfoType matches SceNetCtlInfoType from psp2/net/netctl.h.
type InfoType uint8

// State matches SceNetCtlState from psp2/net/netctl.h.
type State uint8

// Callback matches SceNetCtlCallback from psp2/net/netctl.h.
type Callback = unsafe.Pointer

// NatInfo matches SceNetCtlNatInfo from psp2/net/netctl.h.
type NatInfo struct {
	Size       uint32
	StunStatus int32
	NATType    int32
	MappedAddr net.InAddr
}

// AdhocPeerInfo matches SceNetCtlAdhocPeerInfo from psp2/net/netctl.h.
type AdhocPeerInfo struct {
	Next     *AdhocPeerInfo
	InetAddr net.InAddr
}

//go:linkname sceNetCtlCheckCallback sceNetCtlCheckCallback
func sceNetCtlCheckCallback() int32

func CheckCallback() int32 { return sceNetCtlCheckCallback() }

//go:linkname sceNetCtlInetGetResult sceNetCtlInetGetResult
func sceNetCtlInetGetResult(eventType int32, errorCode *int32) int32

func InetGetResult(eventType int32, errorCode *int32) int32 {
	return sceNetCtlInetGetResult(eventType, errorCode)
}

//go:linkname sceNetCtlAdhocGetResult sceNetCtlAdhocGetResult
func sceNetCtlAdhocGetResult(eventType int32, errorCode *int32) int32

func AdhocGetResult(eventType int32, errorCode *int32) int32 {
	return sceNetCtlAdhocGetResult(eventType, errorCode)
}

//go:linkname sceNetCtlGetNatInfo sceNetCtlGetNatInfo
func sceNetCtlGetNatInfo(natinfo *NatInfo) int32

func GetNatInfo(natinfo *NatInfo) int32 { return sceNetCtlGetNatInfo(natinfo) }

//go:linkname sceNetCtlInetRegisterCallback sceNetCtlInetRegisterCallback
func sceNetCtlInetRegisterCallback(func_ Callback, arg unsafe.Pointer, cid *int32) int32

func InetRegisterCallback(func_ Callback, arg unsafe.Pointer, cid *int32) int32 {
	return sceNetCtlInetRegisterCallback(func_, arg, cid)
}

//go:linkname sceNetCtlInetUnregisterCallback sceNetCtlInetUnregisterCallback
func sceNetCtlInetUnregisterCallback(cid int32) int32

func InetUnregisterCallback(cid int32) int32 { return sceNetCtlInetUnregisterCallback(cid) }

//go:linkname sceNetCtlAdhocRegisterCallback sceNetCtlAdhocRegisterCallback
func sceNetCtlAdhocRegisterCallback(func_ Callback, arg unsafe.Pointer, cid *int32) int32

func AdhocRegisterCallback(func_ Callback, arg unsafe.Pointer, cid *int32) int32 {
	return sceNetCtlAdhocRegisterCallback(func_, arg, cid)
}

//go:linkname sceNetCtlAdhocUnregisterCallback sceNetCtlAdhocUnregisterCallback
func sceNetCtlAdhocUnregisterCallback(cid int32) int32

func AdhocUnregisterCallback(cid int32) int32 { return sceNetCtlAdhocUnregisterCallback(cid) }

//go:linkname sceNetCtlAdhocGetState sceNetCtlAdhocGetState
func sceNetCtlAdhocGetState(state *int32) int32

func AdhocGetState(state *int32) int32 { return sceNetCtlAdhocGetState(state) }

//go:linkname sceNetCtlAdhocDisconnect sceNetCtlAdhocDisconnect
func sceNetCtlAdhocDisconnect() int32

func AdhocDisconnect() int32 { return sceNetCtlAdhocDisconnect() }

//go:linkname sceNetCtlAdhocGetPeerList sceNetCtlAdhocGetPeerList
func sceNetCtlAdhocGetPeerList(buflen *uint32, buf unsafe.Pointer) int32

func AdhocGetPeerList(buflen *uint32, buf unsafe.Pointer) int32 {
	return sceNetCtlAdhocGetPeerList(buflen, buf)
}

//go:linkname sceNetCtlAdhocGetInAddr sceNetCtlAdhocGetInAddr
func sceNetCtlAdhocGetInAddr(inaddr *net.InAddr) int32

func AdhocGetInAddr(inaddr *net.InAddr) int32 { return sceNetCtlAdhocGetInAddr(inaddr) }
