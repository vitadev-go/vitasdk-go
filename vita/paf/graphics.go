//go:build vita

// Generated from psp2/paf/graphics.h.
package paf

import (
	_ "unsafe"
)

//go:linkname scePafGraphicsUpdateCurrentWave scePafGraphicsUpdateCurrentWave
func scePafGraphicsUpdateCurrentWave(index uint32, updateInterval float32) int32

func UpdateCurrentWave(index uint32, updateInterval float32) int32 {
	return scePafGraphicsUpdateCurrentWave(index, updateInterval)
}
