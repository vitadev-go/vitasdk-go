//go:build vita

// Generated from psp2common/types.h.
package common

const (
	False int32 = 0
	True  int32 = 1
)

const (
	ThreadIDSelf  int32 = 0
	ProcessIDSelf int32 = 0
	UIDNamelen    int32 = 0x1f
)

// KernelSysClock matches SceKernelSysClock from psp2common/types.h.
type KernelSysClock = uint64

// IVector2 matches SceIVector2 from psp2common/types.h.
type IVector2 struct {
	X int32
	Y int32
}

// FVector2 matches SceFVector2 from psp2common/types.h.
type FVector2 struct {
	X float32
	Y float32
}

// IVector3 matches SceIVector3 from psp2common/types.h.
type IVector3 struct {
	X int32
	Y int32
	Z int32
}

// FVector3 matches SceFVector3 from psp2common/types.h.
type FVector3 struct {
	X float32
	Y float32
	Z float32
}

// IVector4 matches SceIVector4 from psp2common/types.h.
type IVector4 struct {
	X int32
	Y int32
	Z int32
	W int32
}

// FVector4 matches SceFVector4 from psp2common/types.h.
type FVector4 struct {
	X float32
	Y float32
	Z float32
	W float32
}

// IMatrix2 matches SceIMatrix2 from psp2common/types.h.
type IMatrix2 struct {
	X IVector2
	Y IVector2
}

// FMatrix2 matches SceFMatrix2 from psp2common/types.h.
type FMatrix2 struct {
	X FVector2
	Y FVector2
}

// IMatrix3 matches SceIMatrix3 from psp2common/types.h.
type IMatrix3 struct {
	X IVector3
	Y IVector3
	Z IVector3
}

// FMatrix3 matches SceFMatrix3 from psp2common/types.h.
type FMatrix3 struct {
	X FVector3
	Y FVector3
	Z FVector3
}

// IMatrix4 matches SceIMatrix4 from psp2common/types.h.
type IMatrix4 struct {
	X IVector4
	Y IVector4
	Z IVector4
	W IVector4
}

// FMatrix4 matches SceFMatrix4 from psp2common/types.h.
type FMatrix4 struct {
	X FVector4
	Y FVector4
	Z FVector4
	W FVector4
}

// FQuaternion matches SceFQuaternion from psp2common/types.h.
type FQuaternion struct {
	X float32
	Y float32
	Z float32
	W float32
}

// FColor matches SceFColor from psp2common/types.h.
type FColor struct {
	R float32
	G float32
	B float32
	A float32
}

// FPlane matches SceFPlane from psp2common/types.h.
type FPlane struct {
	A float32
	B float32
	C float32
	D float32
}
