//go:build vita

// Generated from psp2/coredump_nounlink.h.
package coredump_nounlink

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

//go:linkname sceCoredumpWriteUserData sceCoredumpWriteUserData
func sceCoredumpWriteUserData(data unsafe.Pointer, size common.Size) int32

func WriteUserData(data unsafe.Pointer, size common.Size) int32 {
	return sceCoredumpWriteUserData(data, size)
}
