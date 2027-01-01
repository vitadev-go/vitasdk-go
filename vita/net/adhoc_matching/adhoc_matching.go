//go:build vita

// Generated from psp2/net/adhoc_matching.h.
package adhoc_matching

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/net"
)

const (
	ErrorInvalidMode        ErrorCode = 0x80413101
	ErrorInvalidPort        ErrorCode = 0x80413102
	ErrorInvalidMaxnum      ErrorCode = 0x80413103
	ErrorRxbufTooShort      ErrorCode = 0x80413104
	ErrorInvalidOptlen      ErrorCode = 0x80413105
	ErrorInvalidArg         ErrorCode = 0x80413106
	ErrorInvalidID          ErrorCode = 0x80413107
	ErrorIDNotAvail         ErrorCode = 0x80413108
	ErrorNoSpace            ErrorCode = 0x80413109
	ErrorIsRunning          ErrorCode = 0x8041310a
	ErrorNotRunning         ErrorCode = 0x8041310b
	ErrorUnknownTarget      ErrorCode = 0x8041310c
	ErrorTargetNotReady     ErrorCode = 0x8041310d
	ErrorExceedMaxnum       ErrorCode = 0x8041310e
	ErrorRequestInProgress  ErrorCode = 0x8041310f
	ErrorAlreadyEstablished ErrorCode = 0x80413110
	ErrorBusy               ErrorCode = 0x80413111
	ErrorAlreadyInitialized ErrorCode = 0x80413112
	ErrorNotInitialized     ErrorCode = 0x80413113
	ErrorPortInUse          ErrorCode = 0x80413114
	ErrorStacksizeTooShort  ErrorCode = 0x80413115
	ErrorInvalidDatalen     ErrorCode = 0x80413116
	ErrorNotEstablished     ErrorCode = 0x80413117
	ErrorDataBusy           ErrorCode = 0x80413118
	ErrorInvalidAlignment   ErrorCode = 0x80413119
)

const (
	ModeParent Mode = 1
	ModeChild  Mode = 2
	ModeP2P    Mode = 3
)

// ErrorCode matches SceNetAdhocMatchingErrorCode from psp2/net/adhoc_matching.h.
type ErrorCode uint32

// Mode matches SceNetAdhocMatchingMode from psp2/net/adhoc_matching.h.
type Mode uint8

// Callback matches SceNetAdhocMatchingCallback from psp2/net/adhoc_matching.h.
type Callback = unsafe.Pointer

// Member matches struct SceNetAdhocMatchingMember from psp2/net/adhoc_matching.h.
type Member struct {
	Addr net.InAddr
}

//go:linkname sceNetAdhocMatchingInit sceNetAdhocMatchingInit
func sceNetAdhocMatchingInit(poolSize uint32, poolPtr unsafe.Pointer) int32

func Init(poolSize uint32, poolPtr unsafe.Pointer) int32 {
	return sceNetAdhocMatchingInit(poolSize, poolPtr)
}

//go:linkname sceNetAdhocMatchingTerm sceNetAdhocMatchingTerm
func sceNetAdhocMatchingTerm() int32

func Term() int32 { return sceNetAdhocMatchingTerm() }

//go:linkname sceNetAdhocMatchingStart sceNetAdhocMatchingStart
func sceNetAdhocMatchingStart(id int32, threadPriority int32, threadStackSize int32, threadCPUAffinityMask int32, helloOptLen int32, helloOpt unsafe.Pointer) int32

func Start(id int32, threadPriority int32, threadStackSize int32, threadCPUAffinityMask int32, helloOptLen int32, helloOpt unsafe.Pointer) int32 {
	return sceNetAdhocMatchingStart(id, threadPriority, threadStackSize, threadCPUAffinityMask, helloOptLen, helloOpt)
}

//go:linkname sceNetAdhocMatchingCreate sceNetAdhocMatchingCreate
func sceNetAdhocMatchingCreate(mode Mode, maxMembers int32, port uint16, rxBufferLen int32, helloInterval uint32, keepAliveInterval uint32, retryCount int32, rexmtInterval uint32, handlerCallback Callback) int32

func Create(mode Mode, maxMembers int32, port uint16, rxBufferLen int32, helloInterval uint32, keepAliveInterval uint32, retryCount int32, rexmtInterval uint32, handlerCallback Callback) int32 {
	return sceNetAdhocMatchingCreate(mode, maxMembers, port, rxBufferLen, helloInterval, keepAliveInterval, retryCount, rexmtInterval, handlerCallback)
}

//go:linkname sceNetAdhocMatchingStop sceNetAdhocMatchingStop
func sceNetAdhocMatchingStop(id int32) int32

func Stop(id int32) int32 { return sceNetAdhocMatchingStop(id) }

//go:linkname sceNetAdhocMatchingDelete sceNetAdhocMatchingDelete
func sceNetAdhocMatchingDelete(id int32) int32

func Delete(id int32) int32 { return sceNetAdhocMatchingDelete(id) }

//go:linkname sceNetAdhocMatchingAbortSendData sceNetAdhocMatchingAbortSendData
func sceNetAdhocMatchingAbortSendData(id int32, addr *net.InAddr) int32

func AbortSendData(id int32, addr *net.InAddr) int32 {
	return sceNetAdhocMatchingAbortSendData(id, addr)
}

//go:linkname sceNetAdhocMatchingCancelTargetWithOpt sceNetAdhocMatchingCancelTargetWithOpt
func sceNetAdhocMatchingCancelTargetWithOpt(id int32, target *net.InAddr, optLen int32, opt *byte) int32

func CancelTargetWithOpt(id int32, target *net.InAddr, optLen int32, opt *byte) int32 {
	return sceNetAdhocMatchingCancelTargetWithOpt(id, target, optLen, opt)
}

//go:linkname sceNetAdhocMatchingCancelTarget sceNetAdhocMatchingCancelTarget
func sceNetAdhocMatchingCancelTarget(id int32, target *net.InAddr) int32

func CancelTarget(id int32, target *net.InAddr) int32 {
	return sceNetAdhocMatchingCancelTarget(id, target)
}

//go:linkname sceNetAdhocMatchingSetHelloOpt sceNetAdhocMatchingSetHelloOpt
func sceNetAdhocMatchingSetHelloOpt(id int32, optLen int32, opt unsafe.Pointer) int32

func SetHelloOpt(id int32, optLen int32, opt unsafe.Pointer) int32 {
	return sceNetAdhocMatchingSetHelloOpt(id, optLen, opt)
}

//go:linkname sceNetAdhocMatchingGetHelloOpt sceNetAdhocMatchingGetHelloOpt
func sceNetAdhocMatchingGetHelloOpt(id int32, optLen *uint32, opt unsafe.Pointer) int32

func GetHelloOpt(id int32, optLen *uint32, opt unsafe.Pointer) int32 {
	return sceNetAdhocMatchingGetHelloOpt(id, optLen, opt)
}

//go:linkname sceNetAdhocMatchingGetMembers sceNetAdhocMatchingGetMembers
func sceNetAdhocMatchingGetMembers(id int32, membersCount *uint32, members *Member) int32

func GetMembers(id int32, membersCount *uint32, members *Member) int32 {
	return sceNetAdhocMatchingGetMembers(id, membersCount, members)
}

//go:linkname sceNetAdhocMatchingSelectTarget sceNetAdhocMatchingSelectTarget
func sceNetAdhocMatchingSelectTarget(id int32, target *net.InAddr, optLen int32, opt unsafe.Pointer) int32

func SelectTarget(id int32, target *net.InAddr, optLen int32, opt unsafe.Pointer) int32 {
	return sceNetAdhocMatchingSelectTarget(id, target, optLen, opt)
}

//go:linkname sceNetAdhocMatchingSendData sceNetAdhocMatchingSendData
func sceNetAdhocMatchingSendData(id int32, addr *net.InAddr, dataLen int32, data unsafe.Pointer) int32

func SendData(id int32, addr *net.InAddr, dataLen int32, data unsafe.Pointer) int32 {
	return sceNetAdhocMatchingSendData(id, addr, dataLen, data)
}
