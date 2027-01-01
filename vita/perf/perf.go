//go:build vita

// Generated from psp2/perf.h.
package perf

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
)

const (
	ArmPmonSoftIncrement       ArmPmonEventCode = 0
	ArmPmonIcacheMiss          ArmPmonEventCode = 1
	ArmPmonItlbMiss            ArmPmonEventCode = 2
	ArmPmonDcacheMiss          ArmPmonEventCode = 3
	ArmPmonDcacheAccess        ArmPmonEventCode = 4
	ArmPmonDtlbMiss            ArmPmonEventCode = 5
	ArmPmonDataRead            ArmPmonEventCode = 6
	ArmPmonDataWrite           ArmPmonEventCode = 7
	ArmPmonExceptionTaken      ArmPmonEventCode = 9
	ArmPmonExceptionReturn     ArmPmonEventCode = 10
	ArmPmonWriteContextid      ArmPmonEventCode = 11
	ArmPmonSoftChangepc        ArmPmonEventCode = 12
	ArmPmonImmediateBranch     ArmPmonEventCode = 13
	ArmPmonUnaligned           ArmPmonEventCode = 15
	ArmPmonBranchMispredict    ArmPmonEventCode = 0x10
	ArmPmonCycleCount          ArmPmonEventCode = 0x11
	ArmPmonPredictBranch       ArmPmonEventCode = 0x12
	ArmPmonCoherentLfMiss      ArmPmonEventCode = 0x50
	ArmPmonCoherentLfHit       ArmPmonEventCode = 0x51
	ArmPmonIcacheStall         ArmPmonEventCode = 0x60
	ArmPmonDcacheStall         ArmPmonEventCode = 0x61
	ArmPmonMaintlbStall        ArmPmonEventCode = 0x62
	ArmPmonStrexPassed         ArmPmonEventCode = 0x63
	ArmPmonStrexFailed         ArmPmonEventCode = 0x64
	ArmPmonDataEviction        ArmPmonEventCode = 0x65
	ArmPmonIssueNoDispatch     ArmPmonEventCode = 0x66
	ArmPmonIssueEmpty          ArmPmonEventCode = 0x67
	ArmPmonInstRename          ArmPmonEventCode = 0x68
	ArmPmonPredictFuncRet      ArmPmonEventCode = 0x6e
	ArmPmonMainPipe            ArmPmonEventCode = 0x70
	ArmPmonSecondPipe          ArmPmonEventCode = 0x71
	ArmPmonLsPipe              ArmPmonEventCode = 0x72
	ArmPmonFPURename           ArmPmonEventCode = 0x73
	ArmPmonNeonRename          ArmPmonEventCode = 0x74
	ArmPmonPldStall            ArmPmonEventCode = 0x80
	ArmPmonWriteStall          ArmPmonEventCode = 0x81
	ArmPmonInstMaintlbStall    ArmPmonEventCode = 0x82
	ArmPmonDataMaintlbStall    ArmPmonEventCode = 0x83
	ArmPmonInstUtlbStall       ArmPmonEventCode = 0x84
	ArmPmonDataUtlbStall       ArmPmonEventCode = 0x85
	ArmPmonDmbStall            ArmPmonEventCode = 0x86
	ArmPmonIntegerClock        ArmPmonEventCode = 0x8a
	ArmPmonDataengineClock     ArmPmonEventCode = 0x8b
	ArmPmonIsb                 ArmPmonEventCode = 0x90
	ArmPmonDsb                 ArmPmonEventCode = 0x91
	ArmPmonDmb                 ArmPmonEventCode = 0x92
	ArmPmonExtInterrupt        ArmPmonEventCode = 0x93
	ArmPmonPleLineReqCompleted ArmPmonEventCode = 0xa0
	ArmPmonPleChannelSkipped   ArmPmonEventCode = 0xa1
	ArmPmonPleFIFOFlush        ArmPmonEventCode = 0xa2
	ArmPmonPleReqCompleted     ArmPmonEventCode = 0xa3
	ArmPmonPleFIFOOverflow     ArmPmonEventCode = 0xa4
	ArmPmonPleReqProgrammed    ArmPmonEventCode = 0xa5
)

// ArmPmonEventCode matches ScePerfArmPmonEventCode from psp2/perf.h.
type ArmPmonEventCode uint8

//go:linkname scePerfArmPmonReset scePerfArmPmonReset
func scePerfArmPmonReset(thid common.UID) int32

func ArmPmonReset(thid common.UID) int32 { return scePerfArmPmonReset(thid) }

//go:linkname scePerfArmPmonSelectEvent scePerfArmPmonSelectEvent
func scePerfArmPmonSelectEvent(thid common.UID, counter uint32, eventCode uint8) int32

func ArmPmonSelectEvent(thid common.UID, counter uint32, eventCode uint8) int32 {
	return scePerfArmPmonSelectEvent(thid, counter, eventCode)
}

//go:linkname scePerfArmPmonStart scePerfArmPmonStart
func scePerfArmPmonStart(thid common.UID) int32

func ArmPmonStart(thid common.UID) int32 { return scePerfArmPmonStart(thid) }

//go:linkname scePerfArmPmonStop scePerfArmPmonStop
func scePerfArmPmonStop(thid common.UID) int32

func ArmPmonStop(thid common.UID) int32 { return scePerfArmPmonStop(thid) }

//go:linkname scePerfArmPmonGetCounterValue scePerfArmPmonGetCounterValue
func scePerfArmPmonGetCounterValue(thid common.UID, counter uint32, value *uint32) int32

func ArmPmonGetCounterValue(thid common.UID, counter uint32, value *uint32) int32 {
	return scePerfArmPmonGetCounterValue(thid, counter, value)
}

//go:linkname scePerfArmPmonSetCounterValue scePerfArmPmonSetCounterValue
func scePerfArmPmonSetCounterValue(thid common.UID, counter uint32, value uint32) int32

func ArmPmonSetCounterValue(thid common.UID, counter uint32, value uint32) int32 {
	return scePerfArmPmonSetCounterValue(thid, counter, value)
}

//go:linkname scePerfArmPmonSoftwareIncrement scePerfArmPmonSoftwareIncrement
func scePerfArmPmonSoftwareIncrement(mask uint32) int32

func ArmPmonSoftwareIncrement(mask uint32) int32 { return scePerfArmPmonSoftwareIncrement(mask) }

//go:linkname scePerfGetTimebaseValue scePerfGetTimebaseValue
func scePerfGetTimebaseValue() uint64

func GetTimebaseValue() uint64 { return scePerfGetTimebaseValue() }

//go:linkname scePerfGetTimebaseFrequency scePerfGetTimebaseFrequency
func scePerfGetTimebaseFrequency() uint32

func GetTimebaseFrequency() uint32 { return scePerfGetTimebaseFrequency() }
