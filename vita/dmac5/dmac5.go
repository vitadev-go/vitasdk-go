//go:build vita

// Generated from psp2/dmac5.h.
package dmac5

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// EncDecParam matches SceSblDmac5EncDecParam from psp2/dmac5.h.
type EncDecParam struct {
	Src     unsafe.Pointer
	Dst     unsafe.Pointer
	Length  common.Size
	Key     unsafe.Pointer
	Keysize common.Size
	Iv      unsafe.Pointer
}

// HashTransformParam matches SceSblDmac5HashTransformParam from psp2/dmac5.h.
type HashTransformParam struct {
	Src     unsafe.Pointer
	Dst     unsafe.Pointer
	Length  common.Size
	Key     unsafe.Pointer
	Keysize common.Size
	Ctx     unsafe.Pointer
}

//go:linkname sceSblDmac5EncDec sceSblDmac5EncDec
func sceSblDmac5EncDec(param *EncDecParam, command uint32) int32

func EncDec(param *EncDecParam, command uint32) int32 { return sceSblDmac5EncDec(param, command) }

//go:linkname sceSblDmac5EncDecKeyGen sceSblDmac5EncDecKeyGen
func sceSblDmac5EncDecKeyGen(param *EncDecParam, keyID uint32, command uint32) int32

func EncDecKeyGen(param *EncDecParam, keyID uint32, command uint32) int32 {
	return sceSblDmac5EncDecKeyGen(param, keyID, command)
}

//go:linkname sceSblDmac5HashTransform sceSblDmac5HashTransform
func sceSblDmac5HashTransform(param *HashTransformParam, command uint32, flags uint32) int32

func HashTransform(param *HashTransformParam, command uint32, flags uint32) int32 {
	return sceSblDmac5HashTransform(param, command, flags)
}

//go:linkname sceSblDmac5HmacKeyGen sceSblDmac5HmacKeyGen
func sceSblDmac5HmacKeyGen(param *HashTransformParam, keyID uint32, command uint32, flags uint32) int32

func HmacKeyGen(param *HashTransformParam, keyID uint32, command uint32, flags uint32) int32 {
	return sceSblDmac5HmacKeyGen(param, keyID, command, flags)
}
