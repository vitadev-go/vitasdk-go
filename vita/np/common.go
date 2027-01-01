//go:build vita

// Generated from psp2/np/common.h.
package np

import (
	"github.com/vitadev-go/vitasdk-go/vita/common"
)

// CommunicationId matches SceNpCommunicationId from psp2/np/common.h.
type CommunicationId struct {
	Data  [9]byte
	Term  byte
	Num   uint8
	Dummy byte
}

// CommunicationPassphrase matches SceNpCommunicationPassphrase from psp2/np/common.h.
type CommunicationPassphrase struct {
	Data [128]uint8
}

// CommunicationSignature matches SceNpCommunicationSignature from psp2/np/common.h.
type CommunicationSignature struct {
	Data [160]uint8
}

// CommunicationConfig matches SceNpCommunicationConfig from psp2/np/common.h.
type CommunicationConfig struct {
	NpCommId   *CommunicationId
	NpCommPass *CommunicationPassphrase
	NpCommSign *CommunicationSignature
}

// OptParam matches SceNpOptParam from psp2/np/common.h.
type OptParam struct {
	OptSize common.Size
}

// OnlineId matches SceNpOnlineId from psp2/np/common.h.
type OnlineId struct {
	Data [16]uint8
	Unk  [4]uint8
}

// Id matches SceNpId from psp2/np/common.h.
type Id struct {
	OnlineId OnlineId
	NpId     [8]uint8
	Unk      [8]uint8
}

// CountryCode matches SceNpCountryCode from psp2/np/common.h.
type CountryCode struct {
	Data [4]uint8
}
