//go:build vita

// Generated from psp2common/sblssmgr.h.
package common

const (
	SsNvsDataSystemLanguage     SsNvsDataType = 0
	SsNvsDataWLANBTAvailability SsNvsDataType = 1
	SsNvsDataUnk482             SsNvsDataType = 2
	SsNvsDataUnk4e0             SsNvsDataType = 3
	SsNvsDataUnk483             SsNvsDataType = 4
	SsNvsDataUnk486             SsNvsDataType = 5
)

const (
	Dmac5HashFlagOutputContext Dmac5HashFlag = 0x400
	Dmac5HashFlagInputContext  Dmac5HashFlag = 0x800
)

const (
	Dmac5Keyslot1c Dmac5Keyslot = 0x1c
	Dmac5Keyslot1d Dmac5Keyslot = 0x1d
	Dmac5Keyslot1e Dmac5Keyslot = 0x1e
	Dmac5Keyslot1f Dmac5Keyslot = 0x1f
)

// VisibleId matches SceVisibleId from psp2common/sblssmgr.h.
type VisibleId struct {
	VisibleID [32]uint8
}

// OpenPsId matches SceOpenPsId from psp2common/sblssmgr.h.
type OpenPsId struct {
	OpenPsid [16]uint8
}

// ConsoleId matches SceConsoleId from psp2common/sblssmgr.h.
type ConsoleId struct {
	Unk            uint16
	CompanyCode    uint16
	ProductCode    uint16
	ProductSubCode uint16
	Anon0          [1]uint32
	Unk3           [7]uint8
}

// PsCode matches ScePsCode from psp2common/sblssmgr.h.
type PsCode struct {
	CompanyCode    uint16
	ProductCode    uint16
	ProductSubCode uint16
	FactoryCode    uint16
}

// PortabilityData matches ScePortabilityData from psp2common/sblssmgr.h.
type PortabilityData struct {
	MsgSize Size
	Msg     [32]uint8
}

// SsCreatePassPhraseParam matches SceSblSsCreatePassPhraseParam from psp2common/sblssmgr.h.
type SsCreatePassPhraseParam struct {
	SecureModuleArg uint32
	Size            Size
	AccountIDText   [16]byte
}

// SsNvsDataType matches SceSblSsNvsDataType from psp2common/sblssmgr.h.
type SsNvsDataType uint8

// Dmac5HashFlag matches SceSblDmac5HashFlag from psp2common/sblssmgr.h.
type Dmac5HashFlag uint16

// Dmac5Keyslot matches SceSblDmac5Keyslot from psp2common/sblssmgr.h.
type Dmac5Keyslot uint8

// Dmac5AesCmacContext matches SceSblDmac5AesCmacContext from psp2common/sblssmgr.h.
type Dmac5AesCmacContext struct {
	State [16]uint8
}

// Dmac5HashTransformContext matches SceSblDmac5HashTransformContext from psp2common/sblssmgr.h.
type Dmac5HashTransformContext struct {
	State  [8]uint32
	Length uint64
}
