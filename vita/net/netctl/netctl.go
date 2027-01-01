//go:build vita

// Package netctl provides Go bindings for Vita SceNetCtl APIs.
package netctl

import "unsafe"

const (
	InfoIPAddress int32 = 14

	StateDisconnected int32 = 0
	StateConnecting   int32 = 1
	StateFinalizing   int32 = 2
	StateConnected    int32 = 3
)

// Info matches the 0x100-byte SceNetCtlInfo union.
type Info [0x100]byte

//go:linkname sceNetCtlInit sceNetCtlInit
func sceNetCtlInit() int32

//go:linkname sceNetCtlTerm sceNetCtlTerm
func sceNetCtlTerm()

//go:linkname sceNetCtlInetGetInfo sceNetCtlInetGetInfo
//go:noescape
func sceNetCtlInetGetInfo(code int32, info *Info) int32

//go:linkname sceNetCtlInetGetState sceNetCtlInetGetState
//go:noescape
func sceNetCtlInetGetState(state *int32) int32

func Init() int32 { return sceNetCtlInit() }
func Term()       { sceNetCtlTerm() }
func InetGetInfo(code int32, info *Info) int32 {
	return sceNetCtlInetGetInfo(code, info)
}
func InetGetState(state *int32) int32 { return sceNetCtlInetGetState(state) }

// IPAddress returns the NUL-terminated IPv4 address in an Info value.
func (info *Info) IPAddress() []byte {
	data := (*[16]byte)(unsafe.Pointer(&info[0]))
	length := 0
	for length < len(data) && data[length] != 0 {
		length++
	}
	return data[:length]
}
