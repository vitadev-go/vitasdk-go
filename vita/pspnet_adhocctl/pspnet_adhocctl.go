//go:build vita

// Generated from psp2/pspnet_adhocctl.h.
package pspnet_adhocctl

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/net"
)

const (
	ErrorNetAdhocctlInvalidArg         ErrorCode = 0x80410b04
	ErrorNetAdhocctlAlreadyInitialized ErrorCode = 0x80410b07
	ErrorNetAdhocctlNotInitialized     ErrorCode = 0x80410b08
)

const (
	AdhoctypeProductID AdhocType = 0
	AdhoctypeReserved  AdhocType = 1
	AdhoctypeSystem    AdhocType = 2
)

const (
	AdhocidLen   int32 = 9
	GroupnameLen int32 = 8
	NicknameLen  int32 = 0x80
	BSSIDLen     int32 = 6
)

// ErrorCode matches ScePspnetAdhocctlErrorCode from psp2/pspnet_adhocctl.h.
type ErrorCode uint32

// AdhocType matches ScePspnetAdhocctlAdhocType from psp2/pspnet_adhocctl.h.
type AdhocType uint8

// AdhocId matches SceNetAdhocctlAdhocId from psp2/pspnet_adhocctl.h.
type AdhocId struct {
	Type    int32
	Data    [9]int8
	Padding [3]uint8
}

// GroupName matches SceNetAdhocctlGroupName from psp2/pspnet_adhocctl.h.
type GroupName struct {
	Data [8]int8
}

// Nickname matches SceNetAdhocctlNickname from psp2/pspnet_adhocctl.h.
type Nickname struct {
	Data [128]int8
}

// PeerInfo matches SceNetAdhocctlPeerInfo from psp2/pspnet_adhocctl.h.
type PeerInfo struct {
	Next     *PeerInfo
	Nickname Nickname
	MacAddr  net.EtherAddr
	Padding  [6]uint8
	LastRecv uint64
}

// BSSId matches SceNetAdhocctlBSSId from psp2/pspnet_adhocctl.h.
type BSSId struct {
	Data    [6]uint8
	Padding [2]uint8
}

// Parameter matches SceNetAdhocctlParameter from psp2/pspnet_adhocctl.h.
type Parameter struct {
	Channel   int32
	GroupName GroupName
	Nickname  Nickname
	BSSID     BSSId
}

//go:linkname sceNetAdhocctlInit sceNetAdhocctlInit
func sceNetAdhocctlInit(adhocId *AdhocId) int32

func Init(adhocId *AdhocId) int32 { return sceNetAdhocctlInit(adhocId) }

//go:linkname sceNetAdhocctlTerm sceNetAdhocctlTerm
func sceNetAdhocctlTerm() int32

func Term() int32 { return sceNetAdhocctlTerm() }

//go:linkname sceNetAdhocctlGetAdhocId sceNetAdhocctlGetAdhocId
func sceNetAdhocctlGetAdhocId(adhocId *AdhocId) int32

func GetAdhocId(adhocId *AdhocId) int32 { return sceNetAdhocctlGetAdhocId(adhocId) }

//go:linkname sceNetAdhocctlGetPeerList sceNetAdhocctlGetPeerList
func sceNetAdhocctlGetPeerList(buflen *int32, buf unsafe.Pointer) int32

func GetPeerList(buflen *int32, buf unsafe.Pointer) int32 {
	return sceNetAdhocctlGetPeerList(buflen, buf)
}

//go:linkname sceNetAdhocctlGetPeerInfo sceNetAdhocctlGetPeerInfo
func sceNetAdhocctlGetPeerInfo(addr *net.EtherAddr, size int32, peerInfo *PeerInfo) int32

func GetPeerInfo(addr *net.EtherAddr, size int32, peerInfo *PeerInfo) int32 {
	return sceNetAdhocctlGetPeerInfo(addr, size, peerInfo)
}

//go:linkname sceNetAdhocctlGetAddrByName sceNetAdhocctlGetAddrByName
func sceNetAdhocctlGetAddrByName(nickname *Nickname, buflen *int32, buf unsafe.Pointer) int32

func GetAddrByName(nickname *Nickname, buflen *int32, buf unsafe.Pointer) int32 {
	return sceNetAdhocctlGetAddrByName(nickname, buflen, buf)
}

//go:linkname sceNetAdhocctlGetNameByAddr sceNetAdhocctlGetNameByAddr
func sceNetAdhocctlGetNameByAddr(addr *net.EtherAddr, nickname *Nickname) int32

func GetNameByAddr(addr *net.EtherAddr, nickname *Nickname) int32 {
	return sceNetAdhocctlGetNameByAddr(addr, nickname)
}

//go:linkname sceNetAdhocctlGetParameter sceNetAdhocctlGetParameter
func sceNetAdhocctlGetParameter(parameter *Parameter) int32

func GetParameter(parameter *Parameter) int32 { return sceNetAdhocctlGetParameter(parameter) }

//go:linkname sceNetAdhocctlGetEtherAddr sceNetAdhocctlGetEtherAddr
func sceNetAdhocctlGetEtherAddr(addr *net.EtherAddr) int32

func GetEtherAddr(addr *net.EtherAddr) int32 { return sceNetAdhocctlGetEtherAddr(addr) }
