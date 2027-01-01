//go:build vita

// Generated from psp2common/kernel/backtrace.h.
package backtrace

const (
	ModeUser          Mode = 0
	ModeKernel        Mode = 1
	ModeDontExceed    Mode = 2
	ModeUnk0x00000008 Mode = 8
)

// Mode matches SceKernelBacktraceMode from psp2common/kernel/backtrace.h.
type Mode uint8

// CallFrame matches SceKernelCallFrame from psp2common/kernel/backtrace.h.
type CallFrame struct {
	Sp uintptr
	PC uintptr
}
