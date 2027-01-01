//go:build vita

// Generated from psp2common/usbserv.h.
package usbserv

const (
	ErrorUnavailable  ErrorCode = 0x80248002
	ErrorInvalidParam ErrorCode = 0x80248003
	ErrorNotSupported ErrorCode = 0x80248004
	ErrorFatal        ErrorCode = 0x802480ff
)

// ErrorCode matches SceUsbservErrorCode from psp2common/usbserv.h.
type ErrorCode uint32
