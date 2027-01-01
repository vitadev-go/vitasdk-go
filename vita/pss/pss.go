//go:build vita

// Generated from psp2/pss.h.
package pss

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// CryptoHandle matches ScePssCryptoHandle from psp2/pss.h.
type CryptoHandle struct {
	FD   common.UID
	Unk1 uint32
	Size common.Size
	Unk3 uint32
}

//go:linkname pss_crypto_open pss_crypto_open
func pss_crypto_open(handle *CryptoHandle, path *byte) int32

func PssCryptoOpen(handle *CryptoHandle, path *byte) int32 { return pss_crypto_open(handle, path) }

//go:linkname pss_crypto_read pss_crypto_read
func pss_crypto_read(handle *CryptoHandle, mode *int32) *byte

func PssCryptoRead(handle *CryptoHandle, mode *int32) *byte { return pss_crypto_read(handle, mode) }

//go:linkname pss_crypto_close pss_crypto_close
func pss_crypto_close(handle *CryptoHandle) int32

func PssCryptoClose(handle *CryptoHandle) int32 { return pss_crypto_close(handle) }

//go:linkname pss_code_mem_alloc pss_code_mem_alloc
func pss_code_mem_alloc(arg0 *common.Size) unsafe.Pointer

func PssCodeMemAlloc(arg0 *common.Size) unsafe.Pointer { return pss_code_mem_alloc(arg0) }

//go:linkname pss_code_mem_flush_icache pss_code_mem_flush_icache
func pss_code_mem_flush_icache(arg0 unsafe.Pointer, arg1 common.Size)

func PssCodeMemFlushIcache(arg0 unsafe.Pointer, arg1 common.Size) {
	pss_code_mem_flush_icache(arg0, arg1)
}

//go:linkname pss_code_mem_lock pss_code_mem_lock
func pss_code_mem_lock()

func PssCodeMemLock() { pss_code_mem_lock() }

//go:linkname pss_code_mem_unlock pss_code_mem_unlock
func pss_code_mem_unlock()

func PssCodeMemUnlock() { pss_code_mem_unlock() }
