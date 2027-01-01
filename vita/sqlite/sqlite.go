//go:build vita

// Generated from psp2/sqlite.h.
package sqlite

import (
	"unsafe"
)

// MallocMethods matches SceSqliteMallocMethods from psp2/sqlite.h.
type MallocMethods struct {
	XMalloc  unsafe.Pointer
	XRealloc unsafe.Pointer
	XFree    unsafe.Pointer
}

//go:linkname sceSqliteConfigMallocMethods sceSqliteConfigMallocMethods
func sceSqliteConfigMallocMethods(methods *MallocMethods) int32

func ConfigMallocMethods(methods *MallocMethods) int32 { return sceSqliteConfigMallocMethods(methods) }
