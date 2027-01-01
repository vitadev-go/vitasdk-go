//go:build vita

// Generated from psp2/ulobjmgr.h.
package ulobjmgr

import (
	"unsafe"
)

//go:linkname _sceUlobjMgrRegisterLibultProtocolRevision _sceUlobjMgrRegisterLibultProtocolRevision
func _sceUlobjMgrRegisterLibultProtocolRevision(revision uint32) int32

func RegisterLibultProtocolRevisionRaw(revision uint32) int32 {
	return _sceUlobjMgrRegisterLibultProtocolRevision(revision)
}

//go:linkname _sceUlobjMgrStartSupportingUserlevelObject _sceUlobjMgrStartSupportingUserlevelObject
func _sceUlobjMgrStartSupportingUserlevelObject(objectCapacity uint32, sdkVersion uint32, registry *unsafe.Pointer) int32

func StartSupportingUserlevelObjectRaw(objectCapacity uint32, sdkVersion uint32, registry *unsafe.Pointer) int32 {
	return _sceUlobjMgrStartSupportingUserlevelObject(objectCapacity, sdkVersion, registry)
}

//go:linkname _sceUlobjMgrStopSupportingUserlevelObject _sceUlobjMgrStopSupportingUserlevelObject
func _sceUlobjMgrStopSupportingUserlevelObject() int32

func StopSupportingUserlevelObjectRaw() int32 { return _sceUlobjMgrStopSupportingUserlevelObject() }
