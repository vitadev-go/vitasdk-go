//go:build vita

// Generated from psp2/livearea.h.
package livearea

import (
	_ "unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
	"github.com/vitadev-go/vitasdk-go/vita/rtc"
)

const (
	TargetTypeNormal TargetType = 0
	TargetTypeRetail TargetType = 1
)

// TargetType matches SceLiveAreaTargetType from psp2/livearea.h.
type TargetType uint8

//go:linkname sceLiveAreaGetStatus sceLiveAreaGetStatus
func sceLiveAreaGetStatus() int32

func GetStatus() int32 { return sceLiveAreaGetStatus() }

//go:linkname sceLiveAreaReplaceAllSync sceLiveAreaReplaceAllSync
func sceLiveAreaReplaceAllSync(contentsPath *byte) int32

func ReplaceAllSync(contentsPath *byte) int32 { return sceLiveAreaReplaceAllSync(contentsPath) }

//go:linkname sceLiveAreaReplaceAllAsync sceLiveAreaReplaceAllAsync
func sceLiveAreaReplaceAllAsync(contentsPath *byte) int32

func ReplaceAllAsync(contentsPath *byte) int32 { return sceLiveAreaReplaceAllAsync(contentsPath) }

//go:linkname sceLiveAreaReplaceAllForTitleSync sceLiveAreaReplaceAllForTitleSync
func sceLiveAreaReplaceAllForTitleSync(contentsPath *byte, titleID *byte, lastModified *rtc.Tick) int32

func ReplaceAllForTitleSync(contentsPath *byte, titleID *byte, lastModified *rtc.Tick) int32 {
	return sceLiveAreaReplaceAllForTitleSync(contentsPath, titleID, lastModified)
}

//go:linkname sceLiveAreaReplaceAllForTitleAsync sceLiveAreaReplaceAllForTitleAsync
func sceLiveAreaReplaceAllForTitleAsync(contentsPath *byte, titleID *byte, lastModified *rtc.Tick) int32

func ReplaceAllForTitleAsync(contentsPath *byte, titleID *byte, lastModified *rtc.Tick) int32 {
	return sceLiveAreaReplaceAllForTitleAsync(contentsPath, titleID, lastModified)
}

//go:linkname sceLiveAreaUpdateFrameSync sceLiveAreaUpdateFrameSync
func sceLiveAreaUpdateFrameSync(formatVersion *byte, frameXML *byte, frameXMLLength int32, contentsPath *byte, targetType TargetType) int32

func UpdateFrameSync(formatVersion *byte, frameXML *byte, frameXMLLength int32, contentsPath *byte, targetType TargetType) int32 {
	return sceLiveAreaUpdateFrameSync(formatVersion, frameXML, frameXMLLength, contentsPath, targetType)
}

//go:linkname sceLiveAreaUpdateFrameAsync sceLiveAreaUpdateFrameAsync
func sceLiveAreaUpdateFrameAsync(formatVersion *byte, frameXML *byte, frameXMLLength int32, contentsPath *byte, targetType TargetType) int32

func UpdateFrameAsync(formatVersion *byte, frameXML *byte, frameXMLLength int32, contentsPath *byte, targetType TargetType) int32 {
	return sceLiveAreaUpdateFrameAsync(formatVersion, frameXML, frameXMLLength, contentsPath, targetType)
}

//go:linkname sceLiveAreaUpdateFrameForTitleSync sceLiveAreaUpdateFrameForTitleSync
func sceLiveAreaUpdateFrameForTitleSync(formatVersion *byte, frameXML *byte, frameXMLLength int32, contentsPath *byte, targetType TargetType, titleID *byte) int32

func UpdateFrameForTitleSync(formatVersion *byte, frameXML *byte, frameXMLLength int32, contentsPath *byte, targetType TargetType, titleID *byte) int32 {
	return sceLiveAreaUpdateFrameForTitleSync(formatVersion, frameXML, frameXMLLength, contentsPath, targetType, titleID)
}

//go:linkname sceLiveAreaUpdateFrameForTitleAsync sceLiveAreaUpdateFrameForTitleAsync
func sceLiveAreaUpdateFrameForTitleAsync(formatVersion *byte, frameXML *byte, frameXMLLength int32, contentsPath *byte, targetType TargetType, titleID *byte) int32

func UpdateFrameForTitleAsync(formatVersion *byte, frameXML *byte, frameXMLLength int32, contentsPath *byte, targetType TargetType, titleID *byte) int32 {
	return sceLiveAreaUpdateFrameForTitleAsync(formatVersion, frameXML, frameXMLLength, contentsPath, targetType, titleID)
}

//go:linkname sceLiveAreaUpdateFramesForTitleSync sceLiveAreaUpdateFramesForTitleSync
func sceLiveAreaUpdateFramesForTitleSync(formatVersion *byte, frameXMLArray **byte, frameCount uint32, contentsPath *byte, targetType TargetType, titleID *byte) int32

func UpdateFramesForTitleSync(formatVersion *byte, frameXMLArray **byte, frameCount uint32, contentsPath *byte, targetType TargetType, titleID *byte) int32 {
	return sceLiveAreaUpdateFramesForTitleSync(formatVersion, frameXMLArray, frameCount, contentsPath, targetType, titleID)
}

//go:linkname sceLiveAreaUpdateFramesForTitleAsync sceLiveAreaUpdateFramesForTitleAsync
func sceLiveAreaUpdateFramesForTitleAsync(formatVersion *byte, frameXMLArray **byte, frameCount uint32, contentsPath *byte, targetType TargetType, titleID *byte) int32

func UpdateFramesForTitleAsync(formatVersion *byte, frameXMLArray **byte, frameCount uint32, contentsPath *byte, targetType TargetType, titleID *byte) int32 {
	return sceLiveAreaUpdateFramesForTitleAsync(formatVersion, frameXMLArray, frameCount, contentsPath, targetType, titleID)
}

//go:linkname sceLiveAreaGetRevision sceLiveAreaGetRevision
func sceLiveAreaGetRevision(revision *uint64) int32

func GetRevision(revision *uint64) int32 { return sceLiveAreaGetRevision(revision) }

//go:linkname sceLiveAreaGetFrameRevision sceLiveAreaGetFrameRevision
func sceLiveAreaGetFrameRevision(frameID *byte, revision *uint64) int32

func GetFrameRevision(frameID *byte, revision *uint64) int32 {
	return sceLiveAreaGetFrameRevision(frameID, revision)
}

//go:linkname sceLiveAreaGetFrameUserData sceLiveAreaGetFrameUserData
func sceLiveAreaGetFrameUserData(frameID *byte, buffer *byte, bufferSize common.Size) int32

func GetFrameUserData(frameID *byte, buffer *byte, bufferSize common.Size) int32 {
	return sceLiveAreaGetFrameUserData(frameID, buffer, bufferSize)
}

//go:linkname sceLiveAreaEnableBgAppMode sceLiveAreaEnableBgAppMode
func sceLiveAreaEnableBgAppMode() int32

func EnableBgAppMode() int32 { return sceLiveAreaEnableBgAppMode() }
