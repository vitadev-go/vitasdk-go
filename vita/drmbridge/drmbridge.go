//go:build vita

// Generated from psp2/drmbridge.h.
package drmbridge

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
	"github.com/vitadev-go/vitasdk-go/vita/rtc"
)

// MlnpsnlAuth1Opt matches SceDrmBridgeMlnpsnlAuth1Opt from psp2/drmbridge.h.
type MlnpsnlAuth1Opt struct {
	SessionData     *SessionData
	RequestSize     common.Size
	SecureTickSize  common.Size
	ResponseSize    common.Size
	SessionDataSize common.Size
	Reserved        uint32
}

//go:linkname _sceDrmBridgeIsAllowRemotePlayDebug _sceDrmBridgeIsAllowRemotePlayDebug
func _sceDrmBridgeIsAllowRemotePlayDebug() int32

func IsAllowRemotePlayDebugRaw() int32 { return _sceDrmBridgeIsAllowRemotePlayDebug() }

//go:linkname _sceDrmBridgeMlnpsnlAuth1 _sceDrmBridgeMlnpsnlAuth1
func _sceDrmBridgeMlnpsnlAuth1(request *Auth1Request, secureTick *rtc.Tick, response *Auth1Response, opt *MlnpsnlAuth1Opt) int32

func MlnpsnlAuth1Raw(request *Auth1Request, secureTick *rtc.Tick, response *Auth1Response, opt *MlnpsnlAuth1Opt) int32 {
	return _sceDrmBridgeMlnpsnlAuth1(request, secureTick, response, opt)
}
