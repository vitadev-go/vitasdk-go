//go:build vita

// Generated from psp2/pspnet_adhoc.h.
package pspnet_adhoc

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/net"
)

const (
	ErrorNetAdhocInvalidSocketID    ErrorCode = 0x80410701
	ErrorNetAdhocInvalidAddr        ErrorCode = 0x80410702
	ErrorNetAdhocInvalidPort        ErrorCode = 0x80410703
	ErrorNetAdhocInvalidBuflen      ErrorCode = 0x80410704
	ErrorNetAdhocInvalidDatalen     ErrorCode = 0x80410705
	ErrorNetAdhocNotEnoughSpace     ErrorCode = 0x80410706
	ErrorNetAdhocSocketDeleted      ErrorCode = 0x80410707
	ErrorNetAdhocSocketAlerted      ErrorCode = 0x80410708
	ErrorNetAdhocWouldBlock         ErrorCode = 0x80410709
	ErrorNetAdhocPortInUse          ErrorCode = 0x8041070a
	ErrorNetAdhocNotConnected       ErrorCode = 0x8041070b
	ErrorNetAdhocDisconnected       ErrorCode = 0x8041070c
	ErrorNetAdhocNotOpened          ErrorCode = 0x8041070d
	ErrorNetAdhocNotListened        ErrorCode = 0x8041070e
	ErrorNetAdhocSocketIDNotAvail   ErrorCode = 0x8041070f
	ErrorNetAdhocPortNotAvail       ErrorCode = 0x80410710
	ErrorNetAdhocInvalidArg         ErrorCode = 0x80410711
	ErrorNetAdhocNotInitialized     ErrorCode = 0x80410712
	ErrorNetAdhocAlreadyInitialized ErrorCode = 0x80410713
	ErrorNetAdhocBusy               ErrorCode = 0x80410714
	ErrorNetAdhocTimeout            ErrorCode = 0x80410715
	ErrorNetAdhocNoEntry            ErrorCode = 0x80410716
	ErrorNetAdhocExceptionEvent     ErrorCode = 0x80410717
	ErrorNetAdhocConnectionRefused  ErrorCode = 0x80410718
	ErrorNetAdhocThreadAborted      ErrorCode = 0x80410719
	ErrorNetAdhocAlreadyCreated     ErrorCode = 0x8041071a
	ErrorNetAdhocNotInGamemode      ErrorCode = 0x8041071b
	ErrorNetAdhocNotCreated         ErrorCode = 0x8041071c
	ErrorNetAdhocInvalidAlignment   ErrorCode = 0x8041071d
)

const (
	EvSend       Event = 1
	EvRecv       Event = 2
	EvConnect    Event = 4
	EvAccept     Event = 8
	EvFlush      Event = 0x10
	EvInvalid    Event = 0x100
	EvDelete     Event = 0x200
	EvAlert      Event = 0x400
	EvDisconnect Event = 0x800
)

const (
	PtpStateClosed      PtpState = 0
	PtpStateListen      PtpState = 1
	PtpStateSynSent     PtpState = 2
	PtpStateSynRcvd     PtpState = 3
	PtpStateEstablished PtpState = 4
)

const (
	FNonblock     Flags = 1
	FAlertsend    Flags = 0x10
	FAlertrecv    Flags = 0x20
	FAlertpoll    Flags = 0x40
	FAlertconnect Flags = 0x80
	FAlertaccept  Flags = 0x100
	FAlertflush   Flags = 0x200
)

const (
	PdpMfs int32 = 0x5a4
	PdpMTU int32 = 0xfff3
	PtpMss int32 = 0x5a4
)

// ErrorCode matches ScePspnetAdhocErrorCode from psp2/pspnet_adhoc.h.
type ErrorCode uint32

// PollSd matches SceNetAdhocPollSd from psp2/pspnet_adhoc.h.
type PollSd struct {
	ID      int32
	Events  int32
	Revents int32
}

// Event matches ScePspnetAdhocEvent from psp2/pspnet_adhoc.h.
type Event uint16

// PdpStat matches SceNetAdhocPdpStat from psp2/pspnet_adhoc.h.
type PdpStat struct {
	Next    *PdpStat
	ID      int32
	Laddr   net.EtherAddr
	Lport   uint16
	RcvSbCc uint32
}

// PtpState matches ScePspnetAdhocPtpState from psp2/pspnet_adhoc.h.
type PtpState uint8

// PtpStat matches SceNetAdhocPtpStat from psp2/pspnet_adhoc.h.
type PtpStat struct {
	Next    *PtpStat
	ID      int32
	Laddr   net.EtherAddr
	PAddr   net.EtherAddr
	Lport   uint16
	Pport   uint16
	SndSbCc uint32
	RcvSbCc uint32
	State   int32
}

// Flags matches ScePspnetAdhocFlags from psp2/pspnet_adhoc.h.
type Flags uint16

//go:linkname sceNetAdhocInit sceNetAdhocInit
func sceNetAdhocInit() int32

func Init() int32 { return sceNetAdhocInit() }

//go:linkname sceNetAdhocTerm sceNetAdhocTerm
func sceNetAdhocTerm() int32

func Term() int32 { return sceNetAdhocTerm() }

//go:linkname sceNetAdhocPollSocket sceNetAdhocPollSocket
func sceNetAdhocPollSocket(sds *PollSd, nsds int32, timeout uint32, flag int32) int32

func PollSocket(sds *PollSd, nsds int32, timeout uint32, flag int32) int32 {
	return sceNetAdhocPollSocket(sds, nsds, timeout, flag)
}

//go:linkname sceNetAdhocSetSocketAlert sceNetAdhocSetSocketAlert
func sceNetAdhocSetSocketAlert(id int32, flag int32) int32

func SetSocketAlert(id int32, flag int32) int32 { return sceNetAdhocSetSocketAlert(id, flag) }

//go:linkname sceNetAdhocGetSocketAlert sceNetAdhocGetSocketAlert
func sceNetAdhocGetSocketAlert(id int32, flag *int32) int32

func GetSocketAlert(id int32, flag *int32) int32 { return sceNetAdhocGetSocketAlert(id, flag) }

//go:linkname sceNetAdhocPdpCreate sceNetAdhocPdpCreate
func sceNetAdhocPdpCreate(saddr *net.EtherAddr, sport uint16, bufsize uint32, flag int32) int32

func PdpCreate(saddr *net.EtherAddr, sport uint16, bufsize uint32, flag int32) int32 {
	return sceNetAdhocPdpCreate(saddr, sport, bufsize, flag)
}

//go:linkname sceNetAdhocPdpSend sceNetAdhocPdpSend
func sceNetAdhocPdpSend(id int32, daddr *net.EtherAddr, dport uint16, data unsafe.Pointer, len int32, timeout uint32, flag int32) int32

func PdpSend(id int32, daddr *net.EtherAddr, dport uint16, data unsafe.Pointer, len int32, timeout uint32, flag int32) int32 {
	return sceNetAdhocPdpSend(id, daddr, dport, data, len, timeout, flag)
}

//go:linkname sceNetAdhocPdpRecv sceNetAdhocPdpRecv
func sceNetAdhocPdpRecv(id int32, saddr *net.EtherAddr, sport *uint16, buf unsafe.Pointer, len *int32, timeout uint32, flag int32) int32

func PdpRecv(id int32, saddr *net.EtherAddr, sport *uint16, buf unsafe.Pointer, len *int32, timeout uint32, flag int32) int32 {
	return sceNetAdhocPdpRecv(id, saddr, sport, buf, len, timeout, flag)
}

//go:linkname sceNetAdhocPdpDelete sceNetAdhocPdpDelete
func sceNetAdhocPdpDelete(id int32, flag int32) int32

func PdpDelete(id int32, flag int32) int32 { return sceNetAdhocPdpDelete(id, flag) }

//go:linkname sceNetAdhocGetPdpStat sceNetAdhocGetPdpStat
func sceNetAdhocGetPdpStat(buflen *int32, buf unsafe.Pointer) int32

func GetPdpStat(buflen *int32, buf unsafe.Pointer) int32 { return sceNetAdhocGetPdpStat(buflen, buf) }

//go:linkname sceNetAdhocPtpOpen sceNetAdhocPtpOpen
func sceNetAdhocPtpOpen(saddr *net.EtherAddr, sport uint16, daddr *net.EtherAddr, dport uint16, bufsize uint32, rexmtInt uint32, rexmtCnt int32, flag int32) int32

func PtpOpen(saddr *net.EtherAddr, sport uint16, daddr *net.EtherAddr, dport uint16, bufsize uint32, rexmtInt uint32, rexmtCnt int32, flag int32) int32 {
	return sceNetAdhocPtpOpen(saddr, sport, daddr, dport, bufsize, rexmtInt, rexmtCnt, flag)
}

//go:linkname sceNetAdhocPtpConnect sceNetAdhocPtpConnect
func sceNetAdhocPtpConnect(id int32, timeout uint32, flag int32) int32

func PtpConnect(id int32, timeout uint32, flag int32) int32 {
	return sceNetAdhocPtpConnect(id, timeout, flag)
}

//go:linkname sceNetAdhocPtpListen sceNetAdhocPtpListen
func sceNetAdhocPtpListen(saddr *net.EtherAddr, sport uint16, bufsize uint32, rexmtInt uint32, rexmtCnt int32, backlog int32, flag int32) int32

func PtpListen(saddr *net.EtherAddr, sport uint16, bufsize uint32, rexmtInt uint32, rexmtCnt int32, backlog int32, flag int32) int32 {
	return sceNetAdhocPtpListen(saddr, sport, bufsize, rexmtInt, rexmtCnt, backlog, flag)
}

//go:linkname sceNetAdhocPtpAccept sceNetAdhocPtpAccept
func sceNetAdhocPtpAccept(id int32, addr *net.EtherAddr, port *uint16, timeout uint32, flag int32) int32

func PtpAccept(id int32, addr *net.EtherAddr, port *uint16, timeout uint32, flag int32) int32 {
	return sceNetAdhocPtpAccept(id, addr, port, timeout, flag)
}

//go:linkname sceNetAdhocPtpSend sceNetAdhocPtpSend
func sceNetAdhocPtpSend(id int32, data unsafe.Pointer, len *int32, timeout uint32, flag int32) int32

func PtpSend(id int32, data unsafe.Pointer, len *int32, timeout uint32, flag int32) int32 {
	return sceNetAdhocPtpSend(id, data, len, timeout, flag)
}

//go:linkname sceNetAdhocPtpRecv sceNetAdhocPtpRecv
func sceNetAdhocPtpRecv(id int32, buf unsafe.Pointer, len *int32, timeout uint32, flag int32) int32

func PtpRecv(id int32, buf unsafe.Pointer, len *int32, timeout uint32, flag int32) int32 {
	return sceNetAdhocPtpRecv(id, buf, len, timeout, flag)
}

//go:linkname sceNetAdhocPtpFlush sceNetAdhocPtpFlush
func sceNetAdhocPtpFlush(id int32, timeout uint32, flag int32) int32

func PtpFlush(id int32, timeout uint32, flag int32) int32 {
	return sceNetAdhocPtpFlush(id, timeout, flag)
}

//go:linkname sceNetAdhocPtpClose sceNetAdhocPtpClose
func sceNetAdhocPtpClose(id int32, flag int32) int32

func PtpClose(id int32, flag int32) int32 { return sceNetAdhocPtpClose(id, flag) }

//go:linkname sceNetAdhocGetPtpStat sceNetAdhocGetPtpStat
func sceNetAdhocGetPtpStat(buflen *int32, buf unsafe.Pointer) int32

func GetPtpStat(buflen *int32, buf unsafe.Pointer) int32 { return sceNetAdhocGetPtpStat(buflen, buf) }
