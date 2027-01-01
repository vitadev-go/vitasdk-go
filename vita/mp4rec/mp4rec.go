//go:build vita

// Generated from psp2/mp4rec.h.
package mp4rec

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	Mp4recPixelformatA8b8g8r8     PixelFormat = 0
	Mp4recPixelformatYUV420Packed PixelFormat = 0x20
)

const (
	Mp4recMode6403682mbps Mode = 0
	Mp4recMode6403681mbps Mode = 1
	Mp4recMode4802722mbps Mode = 2
	Mp4recMode4802721mbps Mode = 3
	Mp4recMode3682082mbps Mode = 4
	Mp4recMode3682081mbps Mode = 5
)

const (
	Mp4recCommonDenomTimescale int32 = 0x3a980
	Mp4recVideoTimescale       int32 = 0x7530
	Mp4recAudioTimescale       int32 = 0xbb80
	Mp4recVideoSampleDuration  int32 = 0x3e9
	Mp4recAudioSampleDuration  int32 = 0x400
	Mp4recAudioBufferSize      int32 = 0x1000
)

// PixelFormat matches SceMp4RecPixelFormat from psp2/mp4rec.h.
type PixelFormat uint8

// Mode matches SceMp4RecMode from psp2/mp4rec.h.
type Mode uint8

// Recorder matches SceMp4RecRecorder from psp2/mp4rec.h.
type Recorder struct {
	Size     common.Size
	Base     unsafe.Pointer
	BaseSize uint32
	Unk      int32
}

// InitParam matches SceMp4RecInitParam from psp2/mp4rec.h.
type InitParam struct {
	Size        common.Size
	Mode        uint32
	EncoderMem  unsafe.Pointer
	EncoderSize uint32
	AVMem       unsafe.Pointer
	AVSize      uint32
	Affinity    int32
	Priority    int32
}

// Frame matches SceMp4RecFrame from psp2/mp4rec.h.
type Frame struct {
	Size        common.Size
	Pixelformat int32
	Stride      int32
	Width       int32
	Height      int32
	Unk         [16]byte
	Buffer      unsafe.Pointer
	Reserved    uint32
}

// TermParam matches SceMp4RecTermParam from psp2/mp4rec.h.
type TermParam struct {
	Size     common.Size
	Discard  int32
	Reserved [128]uint32
	Metadata unsafe.Pointer
}

//go:linkname sceMp4RecCreateRecorder sceMp4RecCreateRecorder
func sceMp4RecCreateRecorder(rec *Recorder) int32

func CreateRecorder(rec *Recorder) int32 { return sceMp4RecCreateRecorder(rec) }

//go:linkname sceMp4RecDeleteRecorder sceMp4RecDeleteRecorder
func sceMp4RecDeleteRecorder(rec *Recorder) int32

func DeleteRecorder(rec *Recorder) int32 { return sceMp4RecDeleteRecorder(rec) }

//go:linkname sceMp4RecQueryPhysicalMemSize sceMp4RecQueryPhysicalMemSize
func sceMp4RecQueryPhysicalMemSize(rec *Recorder, mode int32, encoderSize *uint32, avSize *uint32) int32

func QueryPhysicalMemSize(rec *Recorder, mode int32, encoderSize *uint32, avSize *uint32) int32 {
	return sceMp4RecQueryPhysicalMemSize(rec, mode, encoderSize, avSize)
}

//go:linkname sceMp4RecInit sceMp4RecInit
func sceMp4RecInit(rec *Recorder, params *InitParam) int32

func Init(rec *Recorder, params *InitParam) int32 { return sceMp4RecInit(rec, params) }

//go:linkname sceMp4RecTerm sceMp4RecTerm
func sceMp4RecTerm(rec *Recorder, params *TermParam) int32

func Term(rec *Recorder, params *TermParam) int32 { return sceMp4RecTerm(rec, params) }

//go:linkname sceMp4RecCsc sceMp4RecCsc
func sceMp4RecCsc(dst *Frame, src *Frame) int32

func Csc(dst *Frame, src *Frame) int32 { return sceMp4RecCsc(dst, src) }

//go:linkname sceMp4RecAddVideoSample sceMp4RecAddVideoSample
func sceMp4RecAddVideoSample(rec *Recorder, buffer unsafe.Pointer, size int32) int32

func AddVideoSample(rec *Recorder, buffer unsafe.Pointer, size int32) int32 {
	return sceMp4RecAddVideoSample(rec, buffer, size)
}

//go:linkname sceMp4RecAddAudioSample sceMp4RecAddAudioSample
func sceMp4RecAddAudioSample(rec *Recorder, buffer unsafe.Pointer, size int32) int32

func AddAudioSample(rec *Recorder, buffer unsafe.Pointer, size int32) int32 {
	return sceMp4RecAddAudioSample(rec, buffer, size)
}
