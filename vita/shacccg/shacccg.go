//go:build vita

// Generated from psp2/shacccg.h.
package shacccg

import (
	"unsafe"
)

const (
	DiagnosticLevelInfo    DiagnosticLevel = 0
	DiagnosticLevelWarning DiagnosticLevel = 1
	DiagnosticLevelError   DiagnosticLevel = 2
)

const (
	ProfileVp TargetProfile = 0
	ProfileFp TargetProfile = 1
)

const (
	SystemFiles CallbackDefaults = 0
	Trivial     CallbackDefaults = 1
)

const (
	English  Locale = 0
	Japanese Locale = 1
)

// Parameter matches SceShaccCgParameter from psp2/shacccg.h.
type Parameter = unsafe.Pointer

// CallbackOpenFile matches SceShaccCgCallbackOpenFile from psp2/shacccg.h.
type CallbackOpenFile = unsafe.Pointer

// CallbackReleaseFile matches SceShaccCgCallbackReleaseFile from psp2/shacccg.h.
type CallbackReleaseFile = unsafe.Pointer

// CallbackLocateFile matches SceShaccCgCallbackLocateFile from psp2/shacccg.h.
type CallbackLocateFile = unsafe.Pointer

// CallbackAbsolutePath matches SceShaccCgCallbackAbsolutePath from psp2/shacccg.h.
type CallbackAbsolutePath = unsafe.Pointer

// CallbackReleaseFileName matches SceShaccCgCallbackReleaseFileName from psp2/shacccg.h.
type CallbackReleaseFileName = unsafe.Pointer

// CallbackFileDate matches SceShaccCgCallbackFileDate from psp2/shacccg.h.
type CallbackFileDate = unsafe.Pointer

// DiagnosticLevel matches SceShaccCgDiagnosticLevel from psp2/shacccg.h.
type DiagnosticLevel uint8

// TargetProfile matches SceShaccCgTargetProfile from psp2/shacccg.h.
type TargetProfile uint8

// CallbackDefaults matches SceShaccCgCallbackDefaults from psp2/shacccg.h.
type CallbackDefaults uint8

// Locale matches SceShaccCgLocale from psp2/shacccg.h.
type Locale uint8

// SourceFile matches SceShaccCgSourceFile from psp2/shacccg.h.
type SourceFile struct {
	FileName *byte
	Text     *byte
	Size     uint32
}

// SourceLocation matches SceShaccCgSourceLocation from psp2/shacccg.h.
type SourceLocation struct {
	File         *SourceFile
	LineNumber   uint32
	ColumnNumber uint32
}

// CallbackList matches SceShaccCgCallbackList from psp2/shacccg.h.
type CallbackList struct {
	OpenFile        CallbackOpenFile
	ReleaseFile     CallbackReleaseFile
	LocateFile      CallbackLocateFile
	AbsolutePath    CallbackAbsolutePath
	ReleaseFileName CallbackReleaseFileName
	FileDate        CallbackFileDate
}

// CompileOptions matches SceShaccCgCompileOptions from psp2/shacccg.h.
type CompileOptions struct {
	MainSourceFile          *byte
	TargetProfile           TargetProfile
	EntryFunctionName       *byte
	SearchPathCount         uint32
	SearchPaths             **byte
	MacroDefinitionCount    uint32
	MacroDefinitions        **byte
	IncludeFileCount        uint32
	IncludeFiles            **byte
	SuppressedWarningsCount uint32
	SuppressedWarnings      *uint32
	Locale                  Locale
	UseFx                   int32
	NoStdlib                int32
	OptimizationLevel       int32
	UseFastmath             int32
	UseFastprecision        int32
	UseFastint              int32
	Field48                 int32
	WarningsAsErrors        int32
	PerformanceWarnings     int32
	WarningLevel            int32
	Pedantic                int32
	PedanticError           int32
	Field60                 int32
	Field64                 int32
}

// DiagnosticMessage matches SceShaccCgDiagnosticMessage from psp2/shacccg.h.
type DiagnosticMessage struct {
	Level    DiagnosticLevel
	Code     uint32
	Location *SourceLocation
	Message  *byte
}

// CompileOutput matches SceShaccCgCompileOutput from psp2/shacccg.h.
type CompileOutput struct {
	ProgramData     *uint8
	ProgramSize     uint32
	DiagnosticCount int32
	Diagnostics     *DiagnosticMessage
}

//go:linkname sceShaccCgInitializeCompileOptions sceShaccCgInitializeCompileOptions
func sceShaccCgInitializeCompileOptions(options *CompileOptions) int32

func InitializeCompileOptions(options *CompileOptions) int32 {
	return sceShaccCgInitializeCompileOptions(options)
}

//go:linkname sceShaccCgCompileProgram sceShaccCgCompileProgram
func sceShaccCgCompileProgram(options *CompileOptions, callbacks *CallbackList, unk int32) *CompileOutput

func CompileProgram(options *CompileOptions, callbacks *CallbackList, unk int32) *CompileOutput {
	return sceShaccCgCompileProgram(options, callbacks, unk)
}

//go:linkname sceShaccCgSetDefaultAllocator sceShaccCgSetDefaultAllocator
func sceShaccCgSetDefaultAllocator(mallocCB unsafe.Pointer, freeCB unsafe.Pointer) int32

func SetDefaultAllocator(mallocCB unsafe.Pointer, freeCB unsafe.Pointer) int32 {
	return sceShaccCgSetDefaultAllocator(mallocCB, freeCB)
}

//go:linkname sceShaccCgInitializeCallbackList sceShaccCgInitializeCallbackList
func sceShaccCgInitializeCallbackList(callbacks *CallbackList, defaults CallbackDefaults)

func InitializeCallbackList(callbacks *CallbackList, defaults CallbackDefaults) {
	sceShaccCgInitializeCallbackList(callbacks, defaults)
}

//go:linkname sceShaccCgDestroyCompileOutput sceShaccCgDestroyCompileOutput
func sceShaccCgDestroyCompileOutput(output *CompileOutput)

func DestroyCompileOutput(output *CompileOutput) { sceShaccCgDestroyCompileOutput(output) }

//go:linkname sceShaccCgReleaseCompiler sceShaccCgReleaseCompiler
func sceShaccCgReleaseCompiler()

func ReleaseCompiler() { sceShaccCgReleaseCompiler() }

//go:linkname sceShaccCgGetVersionString sceShaccCgGetVersionString
func sceShaccCgGetVersionString() *byte

func GetVersionString() *byte { return sceShaccCgGetVersionString() }
