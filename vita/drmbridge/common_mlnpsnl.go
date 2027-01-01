//go:build vita

// Generated from psp2common/kernel/gcauthmgr/mlnpsnl.h.
package drmbridge

// Auth1Request matches SceSblGcAuthMgrMlnpsnlAuth1Request from psp2common/kernel/gcauthmgr/mlnpsnl.h.
type Auth1Request struct {
	Mode        uint8
	RequestData [31]uint8
}

// Auth1Response matches SceSblGcAuthMgrMlnpsnlAuth1Response from psp2common/kernel/gcauthmgr/mlnpsnl.h.
type Auth1Response struct {
	PacketType        uint8
	Phase             uint8
	PacketSize        uint8
	Reserved          [13]uint8
	ProtectedData     [96]uint8
	AuthenticationTag [16]uint8
}

// SessionData matches SceSblGcAuthMgrMlnpsnlSessionData from psp2common/kernel/gcauthmgr/mlnpsnl.h.
type SessionData struct {
	SessionKey         [16]uint8
	BindingData        [16]uint8
	PhaseOnePacketSize uint8
	Reserved           [31]uint8
}
