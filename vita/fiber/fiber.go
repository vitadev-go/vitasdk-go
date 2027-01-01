//go:build vita

// Generated from psp2/fiber.h.
package fiber

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	ErrorNull       ErrorCode = 0x80590001
	ErrorAlignment  ErrorCode = 0x80590002
	ErrorRange      ErrorCode = 0x80590003
	ErrorInvalid    ErrorCode = 0x80590004
	ErrorPermission ErrorCode = 0x80590005
	ErrorState      ErrorCode = 0x80590006
	ErrorBusy       ErrorCode = 0x80590007
	ErrorAgain      ErrorCode = 0x80590008
	ErrorFatal      ErrorCode = 0x80590009
)

// ErrorCode matches SceFiberErrorCode from psp2/fiber.h.
type ErrorCode uint32

// Fiber matches SceFiber from psp2/fiber.h.
type Fiber struct {
	Reserved [128]byte
}

// OptParam matches SceFiberOptParam from psp2/fiber.h.
type OptParam struct {
	Reserved [128]byte
}

// Entry matches SceFiberEntry from psp2/fiber.h.
type Entry = unsafe.Pointer

// Info matches SceFiberInfo from psp2/fiber.h.
type Info struct {
	Entry           *Entry
	ArgOnInitialize uint32
	AddrContext     unsafe.Pointer
	SizeContext     common.Size
	Name            [32]byte
	Padding         [80]uint32
}

//go:linkname _sceFiberInitializeImpl _sceFiberInitializeImpl
func _sceFiberInitializeImpl(arg0 *Fiber, name *byte, entry *Entry, argOnInitialize uint32, addrContext unsafe.Pointer, sizeContext common.Size, params *OptParam) int32

func InitializeImplRaw(arg0 *Fiber, name *byte, entry *Entry, argOnInitialize uint32, addrContext unsafe.Pointer, sizeContext common.Size, params *OptParam) int32 {
	return _sceFiberInitializeImpl(arg0, name, entry, argOnInitialize, addrContext, sizeContext, params)
}

//go:linkname sceFiberOptParamInitialize sceFiberOptParamInitialize
func sceFiberOptParamInitialize(optParam *OptParam) int32

func OptParamInitialize(optParam *OptParam) int32 { return sceFiberOptParamInitialize(optParam) }

//go:linkname sceFiberFinalize sceFiberFinalize
func sceFiberFinalize(arg0 *Fiber) int32

func Finalize(arg0 *Fiber) int32 { return sceFiberFinalize(arg0) }

//go:linkname sceFiberRun sceFiberRun
func sceFiberRun(arg0 *Fiber, argOnRunTo uint32, argOnRun *uint32) int32

func Run(arg0 *Fiber, argOnRunTo uint32, argOnRun *uint32) int32 {
	return sceFiberRun(arg0, argOnRunTo, argOnRun)
}

//go:linkname sceFiberSwitch sceFiberSwitch
func sceFiberSwitch(arg0 *Fiber, argOnRunTo uint32, argOnRun *uint32) int32

func Switch(arg0 *Fiber, argOnRunTo uint32, argOnRun *uint32) int32 {
	return sceFiberSwitch(arg0, argOnRunTo, argOnRun)
}

//go:linkname sceFiberGetSelf sceFiberGetSelf
func sceFiberGetSelf(arg0 *Fiber) int32

func GetSelf(arg0 *Fiber) int32 { return sceFiberGetSelf(arg0) }

//go:linkname sceFiberReturnToThread sceFiberReturnToThread
func sceFiberReturnToThread(argOnReturn uint32, argOnRun *uint32) int32

func ReturnToThread(argOnReturn uint32, argOnRun *uint32) int32 {
	return sceFiberReturnToThread(argOnReturn, argOnRun)
}

//go:linkname sceFiberGetInfo sceFiberGetInfo
func sceFiberGetInfo(arg0 *Fiber, fiberInfo *Info) int32

func GetInfo(arg0 *Fiber, fiberInfo *Info) int32 { return sceFiberGetInfo(arg0, fiberInfo) }
