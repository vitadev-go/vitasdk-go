//go:build vita

// Generated from psp2/net/net.h, psp2/net/net_syscalls.h, psp2common/net.h.
package net

import (
	"unsafe"
)

const (
	ErrorEperm                   ErrorCode = 0x80410101
	ErrorEnoent                  ErrorCode = 0x80410102
	ErrorEsrch                   ErrorCode = 0x80410103
	ErrorEintr                   ErrorCode = 0x80410104
	ErrorEio                     ErrorCode = 0x80410105
	ErrorEnxio                   ErrorCode = 0x80410106
	ErrorE2big                   ErrorCode = 0x80410107
	ErrorEnoexec                 ErrorCode = 0x80410108
	ErrorEbadf                   ErrorCode = 0x80410109
	ErrorEchild                  ErrorCode = 0x8041010a
	ErrorEdeadlk                 ErrorCode = 0x8041010b
	ErrorEnomem                  ErrorCode = 0x8041010c
	ErrorEacces                  ErrorCode = 0x8041010d
	ErrorEfault                  ErrorCode = 0x8041010e
	ErrorEnotblk                 ErrorCode = 0x8041010f
	ErrorEbusy                   ErrorCode = 0x80410110
	ErrorEexist                  ErrorCode = 0x80410111
	ErrorExdev                   ErrorCode = 0x80410112
	ErrorEnodev                  ErrorCode = 0x80410113
	ErrorEnotdir                 ErrorCode = 0x80410114
	ErrorEisdir                  ErrorCode = 0x80410115
	ErrorEinval                  ErrorCode = 0x80410116
	ErrorEnfile                  ErrorCode = 0x80410117
	ErrorEmfile                  ErrorCode = 0x80410118
	ErrorEnotty                  ErrorCode = 0x80410119
	ErrorEtxtbsy                 ErrorCode = 0x8041011a
	ErrorEfbig                   ErrorCode = 0x8041011b
	ErrorEnospc                  ErrorCode = 0x8041011c
	ErrorEspipe                  ErrorCode = 0x8041011d
	ErrorErofs                   ErrorCode = 0x8041011e
	ErrorEmlink                  ErrorCode = 0x8041011f
	ErrorEpipe                   ErrorCode = 0x80410120
	ErrorEdom                    ErrorCode = 0x80410121
	ErrorErange                  ErrorCode = 0x80410122
	ErrorEagain                  ErrorCode = 0x80410123
	ErrorEwouldblock             ErrorCode = 0x80410123
	ErrorEinprogress             ErrorCode = 0x80410124
	ErrorEalready                ErrorCode = 0x80410125
	ErrorEnotsock                ErrorCode = 0x80410126
	ErrorEdestaddrreq            ErrorCode = 0x80410127
	ErrorEmsgsize                ErrorCode = 0x80410128
	ErrorEprototype              ErrorCode = 0x80410129
	ErrorEnoprotoopt             ErrorCode = 0x8041012a
	ErrorEprotonosupport         ErrorCode = 0x8041012b
	ErrorEsocktnosupport         ErrorCode = 0x8041012c
	ErrorEopnotsupp              ErrorCode = 0x8041012d
	ErrorEpfnosupport            ErrorCode = 0x8041012e
	ErrorEafnosupport            ErrorCode = 0x8041012f
	ErrorEaddrinuse              ErrorCode = 0x80410130
	ErrorEaddrnotavail           ErrorCode = 0x80410131
	ErrorEnetdown                ErrorCode = 0x80410132
	ErrorEnetunreach             ErrorCode = 0x80410133
	ErrorEnetreset               ErrorCode = 0x80410134
	ErrorEconnaborted            ErrorCode = 0x80410135
	ErrorEconnreset              ErrorCode = 0x80410136
	ErrorEnobufs                 ErrorCode = 0x80410137
	ErrorEisconn                 ErrorCode = 0x80410138
	ErrorEnotconn                ErrorCode = 0x80410139
	ErrorEshutdown               ErrorCode = 0x8041013a
	ErrorEtoomanyrefs            ErrorCode = 0x8041013b
	ErrorEtimedout               ErrorCode = 0x8041013c
	ErrorEconnrefused            ErrorCode = 0x8041013d
	ErrorEloop                   ErrorCode = 0x8041013e
	ErrorEnametoolong            ErrorCode = 0x8041013f
	ErrorEhostdown               ErrorCode = 0x80410140
	ErrorEhostunreach            ErrorCode = 0x80410141
	ErrorEnotempty               ErrorCode = 0x80410142
	ErrorEproclim                ErrorCode = 0x80410143
	ErrorEusers                  ErrorCode = 0x80410144
	ErrorEdquot                  ErrorCode = 0x80410145
	ErrorEstale                  ErrorCode = 0x80410146
	ErrorEremote                 ErrorCode = 0x80410147
	ErrorEbadrpc                 ErrorCode = 0x80410148
	ErrorErpcmismatch            ErrorCode = 0x80410149
	ErrorEprogunavail            ErrorCode = 0x8041014a
	ErrorEprogmismatch           ErrorCode = 0x8041014b
	ErrorEprocunavail            ErrorCode = 0x8041014c
	ErrorEnolck                  ErrorCode = 0x8041014d
	ErrorEnosys                  ErrorCode = 0x8041014e
	ErrorEftype                  ErrorCode = 0x8041014f
	ErrorEauth                   ErrorCode = 0x80410150
	ErrorEneedauth               ErrorCode = 0x80410151
	ErrorEidrm                   ErrorCode = 0x80410152
	ErrorEnoms                   ErrorCode = 0x80410153
	ErrorEoverflow               ErrorCode = 0x80410154
	ErrorEilseq                  ErrorCode = 0x80410155
	ErrorEnotsup                 ErrorCode = 0x80410156
	ErrorEcanceled               ErrorCode = 0x80410157
	ErrorEbadmsg                 ErrorCode = 0x80410158
	ErrorEnodata                 ErrorCode = 0x80410159
	ErrorEnosr                   ErrorCode = 0x8041015a
	ErrorEnostr                  ErrorCode = 0x8041015b
	ErrorEtime                   ErrorCode = 0x8041015c
	ErrorEadhoc                  ErrorCode = 0x804101a0
	ErrorEdisabledif             ErrorCode = 0x804101a1
	ErrorEresume                 ErrorCode = 0x804101a2
	ErrorEnotinit                ErrorCode = 0x804101c8
	ErrorEnolibmem               ErrorCode = 0x804101c9
	ErrorEreserved202            ErrorCode = 0x804101ca
	ErrorEcallback               ErrorCode = 0x804101cb
	ErrorEinternal               ErrorCode = 0x804101cc
	ErrorEreturn                 ErrorCode = 0x804101cd
	ErrorResolverEinternal       ErrorCode = 0x804101dc
	ErrorResolverEbusy           ErrorCode = 0x804101dd
	ErrorResolverEnospace        ErrorCode = 0x804101de
	ErrorResolverEpacket         ErrorCode = 0x804101df
	ErrorResolverEreserved22     ErrorCode = 0x804101e0
	ErrorResolverEnodns          ErrorCode = 0x804101e1
	ErrorResolverEtimedout       ErrorCode = 0x804101e2
	ErrorResolverEnosupport      ErrorCode = 0x804101e3
	ErrorResolverEformat         ErrorCode = 0x804101e4
	ErrorResolverEserverfailure  ErrorCode = 0x804101e5
	ErrorResolverEnohost         ErrorCode = 0x804101e6
	ErrorResolverEnotimplemented ErrorCode = 0x804101e7
	ErrorResolverEserverrefused  ErrorCode = 0x804101e8
	ErrorResolverEnorecord       ErrorCode = 0x804101e9
	ErrorResolverEalignment      ErrorCode = 0x804101ea
)

const (
	Eperm           KernelErrorCode = 1
	Enoent          KernelErrorCode = 2
	Esrch           KernelErrorCode = 3
	Eintr           KernelErrorCode = 4
	Eio             KernelErrorCode = 5
	Enxio           KernelErrorCode = 6
	E2Big           KernelErrorCode = 7
	Enoexec         KernelErrorCode = 8
	Ebadf           KernelErrorCode = 9
	Echild          KernelErrorCode = 10
	Edeadlk         KernelErrorCode = 11
	Enomem          KernelErrorCode = 12
	Eacces          KernelErrorCode = 13
	Efault          KernelErrorCode = 14
	Enotblk         KernelErrorCode = 15
	Ebusy           KernelErrorCode = 0x10
	Eexist          KernelErrorCode = 0x11
	Exdev           KernelErrorCode = 0x12
	Enodev          KernelErrorCode = 0x13
	Enotdir         KernelErrorCode = 0x14
	Eisdir          KernelErrorCode = 0x15
	Einval          KernelErrorCode = 0x16
	Enfile          KernelErrorCode = 0x17
	Emfile          KernelErrorCode = 0x18
	Enotty          KernelErrorCode = 0x19
	Etxtbsy         KernelErrorCode = 0x1a
	Efbig           KernelErrorCode = 0x1b
	Enospc          KernelErrorCode = 0x1c
	Espipe          KernelErrorCode = 0x1d
	Erofs           KernelErrorCode = 0x1e
	Emlink          KernelErrorCode = 0x1f
	Epipe           KernelErrorCode = 0x20
	Edom            KernelErrorCode = 0x21
	Erange          KernelErrorCode = 0x22
	Eagain          KernelErrorCode = 0x23
	Ewouldblock     KernelErrorCode = 0x23
	Einprogress     KernelErrorCode = 0x24
	Ealready        KernelErrorCode = 0x25
	Enotsock        KernelErrorCode = 0x26
	Edestaddrreq    KernelErrorCode = 0x27
	Emsgsize        KernelErrorCode = 0x28
	Eprototype      KernelErrorCode = 0x29
	Enoprotoopt     KernelErrorCode = 0x2a
	Eprotonosupport KernelErrorCode = 0x2b
	Esocktnosupport KernelErrorCode = 0x2c
	Eopnotsupp      KernelErrorCode = 0x2d
	Epfnosupport    KernelErrorCode = 0x2e
	Eafnosupport    KernelErrorCode = 0x2f
	Eaddrinuse      KernelErrorCode = 0x30
	Eaddrnotavail   KernelErrorCode = 0x31
	Enetdown        KernelErrorCode = 0x32
	Enetunreach     KernelErrorCode = 0x33
	Enetreset       KernelErrorCode = 0x34
	Econnaborted    KernelErrorCode = 0x35
	Econnreset      KernelErrorCode = 0x36
	Enobufs         KernelErrorCode = 0x37
	Eisconn         KernelErrorCode = 0x38
	Enotconn        KernelErrorCode = 0x39
	Eshutdown       KernelErrorCode = 0x3a
	Etoomanyrefs    KernelErrorCode = 0x3b
	Etimedout       KernelErrorCode = 0x3c
	Econnrefused    KernelErrorCode = 0x3d
	Eloop           KernelErrorCode = 0x3e
	Enametoolong    KernelErrorCode = 0x3f
	Ehostdown       KernelErrorCode = 0x40
	Ehostunreach    KernelErrorCode = 0x41
	Enotempty       KernelErrorCode = 0x42
	Eproclim        KernelErrorCode = 0x43
	Eusers          KernelErrorCode = 0x44
	Edquot          KernelErrorCode = 0x45
	Estale          KernelErrorCode = 0x46
	Eremote         KernelErrorCode = 0x47
	Ebadrpc         KernelErrorCode = 0x48
	Erpcmismatch    KernelErrorCode = 0x49
	Eprogunavail    KernelErrorCode = 0x4a
	Eprogmismatch   KernelErrorCode = 0x4b
	Eprocunavail    KernelErrorCode = 0x4c
	Enolck          KernelErrorCode = 0x4d
	Enosys          KernelErrorCode = 0x4e
	Eftype          KernelErrorCode = 0x4f
	Eauth           KernelErrorCode = 0x50
	Eneedauth       KernelErrorCode = 0x51
	Eidrm           KernelErrorCode = 0x52
	Enomsg          KernelErrorCode = 0x53
	Eoverflow       KernelErrorCode = 0x54
	Eilseq          KernelErrorCode = 0x55
	Enotsup         KernelErrorCode = 0x56
	Ecanceled       KernelErrorCode = 0x57
	Ebadmsg         KernelErrorCode = 0x58
	Enodata         KernelErrorCode = 0x59
	Enosr           KernelErrorCode = 0x5a
	Enostr          KernelErrorCode = 0x5b
	Etime           KernelErrorCode = 0x5c
	Eadhoc          KernelErrorCode = 0xa0
	Edisabledif     KernelErrorCode = 0xa1
	Eresume         KernelErrorCode = 0xa2
)

const (
	Enotinit  LibnetErrorCode = 0xc8
	Enolibmem LibnetErrorCode = 0xc9
	Etls      LibnetErrorCode = 0xca
	Ecallback LibnetErrorCode = 0xcb
	Einternal LibnetErrorCode = 0xcc
	Ereturn   LibnetErrorCode = 0xcd
)

const (
	SockinfoStateUnknown     SockInfoState = 0
	SockinfoStateClosed      SockInfoState = 1
	SockinfoStateOpened      SockInfoState = 2
	SockinfoStateListen      SockInfoState = 3
	SockinfoStateSynSent     SockInfoState = 4
	SockinfoStateSynReceived SockInfoState = 5
	SockinfoStateEstablished SockInfoState = 6
	SockinfoStateFinWait1    SockInfoState = 7
	SockinfoStateFinWait2    SockInfoState = 8
	SockinfoStateCloseWait   SockInfoState = 9
	SockinfoStateClosing     SockInfoState = 10
	SockinfoStateLastAck     SockInfoState = 11
	SockinfoStateTimeWait    SockInfoState = 12
)

const (
	SockinfoFSelf         SockInfoFlag = 1
	SockinfoFKernel       SockInfoFlag = 2
	SockinfoFOthers       SockInfoFlag = 4
	SockinfoFRecvWait     SockInfoFlag = 0x10000
	SockinfoFSendWait     SockInfoFlag = 0x20000
	SockinfoFRecvEwait    SockInfoFlag = 0x40000
	SockinfoFSendEwait    SockInfoFlag = 0x80000
	SockinfoFWakeupSignal SockInfoFlag = 0x100000
	SockinfoFAll          SockInfoFlag = 0x1f0007
)

const (
	IpprotoIP   Protocol = 0
	IpprotoICMP Protocol = 1
	IpprotoIGMP Protocol = 2
	IpprotoTCP  Protocol = 6
	IpprotoUDP  Protocol = 0x11
)

const (
	IPHdrincl         SocketOption = 2
	IPTOS             SocketOption = 3
	IPTTL             SocketOption = 4
	IPMulticastIf     SocketOption = 9
	IPMulticastTTL    SocketOption = 10
	IPMulticastLoop   SocketOption = 11
	IPAddMembership   SocketOption = 12
	IPDropMembership  SocketOption = 13
	IPTtlchk          SocketOption = 0x17
	IPMaxttl          SocketOption = 0x18
	TCPNodelay        SocketOption = 1
	TCPMaxseg         SocketOption = 2
	TCPMssToAdvertise SocketOption = 3
	SoReuseaddr       SocketOption = 4
	SoKeepalive       SocketOption = 8
	SoBroadcast       SocketOption = 0x20
	SoLinger          SocketOption = 0x80
	SoOobinline       SocketOption = 0x100
	SoReuseport       SocketOption = 0x200
	SoOnesbcast       SocketOption = 0x800
	SoUsecrypto       SocketOption = 0x1000
	SoUsesignature    SocketOption = 0x2000
	SoSndbuf          SocketOption = 0x1001
	SoRcvbuf          SocketOption = 0x1002
	SoSndlowat        SocketOption = 0x1003
	SoRcvlowat        SocketOption = 0x1004
	SoSndtimeo        SocketOption = 0x1005
	SoRcvtimeo        SocketOption = 0x1006
	SoError           SocketOption = 0x1007
	SoType            SocketOption = 0x1008
	SoNbio            SocketOption = 0x1100
	SoTppolicy        SocketOption = 0x1101
	SoName            SocketOption = 0x1102
)

const (
	SockStream    SocketType = 1
	SockDgram     SocketType = 2
	SockRaw       SocketType = 3
	SockDgramP2P  SocketType = 6
	SockStreamP2P SocketType = 10
)

const (
	MsgPeek         MsgFlag = 2
	MsgWaitall      MsgFlag = 0x40
	MsgDontwait     MsgFlag = 0x80
	MsgUsecrypto    MsgFlag = 0x400
	MsgUsesignature MsgFlag = 0x800
)

const (
	ICMPTypeEchoReply          IcmpType = 0
	ICMPTypeDestUnreach        IcmpType = 3
	ICMPTypeSourceQuench       IcmpType = 4
	ICMPTypeRedirect           IcmpType = 5
	ICMPTypeEchoRequest        IcmpType = 8
	ICMPTypeTimeExceeded       IcmpType = 11
	ICMPTypeParameterProblem   IcmpType = 12
	ICMPTypeTimestampRequest   IcmpType = 13
	ICMPTypeTimestampReply     IcmpType = 14
	ICMPTypeInformationRequest IcmpType = 15
	ICMPTypeInformationReply   IcmpType = 0x10
	ICMPTypeAddressMaskRequest IcmpType = 0x11
	ICMPTypeAddressMaskReply   IcmpType = 0x12
)

const (
	ICMPCodeDestUnreachNetUnreach         IcmpCode = 0
	ICMPCodeDestUnreachHostUnreach        IcmpCode = 1
	ICMPCodeDestUnreachProtoUnreach       IcmpCode = 2
	ICMPCodeDestUnreachPortUnreach        IcmpCode = 3
	ICMPCodeDestUnreachFragAndDf          IcmpCode = 4
	ICMPCodeDestUnreachSrcHostFailed      IcmpCode = 5
	ICMPCodeDestUnreachDstNetUnknown      IcmpCode = 6
	ICMPCodeDestUnreachDstHostUnknown     IcmpCode = 7
	ICMPCodeDestUnreachSrcHostIsolated    IcmpCode = 8
	ICMPCodeDestUnreachNetAdminProhibited IcmpCode = 9
	ICMPCodeDestUnreachNetHostProhibited  IcmpCode = 10
	ICMPCodeDestUnreachNetTOS             IcmpCode = 11
	ICMPCodeDestUnreachHostTOS            IcmpCode = 12
	ICMPCodeTimeExceededTTLExceeded       IcmpCode = 0
	ICMPCodeTimeExceededFrtExceeded       IcmpCode = 1
)

const (
	IPDefaultMulticastTTL  int32  = 1
	IPDefaultMulticastLoop int32  = 1
	Ipversion              int32  = 4
	IPRf                   int32  = 0x8000
	IPDf                   int32  = 0x4000
	IPMf                   int32  = 0x2000
	IPOffmask              int32  = 0x1fff
	InaddrAny              int32  = 0
	InaddrLoopback         int32  = 0x7f000001
	InaddrBroadcast        uint32 = 0xffffffff
	InaddrUnspecGroup      uint32 = 0xe0000000
	InaddrAutoip           uint32 = 0xa9fe0000
	InClassdNet            uint32 = 0xf0000000
	InAutoipNet            uint32 = 0xffff0000
	AdhocPort              int32  = 0xe4a
	AfInet                 int32  = 2
	IDSocketMin            int32  = 0
	IDSocketMax            int32  = 0x3ff
)

const (
	ResolverEinternal       ResolverErrorCode = 0xdc
	ResolverEbusy           ResolverErrorCode = 0xdd
	ResolverEnospace        ResolverErrorCode = 0xde
	ResolverEpacket         ResolverErrorCode = 0xdf
	ResolverEreserved224    ResolverErrorCode = 0xe0
	ResolverEnodns          ResolverErrorCode = 0xe1
	ResolverEtimedout       ResolverErrorCode = 0xe2
	ResolverEnosupport      ResolverErrorCode = 0xe3
	ResolverEformat         ResolverErrorCode = 0xe4
	ResolverEserverfailure  ResolverErrorCode = 0xe5
	ResolverEnohost         ResolverErrorCode = 0xe6
	ResolverEnotimplemented ResolverErrorCode = 0xe7
	ResolverEserverrefused  ResolverErrorCode = 0xe8
	ResolverEnorecord       ResolverErrorCode = 0xe9
	ResolverEalignment      ResolverErrorCode = 0xea
)

const (
	DumpDontwait DumpType = 0x20
)

const (
	Epollin     EpollEventType = 1
	Epollout    EpollEventType = 2
	Epollerr    EpollEventType = 8
	Epollhup    EpollEventType = 0x10
	Epolldescid EpollEventType = 0x10000
)

const (
	EmulationFlagEth0  EmulationFlag = 1
	EmulationFlagWlan0 EmulationFlag = 2
)

const (
	ResolverStartNtoaDisableIpaddress ResolverFlag = 0x10000
)

const (
	ResolverAbortFlagNtoaPreservation ResolverAbortFlag = 1
	ResolverAbortFlagAtonPreservation ResolverAbortFlag = 2
)

const (
	SocketAbortFlagRcvPreservation SocketAbortFlag = 1
	SocketAbortFlagSndPreservation SocketAbortFlag = 2
)

const (
	ShutRd   ShutdownFlag = 0
	ShutWr   ShutdownFlag = 1
	ShutRdwr ShutdownFlag = 2
)

const (
	EpollAbortFlagPreservation int32 = 1
)

// ErrorCode matches SceNetErrorCode from psp2common/net.h.
type ErrorCode uint32

// KernelErrorCode matches SceNetKernelErrorCode from psp2common/net.h.
type KernelErrorCode uint8

// LibnetErrorCode matches SceNetLibnetErrorCode from psp2common/net.h.
type LibnetErrorCode uint8

// SockInfoState matches SceNetSockInfoState from psp2common/net.h.
type SockInfoState uint8

// SockInfoFlag matches SceNetSockInfoFlag from psp2common/net.h.
type SockInfoFlag uint32

// Protocol matches SceNetProtocol from psp2common/net.h.
type Protocol uint16

// SocketOption matches SceNetSocketOption from psp2common/net.h.
type SocketOption uint16

// SocketType matches SceNetSocketType from psp2common/net.h.
type SocketType uint8

// MsgFlag matches SceNetMsgFlag from psp2common/net.h.
type MsgFlag uint16

// IcmpType matches SceNetIcmpType from psp2common/net.h.
type IcmpType uint8

// IcmpCode matches SceNetIcmpCode from psp2common/net.h.
type IcmpCode uint8

// IpMreq matches SceNetIpMreq from psp2common/net.h.
type IpMreq struct {
	ImrMultiaddr InAddr
	ImrInterface InAddr
}

// IpHeaderIpVerHl matches SceNetIpHeaderIpVerHl from psp2common/net.h.
type IpHeaderIpVerHl struct {
	Hl  uint8
	Ver uint8
}

// IpHeaderUnion matches union SceNetIpHeaderUnion from psp2common/net.h.
type IpHeaderUnion [2]byte

// IpHeader matches SceNetIpHeader from psp2common/net.h.
type IpHeader struct {
	Un    IpHeaderUnion
	IPTOS uint8
	IPLen uint16
	IPID  uint16
	IPOff uint16
	IPTTL uint8
	IPP   uint8
	IPSum uint16
	IPSrc InAddr
	IPDst InAddr
}

// IcmpHeaderEcho matches SceNetIcmpHeaderEcho from psp2common/net.h.
type IcmpHeaderEcho struct {
	ID       uint16
	Sequence uint16
}

// IcmpHeaderFrag matches SceNetIcmpHeaderFrag from psp2common/net.h.
type IcmpHeaderFrag struct {
	Unused uint16
	MTU    uint16
}

// IcmpHeaderUnion matches union SceNetIcmpHeaderUnion from psp2common/net.h.
type IcmpHeaderUnion [1]uint32

// IcmpHeader matches SceNetIcmpHeader from psp2common/net.h.
type IcmpHeader struct {
	Type     uint8
	Code     uint8
	Checksum uint16
	Un       IcmpHeaderUnion
}

// ResolverErrorCode matches SceNetResolverErrorCode from psp2/net/net.h.
type ResolverErrorCode uint8

// DumpType matches SceNetDumpType from psp2/net/net.h.
type DumpType uint8

// EpollEventType matches SceNetEpollEventType from psp2/net/net.h.
type EpollEventType uint32

// EpollControlFlag matches SceNetEpollControlFlag from psp2/net/net.h.
type EpollControlFlag uint8

// EmulationFlag matches SceNetEmulationFlag from psp2/net/net.h.
type EmulationFlag uint8

// ResolverFlag matches SceNetResolverFlag from psp2/net/net.h.
type ResolverFlag uint32

// ResolverAbortFlag matches SceNetResolverAbortFlag from psp2/net/net.h.
type ResolverAbortFlag uint8

// SocketAbortFlag matches SceNetSocketAbortFlag from psp2/net/net.h.
type SocketAbortFlag uint8

// ShutdownFlag matches SceNetShutdownFlag from psp2/net/net.h.
type ShutdownFlag uint8

// ResolverFunctionAllocate matches SceNetResolverFunctionAllocate from psp2/net/net.h.
type ResolverFunctionAllocate = unsafe.Pointer

// ResolverFunctionFree matches SceNetResolverFunctionFree from psp2/net/net.h.
type ResolverFunctionFree = unsafe.Pointer

// EpollSystemData matches SceNetEpollSystemData from psp2/net/net.h.
type EpollSystemData struct {
	System [4]uint32
}

// SyscallParameter is an opaque type matching struct SceNetSyscallParameter from psp2/net/net_syscalls.h.
type SyscallParameter struct{}

//go:linkname sceNetSyscallAccept sceNetSyscallAccept
func sceNetSyscallAccept(s int32, addr unsafe.Pointer, addrlen unsafe.Pointer) int32

func SyscallAccept(s int32, addr unsafe.Pointer, addrlen unsafe.Pointer) int32 {
	return sceNetSyscallAccept(s, addr, addrlen)
}

//go:linkname sceNetSyscallBind sceNetSyscallBind
func sceNetSyscallBind(s int32, addr unsafe.Pointer, addrlen int32) int32

func SyscallBind(s int32, addr unsafe.Pointer, addrlen int32) int32 {
	return sceNetSyscallBind(s, addr, addrlen)
}

//go:linkname sceNetSyscallClose sceNetSyscallClose
func sceNetSyscallClose(s int32) int32

func SyscallClose(s int32) int32 { return sceNetSyscallClose(s) }

//go:linkname sceNetSyscallConnect sceNetSyscallConnect
func sceNetSyscallConnect(s int32, name unsafe.Pointer, namelen int32) int32

func SyscallConnect(s int32, name unsafe.Pointer, namelen int32) int32 {
	return sceNetSyscallConnect(s, name, namelen)
}

//go:linkname sceNetSyscallControl sceNetSyscallControl
func sceNetSyscallControl(ifIndex int32, code int32, ptr unsafe.Pointer, len int32) int32

func SyscallControl(ifIndex int32, code int32, ptr unsafe.Pointer, len int32) int32 {
	return sceNetSyscallControl(ifIndex, code, ptr, len)
}

//go:linkname sceNetSyscallDescriptorClose sceNetSyscallDescriptorClose
func sceNetSyscallDescriptorClose(id int32) int32

func SyscallDescriptorClose(id int32) int32 { return sceNetSyscallDescriptorClose(id) }

//go:linkname sceNetSyscallDescriptorCreate sceNetSyscallDescriptorCreate
func sceNetSyscallDescriptorCreate(name *byte, flags int32) int32

func SyscallDescriptorCreate(name *byte, flags int32) int32 {
	return sceNetSyscallDescriptorCreate(name, flags)
}

//go:linkname sceNetSyscallDescriptorCtl sceNetSyscallDescriptorCtl
func sceNetSyscallDescriptorCtl(id int32, op int32, s int32, info unsafe.Pointer) int32

func SyscallDescriptorCtl(id int32, op int32, s int32, info unsafe.Pointer) int32 {
	return sceNetSyscallDescriptorCtl(id, op, s, info)
}

//go:linkname sceNetSyscallDumpAbort sceNetSyscallDumpAbort
func sceNetSyscallDumpAbort(id int32, flags int32) int32

func SyscallDumpAbort(id int32, flags int32) int32 { return sceNetSyscallDumpAbort(id, flags) }

//go:linkname sceNetSyscallDumpClose sceNetSyscallDumpClose
func sceNetSyscallDumpClose(id int32) int32

func SyscallDumpClose(id int32) int32 { return sceNetSyscallDumpClose(id) }

//go:linkname sceNetSyscallDumpCreate sceNetSyscallDumpCreate
func sceNetSyscallDumpCreate(name *byte, len int32, flags int32) int32

func SyscallDumpCreate(name *byte, len int32, flags int32) int32 {
	return sceNetSyscallDumpCreate(name, len, flags)
}

//go:linkname sceNetSyscallDumpRead sceNetSyscallDumpRead
func sceNetSyscallDumpRead(id int32, buf unsafe.Pointer, len int32, pflags unsafe.Pointer) int32

func SyscallDumpRead(id int32, buf unsafe.Pointer, len int32, pflags unsafe.Pointer) int32 {
	return sceNetSyscallDumpRead(id, buf, len, pflags)
}

//go:linkname sceNetSyscallEpollAbort sceNetSyscallEpollAbort
func sceNetSyscallEpollAbort(eid int32, flags int32) int32

func SyscallEpollAbort(eid int32, flags int32) int32 { return sceNetSyscallEpollAbort(eid, flags) }

//go:linkname sceNetSyscallEpollClose sceNetSyscallEpollClose
func sceNetSyscallEpollClose(eid int32) int32

func SyscallEpollClose(eid int32) int32 { return sceNetSyscallEpollClose(eid) }

//go:linkname sceNetSyscallEpollCreate sceNetSyscallEpollCreate
func sceNetSyscallEpollCreate(name *byte, flags int32) int32

func SyscallEpollCreate(name *byte, flags int32) int32 { return sceNetSyscallEpollCreate(name, flags) }

//go:linkname sceNetSyscallEpollCtl sceNetSyscallEpollCtl
func sceNetSyscallEpollCtl(eid int32, op int32, id int32, event unsafe.Pointer) int32

func SyscallEpollCtl(eid int32, op int32, id int32, event unsafe.Pointer) int32 {
	return sceNetSyscallEpollCtl(eid, op, id, event)
}

//go:linkname sceNetSyscallEpollWait sceNetSyscallEpollWait
func sceNetSyscallEpollWait(param *SyscallParameter) int32

func SyscallEpollWait(param *SyscallParameter) int32 { return sceNetSyscallEpollWait(param) }

//go:linkname sceNetSyscallGetIfList sceNetSyscallGetIfList
func sceNetSyscallGetIfList(list unsafe.Pointer, n int32) int32

func SyscallGetIfList(list unsafe.Pointer, n int32) int32 { return sceNetSyscallGetIfList(list, n) }

//go:linkname sceNetSyscallGetSockinfo sceNetSyscallGetSockinfo
func sceNetSyscallGetSockinfo(s int32, ptr unsafe.Pointer, n int32, flags int32) int32

func SyscallGetSockinfo(s int32, ptr unsafe.Pointer, n int32, flags int32) int32 {
	return sceNetSyscallGetSockinfo(s, ptr, n, flags)
}

//go:linkname sceNetSyscallGetpeername sceNetSyscallGetpeername
func sceNetSyscallGetpeername(s int32, name unsafe.Pointer, namelen unsafe.Pointer) int32

func SyscallGetpeername(s int32, name unsafe.Pointer, namelen unsafe.Pointer) int32 {
	return sceNetSyscallGetpeername(s, name, namelen)
}

//go:linkname sceNetSyscallGetsockname sceNetSyscallGetsockname
func sceNetSyscallGetsockname(s int32, name unsafe.Pointer, namelen unsafe.Pointer) int32

func SyscallGetsockname(s int32, name unsafe.Pointer, namelen unsafe.Pointer) int32 {
	return sceNetSyscallGetsockname(s, name, namelen)
}

//go:linkname sceNetSyscallGetsockopt sceNetSyscallGetsockopt
func sceNetSyscallGetsockopt(param *SyscallParameter) int32

func SyscallGetsockopt(param *SyscallParameter) int32 { return sceNetSyscallGetsockopt(param) }

//go:linkname sceNetSyscallIcmConnect sceNetSyscallIcmConnect
func sceNetSyscallIcmConnect(s int32, flags int32) int32

func SyscallIcmConnect(s int32, flags int32) int32 { return sceNetSyscallIcmConnect(s, flags) }

//go:linkname sceNetSyscallIoctl sceNetSyscallIoctl
func sceNetSyscallIoctl(s int32, com uint32, data unsafe.Pointer) int32

func SyscallIoctl(s int32, com uint32, data unsafe.Pointer) int32 {
	return sceNetSyscallIoctl(s, com, data)
}

//go:linkname sceNetSyscallListen sceNetSyscallListen
func sceNetSyscallListen(s int32, backlog int32) int32

func SyscallListen(s int32, backlog int32) int32 { return sceNetSyscallListen(s, backlog) }

//go:linkname sceNetSyscallRecvfrom sceNetSyscallRecvfrom
func sceNetSyscallRecvfrom(param *SyscallParameter) int32

func SyscallRecvfrom(param *SyscallParameter) int32 { return sceNetSyscallRecvfrom(param) }

//go:linkname sceNetSyscallRecvmsg sceNetSyscallRecvmsg
func sceNetSyscallRecvmsg(s int32, msg unsafe.Pointer, flags int32) int32

func SyscallRecvmsg(s int32, msg unsafe.Pointer, flags int32) int32 {
	return sceNetSyscallRecvmsg(s, msg, flags)
}

//go:linkname sceNetSyscallSendmsg sceNetSyscallSendmsg
func sceNetSyscallSendmsg(s int32, msg unsafe.Pointer, flags int32) int32

func SyscallSendmsg(s int32, msg unsafe.Pointer, flags int32) int32 {
	return sceNetSyscallSendmsg(s, msg, flags)
}

//go:linkname sceNetSyscallSendto sceNetSyscallSendto
func sceNetSyscallSendto(param *SyscallParameter) int32

func SyscallSendto(param *SyscallParameter) int32 { return sceNetSyscallSendto(param) }

//go:linkname sceNetSyscallSetsockopt sceNetSyscallSetsockopt
func sceNetSyscallSetsockopt(param *SyscallParameter) int32

func SyscallSetsockopt(param *SyscallParameter) int32 { return sceNetSyscallSetsockopt(param) }

//go:linkname sceNetSyscallShutdown sceNetSyscallShutdown
func sceNetSyscallShutdown(s int32, how int32) int32

func SyscallShutdown(s int32, how int32) int32 { return sceNetSyscallShutdown(s, how) }

//go:linkname sceNetSyscallSocket sceNetSyscallSocket
func sceNetSyscallSocket(name *byte, domain int32, type_ int32, protocol int32) int32

func SyscallSocket(name *byte, domain int32, type_ int32, protocol int32) int32 {
	return sceNetSyscallSocket(name, domain, type_, protocol)
}

//go:linkname sceNetSyscallSocketAbort sceNetSyscallSocketAbort
func sceNetSyscallSocketAbort(s int32, flags int32) int32

func SyscallSocketAbort(s int32, flags int32) int32 { return sceNetSyscallSocketAbort(s, flags) }

//go:linkname sceNetSyscallSysctl sceNetSyscallSysctl
func sceNetSyscallSysctl(param *SyscallParameter) int32

func SyscallSysctl(param *SyscallParameter) int32 { return sceNetSyscallSysctl(param) }
