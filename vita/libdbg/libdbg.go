//go:build vita

// Generated from psp2/libdbg.h.
package libdbg

import (
	_ "unsafe"
)

const (
	LogLevelTrace   LogLevel = 0
	LogLevelDebug   LogLevel = 1
	LogLevelInfo    LogLevel = 2
	LogLevelWarning LogLevel = 3
	LogLevelError   LogLevel = 4
	NumLogLevels    LogLevel = 5
)

const (
	Component     int32 = 0
	BreakOnAssert int32 = 1
)

// LogLevel matches SceDbgLogLevel from psp2/libdbg.h.
type LogLevel uint8

//go:linkname sceDbgSetBreakOnErrorState sceDbgSetBreakOnErrorState
func sceDbgSetBreakOnErrorState(breakOnError int32)

func SetBreakOnErrorState(breakOnError int32) { sceDbgSetBreakOnErrorState(breakOnError) }

//go:linkname sceDbgSetBreakOnWarningState sceDbgSetBreakOnWarningState
func sceDbgSetBreakOnWarningState(breakOnWarning int32)

func SetBreakOnWarningState(breakOnWarning int32) { sceDbgSetBreakOnWarningState(breakOnWarning) }

//go:linkname sceDbgSetMinimumLogLevel sceDbgSetMinimumLogLevel
func sceDbgSetMinimumLogLevel(level LogLevel)

func SetMinimumLogLevel(level LogLevel) { sceDbgSetMinimumLogLevel(level) }
