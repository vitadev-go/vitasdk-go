//go:build vita

// Package net provides Go bindings for the Vita SceNet APIs.
package net

import "unsafe"

const (
	AFInet       int32 = 2
	SocketStream int32 = 1
	SocketDgram  int32 = 2
	IPProtoTCP   int32 = 6
	IPProtoUDP   int32 = 17
)

type InitParam struct {
	Memory unsafe.Pointer
	Size   int32
	Flags  int32
}

type InAddr struct {
	Address uint32
}

// ResolverParam matches SceNetResolverParam. Function pointers are represented
// as unsafe.Pointer because TinyGo does not expose C function pointer types.
type ResolverParam struct {
	Allocate unsafe.Pointer
	Free     unsafe.Pointer
	User     unsafe.Pointer
}

type SockaddrIn struct {
	Length  uint8
	Family  uint8
	Port    uint16
	Address InAddr
	VPort   uint16
	Zero    [6]byte
}

//go:linkname sceNetInit sceNetInit
func sceNetInit(param *InitParam) int32

//go:linkname sceNetTerm sceNetTerm
func sceNetTerm() int32

//go:linkname sceNetResolverCreate sceNetResolverCreate
func sceNetResolverCreate(name *byte, param *ResolverParam, flags int32) int32

//go:linkname sceNetResolverStartNtoa sceNetResolverStartNtoa
//go:noescape
func sceNetResolverStartNtoa(id int32, hostname *byte, addr *InAddr, timeout int32, retry int32, flags int32) int32

//go:linkname sceNetResolverDestroy sceNetResolverDestroy
func sceNetResolverDestroy(id int32) int32

//go:linkname sceNetSocket sceNetSocket
func sceNetSocket(name *byte, domain int32, stype int32, protocol int32) int32

//go:linkname sceNetBind sceNetBind
//go:noescape
func sceNetBind(fd int32, addr *SockaddrIn, addrlen uint32) int32

//go:linkname sceNetConnect sceNetConnect
//go:noescape
func sceNetConnect(fd int32, addr *SockaddrIn, addrlen uint32) int32

//go:linkname sceNetListen sceNetListen
func sceNetListen(fd int32, backlog int32) int32

//go:linkname sceNetAccept sceNetAccept
//go:noescape
func sceNetAccept(fd int32, addr *SockaddrIn, addrlen *uint32) int32

//go:linkname sceNetSend sceNetSend
//go:noescape
func sceNetSend(fd int32, buf unsafe.Pointer, size uint32, flags int32) int32

//go:linkname sceNetRecv sceNetRecv
//go:noescape
func sceNetRecv(fd int32, buf unsafe.Pointer, size uint32, flags int32) int32

//go:linkname sceNetSocketClose sceNetSocketClose
func sceNetSocketClose(fd int32) int32

//go:linkname sceNetSetsockopt sceNetSetsockopt
//go:noescape
func sceNetSetsockopt(fd int32, level int32, opt int32, value unsafe.Pointer, size uint32) int32

func Init(param *InitParam) int32 { return sceNetInit(param) }
func Term() int32                 { return sceNetTerm() }
func ResolverCreate(name *byte, param *ResolverParam, flags int32) int32 {
	return sceNetResolverCreate(name, param, flags)
}
func ResolverStartNtoa(id int32, hostname *byte, addr *InAddr, timeout, retry, flags int32) int32 {
	return sceNetResolverStartNtoa(id, hostname, addr, timeout, retry, flags)
}
func ResolverDestroy(id int32) int32 { return sceNetResolverDestroy(id) }
func Socket(name *byte, domain, stype, protocol int32) int32 {
	return sceNetSocket(name, domain, stype, protocol)
}
func Bind(fd int32, addr *SockaddrIn, addrlen uint32) int32 {
	return sceNetBind(fd, addr, addrlen)
}
func Connect(fd int32, addr *SockaddrIn, addrlen uint32) int32 {
	return sceNetConnect(fd, addr, addrlen)
}
func Listen(fd, backlog int32) int32 { return sceNetListen(fd, backlog) }
func Accept(fd int32, addr *SockaddrIn, addrlen *uint32) int32 {
	return sceNetAccept(fd, addr, addrlen)
}
func Send(fd int32, buf unsafe.Pointer, size uint32, flags int32) int32 {
	return sceNetSend(fd, buf, size, flags)
}
func Recv(fd int32, buf unsafe.Pointer, size uint32, flags int32) int32 {
	return sceNetRecv(fd, buf, size, flags)
}
func SocketClose(fd int32) int32 { return sceNetSocketClose(fd) }
func Setsockopt(fd, level, opt int32, value unsafe.Pointer, size uint32) int32 {
	return sceNetSetsockopt(fd, level, opt, value, size)
}

type EmulationData struct {
	DropRate            uint16
	DropDuration        uint16
	PassDuration        uint16
	DelayTime           uint16
	DelayJitter         uint16
	OrderRate           uint16
	OrderDelayTime      uint16
	DuplicationRate     uint16
	BPSLimit            uint32
	LowerSizeLimit      uint16
	UpperSizeLimit      uint16
	SystemPolicyPattern uint32
	GamePolicyPattern   uint32
	PolicyFlags         [64]uint16
	Reserved            [64]byte
}

type EmulationParam struct {
	Version        uint16
	OptionNumber   uint16
	CurrentVersion uint16
	Result         uint16
	Flags          uint32
	Reserved1      uint32
	Send           EmulationData
	Recv           EmulationData
	Seed           uint32
	Reserved       [44]byte
}

type EpollData struct{ Value uint64 }
type FdSet struct{ Bits [32]uint32 }
type EpollEvent struct {
	Events   uint32
	Reserved uint32
	System   [4]uint32
	Data     EpollData
}
type EpollDataExt struct {
	ID  int32
	U32 uint32
}

type EtherAddr struct{ Data [6]byte }
type DNSInfo struct{ Addresses [2]InAddr }
type Linger struct{ OnOff, Linger int32 }
type Sockaddr struct {
	Length uint8
	Family uint8
	Data   [14]byte
}
type Iovec struct {
	Base unsafe.Pointer
	Len  uint32
}
type Msghdr struct {
	Name       unsafe.Pointer
	NameLen    uint32
	IOV        *Iovec
	IOVLen     int32
	Control    unsafe.Pointer
	ControlLen uint32
	Flags      int32
}
type SockInfo struct {
	Name            [32]byte
	PID             int32
	Socket          int32
	SocketType      int8
	Policy          int8
	Reserved16      int16
	RecvQueueLength int32
	SendQueueLength int32
	LocalAddress    InAddr
	RemoteAddress   InAddr
	LocalPort       uint16
	RemotePort      uint16
	LocalVPort      uint16
	RemoteVPort     uint16
	State           int32
	Flags           int32
	Reserved        [8]int32
}
type StatisticsInfo struct {
	KernelMemFreeSize int32
	KernelMemFreeMin  int32
	PacketCount       int32
	PacketQoSCount    int32
	LibnetMemFreeSize int32
	LibnetMemFreeMin  int32
}
type IPHeader struct {
	VersionHeader uint16
	TOS           uint8
	Length        uint16
	ID            uint16
	Offset        uint16
	TTL           uint8
	Protocol      uint8
	Checksum      uint16
	Source        InAddr
	Destination   InAddr
}
type ICMPHeader struct {
	Type     uint8
	Code     uint8
	Checksum uint16
	Data     uint32
}

const (
	ResolverInternal       int32 = 220
	ResolverBusy           int32 = 221
	ResolverNoSpace        int32 = 222
	ResolverPacket         int32 = 223
	ResolverReserved224    int32 = 224
	ResolverNoDNS          int32 = 225
	ResolverTimedOut       int32 = 226
	ResolverNoSupport      int32 = 227
	ResolverFormat         int32 = 228
	ResolverServerFailure  int32 = 229
	ResolverNoHost         int32 = 230
	ResolverNotImplemented int32 = 231
	ResolverServerRefused  int32 = 232
	ResolverNoRecord       int32 = 233
	ResolverAlignment      int32 = 234
)

const (
	DumpPeek                    int32 = 0x10
	DumpDontWait                int32 = 0x20
	DumpOverflow                int32 = 0x40
	DumpAbortFlagPreservation   int32 = 1
	EpollIn                     int32 = 1
	EpollOut                    int32 = 2
	EpollErr                    int32 = 8
	EpollHup                    int32 = 16
	EpollDescID                 int32 = 0x10000
	EpollCtlAdd                 int32 = 1
	EpollCtlMod                 int32 = 2
	EpollCtlDel                 int32 = 3
	ResolverAsync               int32 = 1
	ResolverStartNtoaDisableIP  int32 = 0x10000
	ResolverAbortNtoa           int32 = 1
	ResolverAbortAton           int32 = 2
	SocketAbortRecvPreservation int32 = 1
	SocketAbortSendPreservation int32 = 2
	ShutdownRead                int32 = 0
	ShutdownWrite               int32 = 1
	ShutdownReadWrite           int32 = 2
	SocketRaw                   int32 = 3
	SocketDgramP2P              int32 = 6
	SocketStreamP2P             int32 = 10
	MessagePeek                 int32 = 2
	MessageWaitAll              int32 = 0x40
	MessageDontWait             int32 = 0x80
	MessageUseCrypto            int32 = 0x400
	MessageUseSignature         int32 = 0x800
	SocketOptionReuseAddr       int32 = 4
	SocketOptionKeepAlive       int32 = 8
	SocketOptionBroadcast       int32 = 0x20
	SocketOptionLinger          int32 = 0x80
	SocketOptionReusePort       int32 = 0x200
	SocketOptionSendBuffer      int32 = 0x1001
	SocketOptionRecvBuffer      int32 = 0x1002
	SocketOptionSendTimeout     int32 = 0x1005
	SocketOptionRecvTimeout     int32 = 0x1006
	SocketOptionError           int32 = 0x1007
	SocketOptionType            int32 = 0x1008
	SocketOptionNonBlocking     int32 = 0x1100
	ProtocolIP                  int32 = 0
	ProtocolICMP                int32 = 1
	ProtocolIGMP                int32 = 2
	SOLSocket                   int32 = 0xFFFF
	ResolverPort                int32 = 53
	ResolverHostnameLenMax      int32 = 255
	DebugNameLenMax             int32 = 31
)

//go:linkname sceNetShowIfconfig sceNetShowIfconfig
func sceNetShowIfconfig(p unsafe.Pointer, b int32) int32

//go:linkname sceNetShowRoute sceNetShowRoute
func sceNetShowRoute() int32

//go:linkname sceNetShowNetstat sceNetShowNetstat
func sceNetShowNetstat() int32

//go:linkname sceNetEmulationSet sceNetEmulationSet
func sceNetEmulationSet(param *EmulationParam, flags int32) int32

//go:linkname sceNetEmulationGet sceNetEmulationGet
func sceNetEmulationGet(param *EmulationParam, flags int32) int32

//go:linkname sceNetResolverStartAton sceNetResolverStartAton
//go:noescape
func sceNetResolverStartAton(id int32, addr *InAddr, hostname *byte, length, timeout, retry, flags int32) int32

//go:linkname sceNetResolverGetError sceNetResolverGetError
func sceNetResolverGetError(id int32, result *int32) int32

//go:linkname sceNetResolverAbort sceNetResolverAbort
func sceNetResolverAbort(id, flags int32) int32

//go:linkname sceNetDumpCreate sceNetDumpCreate
func sceNetDumpCreate(name *byte, length, flags int32) int32

//go:linkname sceNetDumpRead sceNetDumpRead
//go:noescape
func sceNetDumpRead(id int32, buf unsafe.Pointer, length int32, flags *int32) int32

//go:linkname sceNetDumpDestroy sceNetDumpDestroy
func sceNetDumpDestroy(id int32) int32

//go:linkname sceNetDumpAbort sceNetDumpAbort
func sceNetDumpAbort(id, flags int32) int32

//go:linkname sceNetEpollCreate sceNetEpollCreate
func sceNetEpollCreate(name *byte, flags int32) int32

//go:linkname sceNetEpollControl sceNetEpollControl
//go:noescape
func sceNetEpollControl(eid, op, id int32, event *EpollEvent) int32

//go:linkname sceNetEpollWait sceNetEpollWait
//go:noescape
func sceNetEpollWait(eid int32, events *EpollEvent, maxEvents, timeout int32) int32

//go:linkname sceNetEpollWaitCB sceNetEpollWaitCB
//go:noescape
func sceNetEpollWaitCB(eid int32, events *EpollEvent, maxEvents, timeout int32) int32

//go:linkname sceNetEpollDestroy sceNetEpollDestroy
func sceNetEpollDestroy(eid int32) int32

//go:linkname sceNetEpollAbort sceNetEpollAbort
func sceNetEpollAbort(eid, flags int32) int32

//go:linkname sceNetEtherStrton sceNetEtherStrton
//go:noescape
func sceNetEtherStrton(str *byte, addr *EtherAddr) int32

//go:linkname sceNetEtherNtostr sceNetEtherNtostr
//go:noescape
func sceNetEtherNtostr(addr *EtherAddr, str *byte, length uint32) int32

//go:linkname sceNetGetMacAddress sceNetGetMacAddress
//go:noescape
func sceNetGetMacAddress(addr *EtherAddr, flags int32) int32

//go:linkname sceNetGetpeername sceNetGetpeername
//go:noescape
func sceNetGetpeername(fd int32, addr *Sockaddr, addrlen *uint32) int32

//go:linkname sceNetGetsockname sceNetGetsockname
//go:noescape
func sceNetGetsockname(fd int32, addr *Sockaddr, addrlen *uint32) int32

//go:linkname sceNetGetsockopt sceNetGetsockopt
//go:noescape
func sceNetGetsockopt(fd, level, opt int32, value unsafe.Pointer, size *uint32) int32

//go:linkname sceNetRecvfrom sceNetRecvfrom
//go:noescape
func sceNetRecvfrom(fd int32, buf unsafe.Pointer, size uint32, flags int32, from *Sockaddr, fromlen *uint32) int32

//go:linkname sceNetRecvmsg sceNetRecvmsg
//go:noescape
func sceNetRecvmsg(fd int32, msg *Msghdr, flags int32) int32

//go:linkname sceNetSendto sceNetSendto
//go:noescape
func sceNetSendto(fd int32, buf unsafe.Pointer, size uint32, flags int32, to *Sockaddr, tolen uint32) int32

//go:linkname sceNetSendmsg sceNetSendmsg
//go:noescape
func sceNetSendmsg(fd int32, msg *Msghdr, flags int32) int32

//go:linkname sceNetShutdown sceNetShutdown
func sceNetShutdown(fd, how int32) int32

//go:linkname sceNetSocketAbort sceNetSocketAbort
func sceNetSocketAbort(fd, flags int32) int32

//go:linkname sceNetGetSockInfo sceNetGetSockInfo
//go:noescape
func sceNetGetSockInfo(fd int32, info *SockInfo, count, flags int32) int32

//go:linkname sceNetGetSockIdInfo sceNetGetSockIdInfo
//go:noescape
func sceNetGetSockIdInfo(fds *FdSet, sockInfoFlags, flags int32) int32

//go:linkname sceNetGetStatisticsInfo sceNetGetStatisticsInfo
//go:noescape
func sceNetGetStatisticsInfo(info *StatisticsInfo, flags int32) int32

//go:linkname sceNetSetDnsInfo sceNetSetDnsInfo
//go:noescape
func sceNetSetDnsInfo(info *DNSInfo, flags int32) int32

//go:linkname sceNetClearDnsCache sceNetClearDnsCache
func sceNetClearDnsCache(flags int32) int32

//go:linkname sceNetInetNtop sceNetInetNtop
//go:noescape
func sceNetInetNtop(af int32, src unsafe.Pointer, dst *byte, size uint32) *byte

//go:linkname sceNetInetPton sceNetInetPton
//go:noescape
func sceNetInetPton(af int32, src *byte, dst unsafe.Pointer) int32

//go:linkname sceNetHtonll sceNetHtonll
func sceNetHtonll(host uint64) uint64

//go:linkname sceNetHtonl sceNetHtonl
func sceNetHtonl(host uint32) uint32

//go:linkname sceNetHtons sceNetHtons
func sceNetHtons(host uint16) uint16

//go:linkname sceNetNtohll sceNetNtohll
func sceNetNtohll(value uint64) uint64

//go:linkname sceNetNtohl sceNetNtohl
func sceNetNtohl(value uint32) uint32

//go:linkname sceNetNtohs sceNetNtohs
func sceNetNtohs(value uint16) uint16

//go:linkname sceNetErrnoLoc sceNetErrnoLoc
func sceNetErrnoLoc() *int32

func ShowIfconfig(p unsafe.Pointer, b int32) int32      { return sceNetShowIfconfig(p, b) }
func ShowRoute() int32                                  { return sceNetShowRoute() }
func ShowNetstat() int32                                { return sceNetShowNetstat() }
func EmulationSet(p *EmulationParam, flags int32) int32 { return sceNetEmulationSet(p, flags) }
func EmulationGet(p *EmulationParam, flags int32) int32 { return sceNetEmulationGet(p, flags) }
func ResolverStartAton(id int32, addr *InAddr, hostname *byte, length, timeout, retry, flags int32) int32 {
	return sceNetResolverStartAton(id, addr, hostname, length, timeout, retry, flags)
}
func ResolverGetError(id int32, result *int32) int32   { return sceNetResolverGetError(id, result) }
func ResolverAbort(id, flags int32) int32              { return sceNetResolverAbort(id, flags) }
func DumpCreate(name *byte, length, flags int32) int32 { return sceNetDumpCreate(name, length, flags) }
func DumpRead(id int32, buf unsafe.Pointer, length int32, flags *int32) int32 {
	return sceNetDumpRead(id, buf, length, flags)
}
func DumpDestroy(id int32) int32                { return sceNetDumpDestroy(id) }
func DumpAbort(id, flags int32) int32           { return sceNetDumpAbort(id, flags) }
func EpollCreate(name *byte, flags int32) int32 { return sceNetEpollCreate(name, flags) }
func EpollControl(eid, op, id int32, event *EpollEvent) int32 {
	return sceNetEpollControl(eid, op, id, event)
}
func EpollWait(eid int32, events *EpollEvent, maxEvents, timeout int32) int32 {
	return sceNetEpollWait(eid, events, maxEvents, timeout)
}
func EpollWaitCB(eid int32, events *EpollEvent, maxEvents, timeout int32) int32 {
	return sceNetEpollWaitCB(eid, events, maxEvents, timeout)
}
func EpollDestroy(eid int32) int32                 { return sceNetEpollDestroy(eid) }
func EpollAbort(eid, flags int32) int32            { return sceNetEpollAbort(eid, flags) }
func EtherStrton(str *byte, addr *EtherAddr) int32 { return sceNetEtherStrton(str, addr) }
func EtherNtostr(addr *EtherAddr, str *byte, length uint32) int32 {
	return sceNetEtherNtostr(addr, str, length)
}
func GetMacAddress(addr *EtherAddr, flags int32) int32 { return sceNetGetMacAddress(addr, flags) }
func Getpeername(fd int32, addr *Sockaddr, addrlen *uint32) int32 {
	return sceNetGetpeername(fd, addr, addrlen)
}
func Getsockname(fd int32, addr *Sockaddr, addrlen *uint32) int32 {
	return sceNetGetsockname(fd, addr, addrlen)
}
func Getsockopt(fd, level, opt int32, value unsafe.Pointer, size *uint32) int32 {
	return sceNetGetsockopt(fd, level, opt, value, size)
}
func Recvfrom(fd int32, buf unsafe.Pointer, size uint32, flags int32, from *Sockaddr, fromlen *uint32) int32 {
	return sceNetRecvfrom(fd, buf, size, flags, from, fromlen)
}
func Recvmsg(fd int32, msg *Msghdr, flags int32) int32 { return sceNetRecvmsg(fd, msg, flags) }
func Sendto(fd int32, buf unsafe.Pointer, size uint32, flags int32, to *Sockaddr, tolen uint32) int32 {
	return sceNetSendto(fd, buf, size, flags, to, tolen)
}
func Sendmsg(fd int32, msg *Msghdr, flags int32) int32 { return sceNetSendmsg(fd, msg, flags) }
func Shutdown(fd, how int32) int32                     { return sceNetShutdown(fd, how) }
func SocketAbort(fd, flags int32) int32                { return sceNetSocketAbort(fd, flags) }
func GetSockInfo(fd int32, info *SockInfo, count, flags int32) int32 {
	return sceNetGetSockInfo(fd, info, count, flags)
}
func GetSockIdInfo(fds *FdSet, sockInfoFlags, flags int32) int32 {
	return sceNetGetSockIdInfo(fds, sockInfoFlags, flags)
}
func GetStatisticsInfo(info *StatisticsInfo, flags int32) int32 {
	return sceNetGetStatisticsInfo(info, flags)
}
func SetDNSInfo(info *DNSInfo, flags int32) int32 { return sceNetSetDnsInfo(info, flags) }
func ClearDNSCache(flags int32) int32             { return sceNetClearDnsCache(flags) }
func InetNtop(af int32, src unsafe.Pointer, dst *byte, size uint32) *byte {
	return sceNetInetNtop(af, src, dst, size)
}
func InetPton(af int32, src *byte, dst unsafe.Pointer) int32 { return sceNetInetPton(af, src, dst) }
func Htonll(host uint64) uint64                              { return sceNetHtonll(host) }
func Htonl(host uint32) uint32                               { return sceNetHtonl(host) }
func Htons(host uint16) uint16                               { return sceNetHtons(host) }
func Ntohll(value uint64) uint64                             { return sceNetNtohll(value) }
func Ntohl(value uint32) uint32                              { return sceNetNtohl(value) }
func Ntohs(value uint16) uint16                              { return sceNetNtohs(value) }
func ErrnoLoc() *int32                                       { return sceNetErrnoLoc() }
