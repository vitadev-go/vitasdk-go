//go:build vita

// Package sysmodule provides Go bindings for Vita system module loading.
package sysmodule

import _ "unsafe"

const ModuleNet int32 = 1

//go:linkname sceSysmoduleLoadModule sceSysmoduleLoadModule
func sceSysmoduleLoadModule(id int32) int32

// LoadModule loads a system module by its SceSysmoduleModuleId.
func LoadModule(id int32) int32 { return sceSysmoduleLoadModule(id) }
