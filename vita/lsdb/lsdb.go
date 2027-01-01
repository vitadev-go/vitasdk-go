//go:build vita

// Generated from psp2/lsdb.h.
package lsdb

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/common"
	"github.com/vitadev-go/vitasdk-go/vita/rtc"
)

const (
	ErrorOutOfRange                    ErrorCode = 0x80101000
	ErrorInvalidArgument               ErrorCode = 0x80101001
	ErrorNoMemory                      ErrorCode = 0x80101002
	ErrorInvalidHandle                 ErrorCode = 0x80101003
	ErrorDatabaseConstraint            ErrorCode = 0x80101004
	ErrorNotFound                      ErrorCode = 0x80101005
	ErrorInvalidFilter                 ErrorCode = 0x80101007
	ErrorInvalidNewEventIdentifier     ErrorCode = 0x80101008
	ErrorRequiredAppinfoFieldMissing   ErrorCode = 0x80101009
	ErrorPageNumberOutOfRange          ErrorCode = 0x8010100b
	ErrorIconPositionOccupied          ErrorCode = 0x8010100c
	ErrorProtectedAppinfoKey           ErrorCode = 0x80101011
	ErrorDatabaseLanguageMismatch      ErrorCode = 0x801010f0
	ErrorDatabaseConfigurationMismatch ErrorCode = 0x801010f1
	ErrorDatabaseSchemaTooNew          ErrorCode = 0x801010f2
	ErrorDatabaseVersionMismatch       ErrorCode = 0x801010f3
	ErrorInvalidDatabaseVersion        ErrorCode = 0x801010f4
	ErrorDatabaseUnkF5                 ErrorCode = 0x801010f5
	ErrorDatabaseUnkFe                 ErrorCode = 0x801010fe
	ErrorDatabaseCorrupt               ErrorCode = 0x801010ff
)

const (
	OpenModeNormal  OpenMode = 0x3b
	OpenModeRebuild OpenMode = -59
)

const (
	ExtendedMemoryModeDefault ExtendedMemoryMode = 0
	ExtendedMemoryMode29Mib   ExtendedMemoryMode = 1
	ExtendedMemoryMode77Mib   ExtendedMemoryMode = 2
	ExtendedMemoryMode109Mib  ExtendedMemoryMode = 3
)

const (
	AppInfoEventInsertApplication AppInfoEventType = 0
	AppInfoEventDeleteTitleData   AppInfoEventType = 1
	AppInfoEventUpdateApplication AppInfoEventType = 2
	AppInfoEventUpdateAppInfo     AppInfoEventType = 3
)

const (
	IconTypeApplication IconType = 0
	IconTypeFolder      IconType = 5
	IconTypePower       IconType = 6
)

const (
	Icon0TypeFolder Icon0Type = 7
	Icon0TypePower  Icon0Type = 8
)

const (
	IconInfoUpdateTitle             IconInfoUpdateFlag = 1
	IconInfoUpdateIconPath          IconInfoUpdateFlag = 2
	IconInfoUpdateIcon0Type         IconInfoUpdateFlag = 4
	IconInfoUpdateCommand           IconInfoUpdateFlag = 8
	IconInfoUpdateParentalLockLevel IconInfoUpdateFlag = 0x10
	IconInfoUpdateStatus            IconInfoUpdateFlag = 0x20
	IconInfoUpdateRenderedIconBlob  IconInfoUpdateFlag = 0x40000000
	IconInfoUpdateAlternateIconPath IconInfoUpdateFlag = 0x80000000
)

const (
	DBBlobCallbackPhaseAcquire DbBlobCallbackPhase = 0
	DBBlobCallbackPhaseRelease DbBlobCallbackPhase = 1
)

const (
	ThemeSystemIconLayoutBrowser     ThemeSystemIconLayoutIndex = 0
	ThemeSystemIconLayoutVideo       ThemeSystemIconLayoutIndex = 1
	ThemeSystemIconLayoutMusic       ThemeSystemIconLayoutIndex = 2
	ThemeSystemIconLayoutPs3Link     ThemeSystemIconLayoutIndex = 3
	ThemeSystemIconLayoutParty       ThemeSystemIconLayoutIndex = 4
	ThemeSystemIconLayoutTrophy      ThemeSystemIconLayoutIndex = 5
	ThemeSystemIconLayoutMap         ThemeSystemIconLayoutIndex = 6
	ThemeSystemIconLayoutNear        ThemeSystemIconLayoutIndex = 7
	ThemeSystemIconLayoutHostCollabo ThemeSystemIconLayoutIndex = 8
	ThemeSystemIconLayoutWelcomePark ThemeSystemIconLayoutIndex = 9
	ThemeSystemIconLayoutPs4Link     ThemeSystemIconLayoutIndex = 10
	ThemeSystemIconLayoutFriend      ThemeSystemIconLayoutIndex = 11
	ThemeSystemIconLayoutEmail       ThemeSystemIconLayoutIndex = 12
	ThemeSystemIconLayoutCalendar    ThemeSystemIconLayoutIndex = 13
	ThemeSystemIconLayoutStore       ThemeSystemIconLayoutIndex = 14
	ThemeSystemIconLayoutMessage     ThemeSystemIconLayoutIndex = 15
	ThemeSystemIconLayoutParental    ThemeSystemIconLayoutIndex = 0x10
	ThemeSystemIconLayoutCamera      ThemeSystemIconLayoutIndex = 0x11
	ThemeSystemIconLayoutSettings    ThemeSystemIconLayoutIndex = 0x12
	ThemeSystemIconLayoutPower       ThemeSystemIconLayoutIndex = 0x13
)

const (
	ThemeLayoutUpdateSystemIcons ThemeLayoutUpdateFlag = 1
	ThemeLayoutUpdatePages       ThemeLayoutUpdateFlag = 2
)

const (
	ValueTypeInt64  ValueType = 0
	ValueTypeString ValueType = 1
)

const (
	FilterOperatorEqual        FilterOperator = 0
	FilterOperatorPrefix       FilterOperator = 1
	FilterOperatorNotEqual     FilterOperator = 2
	FilterOperatorBitmaskEqual FilterOperator = 3
)

const (
	FilterFlagAppinfoOnly               FilterFlags = 1
	FilterFlagIncludePageMinus100000000 FilterFlags = 2
	FilterFlagOmitIconTitleSort         FilterFlags = 4
)

const (
	NewEventUpdateFlagIconPath    NewEventUpdateFlag = 1
	NewEventUpdateFlagIconData    NewEventUpdateFlag = 2
	NewEventUpdateFlagMessage     NewEventUpdateFlag = 4
	NewEventUpdateFlagActionType  NewEventUpdateFlag = 8
	NewEventUpdateFlagTitle       NewEventUpdateFlag = 0x10
	NewEventUpdateFlagDescription NewEventUpdateFlag = 0x20
	NewEventUpdateFlagExecution   NewEventUpdateFlag = 0x40
	NewEventUpdateFlagNewFlag     NewEventUpdateFlag = 0x80
	NewEventUpdateFlagTime        NewEventUpdateFlag = 0x100
	NewEventUpdateFlagSound       NewEventUpdateFlag = 0x200
	NewEventUpdateFlagPopup       NewEventUpdateFlag = 0x400
)

const (
	LiveareaPccUpdateFlagDate           LiveAreaPccUpdateFlag = 1
	LiveareaPccUpdateFlagResourceStatus LiveAreaPccUpdateFlag = 2
	LiveareaPccUpdateFlagSignOff        LiveAreaPccUpdateFlag = 4
)

const (
	LiveareaChangeFlagFrame1             LiveAreaChangeFlag = 1
	LiveareaChangeFlagFrame2             LiveAreaChangeFlag = 2
	LiveareaChangeFlagFrame3             LiveAreaChangeFlag = 4
	LiveareaChangeFlagFrame4             LiveAreaChangeFlag = 8
	LiveareaChangeFlagFrame5             LiveAreaChangeFlag = 0x10
	LiveareaChangeFlagFrame6             LiveAreaChangeFlag = 0x20
	LiveareaChangeFlagFrame7             LiveAreaChangeFlag = 0x40
	LiveareaChangeFlagFrame8             LiveAreaChangeFlag = 0x80
	LiveareaChangeFlagFrame9             LiveAreaChangeFlag = 0x100
	LiveareaChangeFlagFrame10            LiveAreaChangeFlag = 0x200
	LiveareaChangeFlagBackgroundImage    LiveAreaChangeFlag = 0x10000
	LiveareaChangeFlagSystemFunctionZone LiveAreaChangeFlag = 0x20000
	LiveareaChangeFlagStartupImage       LiveAreaChangeFlag = 0x40000
	LiveareaChangeFlagTitleColor         LiveAreaChangeFlag = 0x80000
	LiveareaChangeFlagStyle              LiveAreaChangeFlag = 0x100000
)

const (
	LiveareaObjectTypeBackgroundImage    LiveAreaObjectType = 1
	LiveareaObjectTypeSystemFunctionZone LiveAreaObjectType = 2
	LiveareaObjectTypeStartupImage       LiveAreaObjectType = 3
	LiveareaObjectTypeFrame              LiveAreaObjectType = 4
	LiveareaObjectTypeTitleColor         LiveAreaObjectType = 5
)

const (
	LiveareaFrameElementTypeTarget     LiveAreaFrameElementType = 3
	LiveareaFrameElementTypeBackground LiveAreaFrameElementType = 4
	LiveareaFrameElementTypeImage      LiveAreaFrameElementType = 5
	LiveareaFrameElementTypeText       LiveAreaFrameElementType = 6
)

const (
	LiveareaHorizontalAlignmentCenter       LiveAreaHorizontalAlignment = 0
	LiveareaHorizontalAlignmentLeft         LiveAreaHorizontalAlignment = 1
	LiveareaHorizontalAlignmentRight        LiveAreaHorizontalAlignment = 2
	LiveareaHorizontalAlignmentOutsideLeft  LiveAreaHorizontalAlignment = 3
	LiveareaHorizontalAlignmentOutsideRight LiveAreaHorizontalAlignment = 4
)

const (
	LiveareaVerticalAlignmentCenter        LiveAreaVerticalAlignment = 0
	LiveareaVerticalAlignmentTop           LiveAreaVerticalAlignment = 1
	LiveareaVerticalAlignmentBottom        LiveAreaVerticalAlignment = 2
	LiveareaVerticalAlignmentOutsideTop    LiveAreaVerticalAlignment = 3
	LiveareaVerticalAlignmentOutsideBottom LiveAreaVerticalAlignment = 4
)

const (
	LiveareaElementOriginFrame      LiveAreaElementOrigin = 2
	LiveareaElementOriginBackground LiveAreaElementOrigin = 4
	LiveareaElementOriginImage      LiveAreaElementOrigin = 5
)

const (
	LiveareaFrameMultiModeOrdered LiveAreaFrameMultiMode = 0
	LiveareaFrameMultiModeRandom  LiveAreaFrameMultiMode = 1
)

const (
	LiveareaCompatibilityModeAny         LiveAreaCompatibilityMode = 0
	LiveareaCompatibilityModeUnspecified LiveAreaCompatibilityMode = 1
	LiveareaCompatibilityModeOn          LiveAreaCompatibilityMode = 2
	LiveareaCompatibilityModeOff         LiveAreaCompatibilityMode = 3
)

const (
	ThemePageLayoutCount       int32 = 10
	ThemeSystemIconLayoutCount int32 = 0x14
	ThemeLocalizedStringCount  int32 = 0x14
)

// ErrorCode matches SceLsdbErrorCode from psp2/lsdb.h.
type ErrorCode uint32

// OpenMode matches SceLsdbOpenMode from psp2/lsdb.h.
type OpenMode int8

// String matches SceLsdbString from psp2/lsdb.h.
type String struct {
	Data     *byte
	Length   common.Size
	Reserved uint32
}

// Utf16String matches SceLsdbUtf16String from psp2/lsdb.h.
type Utf16String struct {
	Data     *uint16
	Length   common.Size
	Reserved uint32
}

// AppDatabase matches SceLsdbAppDatabase from psp2/lsdb.h.
type AppDatabase struct {
	Token unsafe.Pointer
}

// QueryContext matches SceLsdbQueryContext from psp2/lsdb.h.
type QueryContext struct {
	State unsafe.Pointer
}

// AppInfo matches SceLsdbAppInfo from psp2/lsdb.h.
type AppInfo struct {
	Data    unsafe.Pointer
	Control unsafe.Pointer
}

// ExtendedMemoryMode matches SceLsdbExtendedMemoryMode from psp2/lsdb.h.
type ExtendedMemoryMode uint8

// AppInfoEventType matches SceLsdbAppInfoEventType from psp2/lsdb.h.
type AppInfoEventType uint8

// AppInfoObserverCallback matches SceLsdbAppInfoObserverCallback from psp2/lsdb.h.
type AppInfoObserverCallback = unsafe.Pointer

// AppInfoObserver matches SceLsdbAppInfoObserver from psp2/lsdb.h.
type AppInfoObserver struct {
	Callback AppInfoObserverCallback
	UserData unsafe.Pointer
}

// AppInfoArray matches SceLsdbAppInfoArray from psp2/lsdb.h.
type AppInfoArray struct {
	Data     *AppInfo
	Count    common.Size
	Capacity common.Size
}

// Int32Array matches SceLsdbInt32Array from psp2/lsdb.h.
type Int32Array struct {
	Data     *int32
	Count    common.Size
	Capacity common.Size
}

// StringArray matches SceLsdbStringArray from psp2/lsdb.h.
type StringArray struct {
	Data     *String
	Count    common.Size
	Capacity common.Size
}

// PageInfo matches SceLsdbPageInfo from psp2/lsdb.h.
type PageInfo struct {
	ThemeFile       String
	BackgroundColor uint32
	TextureWidth    uint32
	TextureHeight   uint32
	ImageWidth      uint32
	ImageHeight     uint32
	Reserved01      uint32
}

// PageInfoRef matches SceLsdbPageInfoRef from psp2/lsdb.h.
type PageInfoRef struct {
	Object  *PageInfo
	Control unsafe.Pointer
}

// PageInfoRefArray matches SceLsdbPageInfoRefArray from psp2/lsdb.h.
type PageInfoRefArray struct {
	Data     *PageInfoRef
	Count    common.Size
	Capacity common.Size
}

// SpecialPageInfo matches SceLsdbSpecialPageInfo from psp2/lsdb.h.
type SpecialPageInfo struct {
	TitleIDs   StringArray
	Reserved   uint32
	ChildCount common.Size
	PageNo     int32
}

// SpecialPageInfoRef matches SceLsdbSpecialPageInfoRef from psp2/lsdb.h.
type SpecialPageInfoRef struct {
	Object  *SpecialPageInfo
	Control unsafe.Pointer
}

// IconType matches SceLsdbIconType from psp2/lsdb.h.
type IconType uint8

// Icon0Type matches SceLsdbIcon0Type from psp2/lsdb.h.
type Icon0Type uint8

// IconInfo matches SceLsdbIconInfo from psp2/lsdb.h.
type IconInfo struct {
	RowID             int64
	Position          int32
	Title             String
	IconPath          String
	Type              int32
	TitleID           String
	Icon0Type         int32
	Command           String
	ParentalLockLevel int32
	Status            int32
	SpecialPage       SpecialPageInfoRef
}

// IconInfoRef matches SceLsdbIconInfoRef from psp2/lsdb.h.
type IconInfoRef struct {
	Object  *IconInfo
	Control unsafe.Pointer
}

// IconInfoRefArray matches SceLsdbIconInfoRefArray from psp2/lsdb.h.
type IconInfoRefArray struct {
	Data     *IconInfoRef
	Count    common.Size
	Capacity common.Size
}

// IconInfoRefArrayRef matches SceLsdbIconInfoRefArrayRef from psp2/lsdb.h.
type IconInfoRefArrayRef struct {
	Object  *IconInfoRefArray
	Control unsafe.Pointer
}

// IconInfoRefArrayRefArray matches SceLsdbIconInfoRefArrayRefArray from psp2/lsdb.h.
type IconInfoRefArrayRefArray struct {
	Data     *IconInfoRefArrayRef
	Count    common.Size
	Capacity common.Size
}

// IconInfoUpdateFlag matches SceLsdbIconInfoUpdateFlag from psp2/lsdb.h.
type IconInfoUpdateFlag uint32

// DbBlobCallbackPhase matches SceLsdbDbBlobCallbackPhase from psp2/lsdb.h.
type DbBlobCallbackPhase uint8

// DbBlobCallback matches SceLsdbDbBlobCallback from psp2/lsdb.h.
type DbBlobCallback = unsafe.Pointer

// DbBlobConfig matches SceLsdbDbBlobConfig from psp2/lsdb.h.
type DbBlobConfig struct {
	TypeTag      uint32
	DatabaseName String
	TableName    String
	ColumnName   String
	RowID        int64
	Writable     int32
	Callback     DbBlobCallback
	UserData     unsafe.Pointer
}

// DbBlob matches SceLsdbDbBlob from psp2/lsdb.h.
type DbBlob struct {
	Vtable         unsafe.Pointer
	Reserved       uint32
	Mutex          [32]uint8
	Config         *DbBlobConfig
	DatabaseHandle unsafe.Pointer
	BlobHandle     unsafe.Pointer
	Position       common.Size
}

// DbBlobRef matches SceLsdbDbBlobRef from psp2/lsdb.h.
type DbBlobRef struct {
	Object  *DbBlob
	Control unsafe.Pointer
}

// ThemePageLayout matches SceLsdbThemePageLayout from psp2/lsdb.h.
type ThemePageLayout struct {
	ImageFilePath     String
	ThumbnailFilePath String
	WaveType          int32
	FontColor         uint32
	FontShadow        uint8
	Padding           [3]uint8
}

// ThemeSystemIconLayout matches SceLsdbThemeSystemIconLayout from psp2/lsdb.h.
type ThemeSystemIconLayout struct {
	IconFilePath String
	PagePosition int32
	IconPosition int32
}

// ThemeSystemIconLayoutIndex matches SceLsdbThemeSystemIconLayoutIndex from psp2/lsdb.h.
type ThemeSystemIconLayoutIndex uint8

// ThemeLayoutUpdateFlag matches SceLsdbThemeLayoutUpdateFlag from psp2/lsdb.h.
type ThemeLayoutUpdateFlag uint8

// LocalizedThemeStrings matches SceLsdbLocalizedThemeStrings from psp2/lsdb.h.
type LocalizedThemeStrings struct {
	Selected  Utf16String
	Localized [20]Utf16String
}

// ThemeStartScreenLayout matches SceLsdbThemeStartScreenLayout from psp2/lsdb.h.
type ThemeStartScreenLayout struct {
	FilePath                    String
	DateLayout                  int32
	DateColor                   uint32
	NotificationBackgroundColor uint32
	NotificationBorderColor     uint32
	NotificationFontColor       uint32
}

// ThemeInformationBarLayout matches SceLsdbThemeInformationBarLayout from psp2/lsdb.h.
type ThemeInformationBarLayout struct {
	BarColor          uint32
	IndicatorColor    uint32
	NoticeFontColor   uint32
	NoticeGlowColor   uint32
	NoNoticeFilePath  String
	NewNoticeFilePath String
}

// ThemeLayout matches SceLsdbThemeLayout from psp2/lsdb.h.
type ThemeLayout struct {
	ThemeRootPath           String
	PackageFlag             int32
	PageLayouts             [10]ThemePageLayout
	BackgroundMusicFilePath String
	BasePageFilePath        String
	CurrentPageFilePath     String
	SystemIconLayouts       [20]ThemeSystemIconLayout
	StartScreen             ThemeStartScreenLayout
	InformationBar          ThemeInformationBarLayout
	ContentVersion          uint32
	LocalizedTitles         LocalizedThemeStrings
	LocalizedProviders      LocalizedThemeStrings
	PackageImageFilePath    String
	StartPreviewFilePath    String
	HomePreviewFilePath     String
	FormatVersion           String
	ParsedFormatVersion     int32
	LastModifiedTime        rtc.Tick
}

// ThemeLayoutRef matches SceLsdbThemeLayoutRef from psp2/lsdb.h.
type ThemeLayoutRef struct {
	Object  *ThemeLayout
	Control unsafe.Pointer
}

// ThemeInfo matches SceLsdbThemeInfo from psp2/lsdb.h.
type ThemeInfo struct {
	Vtable               unsafe.Pointer
	ThemeID              String
	Type                 int32
	PackageImageFilePath String
	HomePreviewFilePath  String
	StartPreviewFilePath String
	Title                Utf16String
	Provider             Utf16String
	ContentVersion       uint32
	Padding              uint32
	LastModifiedTime     rtc.Tick
	Size                 common.Size
}

// ValueType matches SceLsdbValueType from psp2/lsdb.h.
type ValueType uint8

// Value matches SceLsdbValue from psp2/lsdb.h.
type Value struct {
	Type int32
	Data [1]uint64
}

// ValueArray matches SceLsdbValueArray from psp2/lsdb.h.
type ValueArray struct {
	Data     *Value
	Count    common.Size
	Capacity common.Size
}

// FilterOperator matches SceLsdbFilterOperator from psp2/lsdb.h.
type FilterOperator uint8

// AppInfoFilter matches SceLsdbAppInfoFilter from psp2/lsdb.h.
type AppInfoFilter struct {
	Key       uint32
	Values    ValueArray
	Reserved  uint32
	Operation int32
	Mask      uint64
	Next      *AppInfoFilter
}

// FilterFlags matches SceLsdbFilterFlags from psp2/lsdb.h.
type FilterFlags uint8

// NewEventDatabase matches SceLsdbNewEventDatabase from psp2/lsdb.h.
type NewEventDatabase struct {
	NotificationFlag *uint32
}

// NewEventSelector matches SceLsdbNewEventSelector from psp2/lsdb.h.
type NewEventSelector struct {
	TitleID String
	ItemID  String
	RowID   int64
}

// NewEvent matches SceLsdbNewEvent from psp2/lsdb.h.
type NewEvent struct {
	TitleID        String
	ItemID         String
	RowID          int64
	MessageType    int64
	ActionTypeLow  uint32
	NewFlag        uint8
	PopupFlag      uint8
	Padding        [2]uint8
	IconPath       String
	IconData       unsafe.Pointer
	IconDataSize   common.Size
	MessageArgs    [9]String
	Title          String
	Description    String
	ExecMode       uint32
	ExecTitleID    String
	ExecArgument   String
	UpdateTime     String
	SoundID        int32
	SoundVolume    float32
	Hash           uint32
	ActionTypeHigh uint32
}

// NewEventRef matches SceLsdbNewEventRef from psp2/lsdb.h.
type NewEventRef struct {
	Object  *NewEvent
	Control unsafe.Pointer
}

// NewEventRefArray matches SceLsdbNewEventRefArray from psp2/lsdb.h.
type NewEventRefArray struct {
	Data     *NewEventRef
	Count    common.Size
	Capacity common.Size
}

// NewEventUpdateFlag matches SceLsdbNewEventUpdateFlag from psp2/lsdb.h.
type NewEventUpdateFlag uint16

// TimeRange matches SceLsdbTimeRange from psp2/lsdb.h.
type TimeRange struct {
	Start rtc.Tick
	End   rtc.Tick
}

// LiveAreaPccInfo matches SceLsdbLiveAreaPccInfo from psp2/lsdb.h.
type LiveAreaPccInfo struct {
	UpdateDate     rtc.Tick
	ResourceStatus int32
	SignOff        int32
}

// LiveAreaPccUpdateFlag matches SceLsdbLiveAreaPccUpdateFlag from psp2/lsdb.h.
type LiveAreaPccUpdateFlag uint8

// LiveAreaChangeFlag matches SceLsdbLiveAreaChangeFlag from psp2/lsdb.h.
type LiveAreaChangeFlag uint32

// LiveAreaSfEntry matches SceLsdbLiveAreaSfEntry from psp2/lsdb.h.
type LiveAreaSfEntry struct {
	Type   int32
	Target String
}

// LiveAreaObjectType matches SceLsdbLiveAreaObjectType from psp2/lsdb.h.
type LiveAreaObjectType uint8

// LiveAreaObject matches SceLsdbLiveAreaObject from psp2/lsdb.h.
type LiveAreaObject struct {
	Vtable unsafe.Pointer
	Type   int32
}

// LiveAreaBackgroundImage matches SceLsdbLiveAreaBackgroundImage from psp2/lsdb.h.
type LiveAreaBackgroundImage struct {
	Vtable     unsafe.Pointer
	Type       int32
	SourcePath String
}

// LiveAreaSystemFunctionZone matches SceLsdbLiveAreaSystemFunctionZone from psp2/lsdb.h.
type LiveAreaSystemFunctionZone struct {
	Vtable        unsafe.Pointer
	Type          int32
	Entries       *LiveAreaSfEntry
	EntryCount    common.Size
	EntryCapacity common.Size
	Reserved      uint32
}

// LiveAreaStartupImage matches SceLsdbLiveAreaStartupImage from psp2/lsdb.h.
type LiveAreaStartupImage struct {
	Vtable     unsafe.Pointer
	Type       int32
	SourcePath String
}

// LiveAreaTitleColor matches SceLsdbLiveAreaTitleColor from psp2/lsdb.h.
type LiveAreaTitleColor struct {
	Vtable unsafe.Pointer
	Type   int32
	Red    float32
	Green  float32
	Blue   float32
	Alpha  float32
}

// LiveAreaObjectListNode matches SceLsdbLiveAreaObjectListNode from psp2/lsdb.h.
type LiveAreaObjectListNode struct {
	Previous *LiveAreaObjectListNode
	Next     *LiveAreaObjectListNode
	Object   *LiveAreaObject
}

// LiveAreaFrameElementType matches SceLsdbLiveAreaFrameElementType from psp2/lsdb.h.
type LiveAreaFrameElementType uint8

// LiveAreaHorizontalAlignment matches SceLsdbLiveAreaHorizontalAlignment from psp2/lsdb.h.
type LiveAreaHorizontalAlignment uint8

// LiveAreaVerticalAlignment matches SceLsdbLiveAreaVerticalAlignment from psp2/lsdb.h.
type LiveAreaVerticalAlignment uint8

// LiveAreaElementOrigin matches SceLsdbLiveAreaElementOrigin from psp2/lsdb.h.
type LiveAreaElementOrigin uint8

// LiveAreaFrameMultiMode matches SceLsdbLiveAreaFrameMultiMode from psp2/lsdb.h.
type LiveAreaFrameMultiMode uint8

// LiveAreaCompatibilityMode matches SceLsdbLiveAreaCompatibilityMode from psp2/lsdb.h.
type LiveAreaCompatibilityMode uint8

// LiveAreaFrameElement matches SceLsdbLiveAreaFrameElement from psp2/lsdb.h.
type LiveAreaFrameElement struct {
	Vtable unsafe.Pointer
	Type   int32
}

// LiveAreaVisualElement matches SceLsdbLiveAreaVisualElement from psp2/lsdb.h.
type LiveAreaVisualElement struct {
	Vtable              unsafe.Pointer
	Type                int32
	HorizontalAlignment int32
	VerticalAlignment   int32
	Width               int32
	Height              int32
	X                   int32
	Y                   int32
	HasX                uint8
	HasY                uint8
	Padding             [2]uint8
}

// LiveAreaTargetElement matches SceLsdbLiveAreaTargetElement from psp2/lsdb.h.
type LiveAreaTargetElement struct {
	Element            LiveAreaFrameElement
	Target             String
	RequiredAppVersion String
}

// LiveAreaBackgroundElement matches SceLsdbLiveAreaBackgroundElement from psp2/lsdb.h.
type LiveAreaBackgroundElement struct {
	Visual     LiveAreaVisualElement
	SourcePath String
}

// LiveAreaImageElement matches SceLsdbLiveAreaImageElement from psp2/lsdb.h.
type LiveAreaImageElement struct {
	Visual     LiveAreaVisualElement
	SourcePath String
	Origin     int32
}

// LiveAreaTextElement matches SceLsdbLiveAreaTextElement from psp2/lsdb.h.
type LiveAreaTextElement struct {
	Visual                LiveAreaVisualElement
	TextAlignment         int32
	VerticalTextAlignment int32
	LineAlignment         int32
	Origin                int32
	LineSpacing           int32
	LineBreak             uint8
	WordWrap              uint8
	Ellipsis              uint8
	WordScroll            uint8
	PreBreak              uint8
	Padding               [3]uint8
	MarginTop             int32
	MarginBottom          int32
	MarginLeft            int32
	MarginRight           int32
	TitleSegmentIndex     int32
	TextLayout            [28]uint8
}

// LiveAreaFrameItem matches SceLsdbLiveAreaFrameItem from psp2/lsdb.h.
type LiveAreaFrameItem struct {
	TimeRange         TimeRange
	IsDefault         uint8
	Padding           uint8
	MinimumAge        uint16
	MaximumAge        uint16
	CompatibilityMode uint16
	Target            *LiveAreaTargetElement
	Elements          **LiveAreaFrameElement
	ElementCount      common.Size
	ElementCapacity   common.Size
	Reserved1         [2]uint32
}

// LiveAreaFrame matches SceLsdbLiveAreaFrame from psp2/lsdb.h.
type LiveAreaFrame struct {
	Vtable           unsafe.Pointer
	ObjectType       int32
	FrameID          String
	MultiMode        int32
	AutoFlipInterval uint32
	Revision         int64
	IsRetailOverride uint8
	UserData         String
	Items            **LiveAreaFrameItem
	ItemCount        common.Size
	ItemCapacity     common.Size
}

// LiveAreaFrameList matches SceLsdbLiveAreaFrameList from psp2/lsdb.h.
type LiveAreaFrameList struct {
	Style               String
	FormatVersion       String
	ContentRevision     int64
	ParsedFormatVersion int32
	ObjectListHead      *LiveAreaObjectListNode
	ObjectCount         common.Size
	ModifiedDate        rtc.Tick
}

// LiveAreaFrameListRef matches SceLsdbLiveAreaFrameListRef from psp2/lsdb.h.
type LiveAreaFrameListRef struct {
	Object  *LiveAreaFrameList
	Control unsafe.Pointer
}

// LiveAreaParser matches SceLsdbLiveAreaParser from psp2/lsdb.h.
type LiveAreaParser struct {
	ContentsPath              String
	FilterHardwareModel       uint8
	FallbackToDefaultTemplate uint8
	UsingDefaultTemplate      uint8
	Padding                   uint8
	ParsedFrames              *LiveAreaFrameList
	ParsedFramesControl       unsafe.Pointer
	LanguageIndex             *int32
	Country                   *byte
	ContentRating             int32
	FilterByCurrentTime       uint8
	DisableLiveItemFiltering  uint8
	Unused                    uint8
	UseAdNetworkClock         uint8
	CompatibilityMode         int32
	SelectedLanguageIndex     int32
	SelectedCountry           String
}

// IconLayoutEntry matches SceLsdbIconLayoutEntry from psp2/lsdb.h.
type IconLayoutEntry struct {
	PageNo              int32
	Position            int32
	ParentPageNo        int32
	ParentPosition      int32
	ParentTitleID       *byte
	ParentTitleIDLength common.Size
}

// ContentRatingCallback matches SceLsdbContentRatingCallback from psp2/lsdb.h.
type ContentRatingCallback = unsafe.Pointer

// AppInfoCallback matches SceLsdbAppInfoCallback from psp2/lsdb.h.
type AppInfoCallback = unsafe.Pointer

//go:linkname sceLsdbAppDatabaseInit sceLsdbAppDatabaseInit
func sceLsdbAppDatabaseInit(database *AppDatabase) *AppDatabase

func AppDatabaseInit(database *AppDatabase) *AppDatabase { return sceLsdbAppDatabaseInit(database) }

//go:linkname sceLsdbAppDatabaseInit2 sceLsdbAppDatabaseInit2
func sceLsdbAppDatabaseInit2(database *AppDatabase) *AppDatabase

func AppDatabaseInit2(database *AppDatabase) *AppDatabase { return sceLsdbAppDatabaseInit2(database) }

//go:linkname sceLsdbAppDatabaseEnd sceLsdbAppDatabaseEnd
func sceLsdbAppDatabaseEnd(database *AppDatabase) *AppDatabase

func AppDatabaseEnd(database *AppDatabase) *AppDatabase { return sceLsdbAppDatabaseEnd(database) }

//go:linkname sceLsdbAppDatabaseEnd2 sceLsdbAppDatabaseEnd2
func sceLsdbAppDatabaseEnd2(database *AppDatabase) *AppDatabase

func AppDatabaseEnd2(database *AppDatabase) *AppDatabase { return sceLsdbAppDatabaseEnd2(database) }

//go:linkname sceLsdbGetIconsInPageRange sceLsdbGetIconsInPageRange
func sceLsdbGetIconsInPageRange(database *AppDatabase, firstPageNo int32, pageCount common.Size, iconsByPage *IconInfoRefArrayRefArray) int32

func GetIconsInPageRange(database *AppDatabase, firstPageNo int32, pageCount common.Size, iconsByPage *IconInfoRefArrayRefArray) int32 {
	return sceLsdbGetIconsInPageRange(database, firstPageNo, pageCount, iconsByPage)
}

//go:linkname sceLsdbGetPageInfo sceLsdbGetPageInfo
func sceLsdbGetPageInfo(database *AppDatabase, firstPageNo int32, pageCount common.Size, pages *PageInfoRefArray) int32

func GetPageInfo(database *AppDatabase, firstPageNo int32, pageCount common.Size, pages *PageInfoRefArray) int32 {
	return sceLsdbGetPageInfo(database, firstPageNo, pageCount, pages)
}

//go:linkname sceLsdbReplaceIconsInPages sceLsdbReplaceIconsInPages
func sceLsdbReplaceIconsInPages(database *AppDatabase, pageNos *Int32Array, iconsByPage *IconInfoRefArrayRefArray) int32

func ReplaceIconsInPages(database *AppDatabase, pageNos *Int32Array, iconsByPage *IconInfoRefArrayRefArray) int32 {
	return sceLsdbReplaceIconsInPages(database, pageNos, iconsByPage)
}

//go:linkname sceLsdbUpdateIconInfo sceLsdbUpdateIconInfo
func sceLsdbUpdateIconInfo(database *AppDatabase, pageNo int32, iconInfo *IconInfoRef, updateMask uint32, iconData unsafe.Pointer, iconDataSize common.Size) int32

func UpdateIconInfo(database *AppDatabase, pageNo int32, iconInfo *IconInfoRef, updateMask uint32, iconData unsafe.Pointer, iconDataSize common.Size) int32 {
	return sceLsdbUpdateIconInfo(database, pageNo, iconInfo, updateMask, iconData, iconDataSize)
}

//go:linkname sceLsdbInsertIcon sceLsdbInsertIcon
func sceLsdbInsertIcon(database *AppDatabase, pageNo int32, iconInfo *IconInfoRef) int32

func InsertIcon(database *AppDatabase, pageNo int32, iconInfo *IconInfoRef) int32 {
	return sceLsdbInsertIcon(database, pageNo, iconInfo)
}

//go:linkname sceLsdbDeleteIconByTitleId sceLsdbDeleteIconByTitleId
func sceLsdbDeleteIconByTitleId(database *AppDatabase, titleID *String) int32

func DeleteIconByTitleId(database *AppDatabase, titleID *String) int32 {
	return sceLsdbDeleteIconByTitleId(database, titleID)
}

//go:linkname sceLsdbMoveIcons sceLsdbMoveIcons
func sceLsdbMoveIcons(database *AppDatabase, sourcePageNos *Int32Array, sourcePositions *Int32Array, destinationPageNos *Int32Array, destinationPositions *Int32Array) int32

func MoveIcons(database *AppDatabase, sourcePageNos *Int32Array, sourcePositions *Int32Array, destinationPageNos *Int32Array, destinationPositions *Int32Array) int32 {
	return sceLsdbMoveIcons(database, sourcePageNos, sourcePositions, destinationPageNos, destinationPositions)
}

//go:linkname sceLsdbGetIconReservedBlob sceLsdbGetIconReservedBlob
func sceLsdbGetIconReservedBlob(database *AppDatabase, rowID *int64, error *int32) DbBlobRef

func GetIconReservedBlob(database *AppDatabase, rowID *int64, error *int32) DbBlobRef {
	return sceLsdbGetIconReservedBlob(database, rowID, error)
}

//go:linkname sceLsdbUpdatePages sceLsdbUpdatePages
func sceLsdbUpdatePages(database *AppDatabase, pageNos *Int32Array, pages *PageInfoRefArray) int32

func UpdatePages(database *AppDatabase, pageNos *Int32Array, pages *PageInfoRefArray) int32 {
	return sceLsdbUpdatePages(database, pageNos, pages)
}

//go:linkname sceLsdbInsertPage sceLsdbInsertPage
func sceLsdbInsertPage(database *AppDatabase, pageNo int32, icons *IconInfoRefArray, pageInfo *PageInfo) int32

func InsertPage(database *AppDatabase, pageNo int32, icons *IconInfoRefArray, pageInfo *PageInfo) int32 {
	return sceLsdbInsertPage(database, pageNo, icons, pageInfo)
}

//go:linkname sceLsdbDeletePage sceLsdbDeletePage
func sceLsdbDeletePage(database *AppDatabase, pageNo int32) int32

func DeletePage(database *AppDatabase, pageNo int32) int32 {
	return sceLsdbDeletePage(database, pageNo)
}

//go:linkname sceLsdbInsertIconWithParent sceLsdbInsertIconWithParent
func sceLsdbInsertIconWithParent(database *AppDatabase, pageNo int32, childIconInfo *IconInfoRef, folderIconInfo *IconInfoRef, iconData unsafe.Pointer, iconDataSize common.Size) int32

func InsertIconWithParent(database *AppDatabase, pageNo int32, childIconInfo *IconInfoRef, folderIconInfo *IconInfoRef, iconData unsafe.Pointer, iconDataSize common.Size) int32 {
	return sceLsdbInsertIconWithParent(database, pageNo, childIconInfo, folderIconInfo, iconData, iconDataSize)
}

//go:linkname sceLsdbGetPageCount sceLsdbGetPageCount
func sceLsdbGetPageCount(database *AppDatabase) int32

func GetPageCount(database *AppDatabase) int32 { return sceLsdbGetPageCount(database) }

//go:linkname sceLsdbGetIconCountInPageRange sceLsdbGetIconCountInPageRange
func sceLsdbGetIconCountInPageRange(database *AppDatabase, firstPageNo int32, pageCount common.Size) int32

func GetIconCountInPageRange(database *AppDatabase, firstPageNo int32, pageCount common.Size) int32 {
	return sceLsdbGetIconCountInPageRange(database, firstPageNo, pageCount)
}

//go:linkname sceLsdbGetCountedIconCount sceLsdbGetCountedIconCount
func sceLsdbGetCountedIconCount(database *AppDatabase) int32

func GetCountedIconCount(database *AppDatabase) int32 { return sceLsdbGetCountedIconCount(database) }

//go:linkname sceLsdbGetFolderPageNosByTitle sceLsdbGetFolderPageNosByTitle
func sceLsdbGetFolderPageNosByTitle(database *AppDatabase, title *String, pageNos *Int32Array) int32

func GetFolderPageNosByTitle(database *AppDatabase, title *String, pageNos *Int32Array) int32 {
	return sceLsdbGetFolderPageNosByTitle(database, title, pageNos)
}

//go:linkname sceLsdbGetAppInfoFromDatabase sceLsdbGetAppInfoFromDatabase
func sceLsdbGetAppInfoFromDatabase(database *AppDatabase, titleID *String, appInfo *AppInfo) int32

func GetAppInfoFromDatabase(database *AppDatabase, titleID *String, appInfo *AppInfo) int32 {
	return sceLsdbGetAppInfoFromDatabase(database, titleID, appInfo)
}

//go:linkname sceLsdbGetAppInfoValueFromDatabase sceLsdbGetAppInfoValueFromDatabase
func sceLsdbGetAppInfoValueFromDatabase(database *AppDatabase, titleID *String, key uint32, value *Value) int32

func GetAppInfoValueFromDatabase(database *AppDatabase, titleID *String, key uint32, value *Value) int32 {
	return sceLsdbGetAppInfoValueFromDatabase(database, titleID, key, value)
}

//go:linkname sceLsdbAppInfoExists sceLsdbAppInfoExists
func sceLsdbAppInfoExists(database *AppDatabase, titleID *String) int32

func AppInfoExists(database *AppDatabase, titleID *String) int32 {
	return sceLsdbAppInfoExists(database, titleID)
}

//go:linkname sceLsdbGetIconInfoByTitleId sceLsdbGetIconInfoByTitleId
func sceLsdbGetIconInfoByTitleId(database *AppDatabase, titleID *String, iconInfo *IconInfoRef, pageNo *int32, useFallback int32) int32

func GetIconInfoByTitleId(database *AppDatabase, titleID *String, iconInfo *IconInfoRef, pageNo *int32, useFallback int32) int32 {
	return sceLsdbGetIconInfoByTitleId(database, titleID, iconInfo, pageNo, useFallback)
}

//go:linkname sceLsdbGetIconInfoById sceLsdbGetIconInfoById
func sceLsdbGetIconInfoById(database *AppDatabase, reserved01 *int32, pageNo *int32, iconInfo *IconInfoRef) int32

func GetIconInfoById(database *AppDatabase, reserved01 *int32, pageNo *int32, iconInfo *IconInfoRef) int32 {
	return sceLsdbGetIconInfoById(database, reserved01, pageNo, iconInfo)
}

//go:linkname sceLsdbGetFilteredTitleIdsFromDatabase sceLsdbGetFilteredTitleIdsFromDatabase
func sceLsdbGetFilteredTitleIdsFromDatabase(database *AppDatabase, filter *AppInfoFilter, titleIDs *StringArray, flags uint32) int32

func GetFilteredTitleIdsFromDatabase(database *AppDatabase, filter *AppInfoFilter, titleIDs *StringArray, flags uint32) int32 {
	return sceLsdbGetFilteredTitleIdsFromDatabase(database, filter, titleIDs, flags)
}

//go:linkname sceLsdbGetRecentlyUsedTitleIdsByCategoriesFromDatabase sceLsdbGetRecentlyUsedTitleIdsByCategoriesFromDatabase
func sceLsdbGetRecentlyUsedTitleIdsByCategoriesFromDatabase(database *AppDatabase, categories **byte, categoryCount common.Size, maxTitleCount int32, titleIDs *StringArray) int32

func GetRecentlyUsedTitleIdsByCategoriesFromDatabase(database *AppDatabase, categories **byte, categoryCount common.Size, maxTitleCount int32, titleIDs *StringArray) int32 {
	return sceLsdbGetRecentlyUsedTitleIdsByCategoriesFromDatabase(database, categories, categoryCount, maxTitleCount, titleIDs)
}

//go:linkname sceLsdbResolveUriTitleIdFromDatabase sceLsdbResolveUriTitleIdFromDatabase
func sceLsdbResolveUriTitleIdFromDatabase(database *AppDatabase, uri *byte, titleID *String, flags uint32) int32

func ResolveUriTitleIdFromDatabase(database *AppDatabase, uri *byte, titleID *String, flags uint32) int32 {
	return sceLsdbResolveUriTitleIdFromDatabase(database, uri, titleID, flags)
}

//go:linkname sceLsdbGetUriPrefixesFromDatabase sceLsdbGetUriPrefixesFromDatabase
func sceLsdbGetUriPrefixesFromDatabase(database *AppDatabase, schemes **byte, schemeCount common.Size, uriPrefixes *StringArray) int32

func GetUriPrefixesFromDatabase(database *AppDatabase, schemes **byte, schemeCount common.Size, uriPrefixes *StringArray) int32 {
	return sceLsdbGetUriPrefixesFromDatabase(database, schemes, schemeCount, uriPrefixes)
}

//go:linkname sceLsdbInsertApplication sceLsdbInsertApplication
func sceLsdbInsertApplication(database *AppDatabase, appInfo *AppInfo, pageNo int32, iconInfo *IconInfoRef, additionalAppInfo *AppInfoArray) int32

func InsertApplication(database *AppDatabase, appInfo *AppInfo, pageNo int32, iconInfo *IconInfoRef, additionalAppInfo *AppInfoArray) int32 {
	return sceLsdbInsertApplication(database, appInfo, pageNo, iconInfo, additionalAppInfo)
}

//go:linkname sceLsdbDeleteTitleData sceLsdbDeleteTitleData
func sceLsdbDeleteTitleData(database *AppDatabase, titleID *String, deleteSpecialPage int32, pageNo *int32) int32

func DeleteTitleData(database *AppDatabase, titleID *String, deleteSpecialPage int32, pageNo *int32) int32 {
	return sceLsdbDeleteTitleData(database, titleID, deleteSpecialPage, pageNo)
}

//go:linkname sceLsdbUpdateApplication sceLsdbUpdateApplication
func sceLsdbUpdateApplication(database *AppDatabase, appInfo *AppInfo, iconInfo *IconInfoRef, additionalAppInfo *AppInfoArray) int32

func UpdateApplication(database *AppDatabase, appInfo *AppInfo, iconInfo *IconInfoRef, additionalAppInfo *AppInfoArray) int32 {
	return sceLsdbUpdateApplication(database, appInfo, iconInfo, additionalAppInfo)
}

//go:linkname sceLsdbReplaceApplication sceLsdbReplaceApplication
func sceLsdbReplaceApplication(database *AppDatabase, appInfo *AppInfo, iconInfo *IconInfoRef, updateIconTitle int32, additionalAppInfo *AppInfoArray) int32

func ReplaceApplication(database *AppDatabase, appInfo *AppInfo, iconInfo *IconInfoRef, updateIconTitle int32, additionalAppInfo *AppInfoArray) int32 {
	return sceLsdbReplaceApplication(database, appInfo, iconInfo, updateIconTitle, additionalAppInfo)
}

//go:linkname sceLsdbSetAppInfoValueMaskedFromDatabase sceLsdbSetAppInfoValueMaskedFromDatabase
func sceLsdbSetAppInfoValueMaskedFromDatabase(database *AppDatabase, titleID *String, key uint32, value *Value, mask uint64) int32

func SetAppInfoValueMaskedFromDatabase(database *AppDatabase, titleID *String, key uint32, value *Value, mask uint64) int32 {
	return sceLsdbSetAppInfoValueMaskedFromDatabase(database, titleID, key, value, mask)
}

//go:linkname sceLsdbGetConfigStringFromDatabase sceLsdbGetConfigStringFromDatabase
func sceLsdbGetConfigStringFromDatabase(database *AppDatabase, key uint32, defaultValue *byte) String

func GetConfigStringFromDatabase(database *AppDatabase, key uint32, defaultValue *byte) String {
	return sceLsdbGetConfigStringFromDatabase(database, key, defaultValue)
}

//go:linkname sceLsdbGetConfigInt64FromDatabase sceLsdbGetConfigInt64FromDatabase
func sceLsdbGetConfigInt64FromDatabase(database *AppDatabase, key uint32, defaultValue int64) int64

func GetConfigInt64FromDatabase(database *AppDatabase, key uint32, defaultValue int64) int64 {
	return sceLsdbGetConfigInt64FromDatabase(database, key, defaultValue)
}

//go:linkname sceLsdbSetConfigStringFromDatabase sceLsdbSetConfigStringFromDatabase
func sceLsdbSetConfigStringFromDatabase(database *AppDatabase, key uint32, value *byte) int32

func SetConfigStringFromDatabase(database *AppDatabase, key uint32, value *byte) int32 {
	return sceLsdbSetConfigStringFromDatabase(database, key, value)
}

//go:linkname sceLsdbSetConfigInt64MaskedFromDatabase sceLsdbSetConfigInt64MaskedFromDatabase
func sceLsdbSetConfigInt64MaskedFromDatabase(database *AppDatabase, key uint32, value int64, mask uint64) int32

func SetConfigInt64MaskedFromDatabase(database *AppDatabase, key uint32, value int64, mask uint64) int32 {
	return sceLsdbSetConfigInt64MaskedFromDatabase(database, key, value, mask)
}

//go:linkname sceLsdbUpdateThemeLayout sceLsdbUpdateThemeLayout
func sceLsdbUpdateThemeLayout(database *AppDatabase, layout *ThemeLayoutRef, updateFlags uint32) int32

func UpdateThemeLayout(database *AppDatabase, layout *ThemeLayoutRef, updateFlags uint32) int32 {
	return sceLsdbUpdateThemeLayout(database, layout, updateFlags)
}

//go:linkname sceLsdbReplaceTheme sceLsdbReplaceTheme
func sceLsdbReplaceTheme(database *AppDatabase, themeInfo *ThemeInfo, localizedTitles *LocalizedThemeStrings, localizedProviders *LocalizedThemeStrings) int32

func ReplaceTheme(database *AppDatabase, themeInfo *ThemeInfo, localizedTitles *LocalizedThemeStrings, localizedProviders *LocalizedThemeStrings) int32 {
	return sceLsdbReplaceTheme(database, themeInfo, localizedTitles, localizedProviders)
}

//go:linkname sceLsdbDeleteTheme sceLsdbDeleteTheme
func sceLsdbDeleteTheme(database *AppDatabase, themeID *String) int32

func DeleteTheme(database *AppDatabase, themeID *String) int32 {
	return sceLsdbDeleteTheme(database, themeID)
}

//go:linkname sceLsdbDeleteAllThemes sceLsdbDeleteAllThemes
func sceLsdbDeleteAllThemes(database *AppDatabase) int32

func DeleteAllThemes(database *AppDatabase) int32 { return sceLsdbDeleteAllThemes(database) }

//go:linkname sceLsdbGetThemeCount sceLsdbGetThemeCount
func sceLsdbGetThemeCount(database *AppDatabase) int32

func GetThemeCount(database *AppDatabase) int32 { return sceLsdbGetThemeCount(database) }

//go:linkname sceLsdbAppDatabaseBeginTransaction sceLsdbAppDatabaseBeginTransaction
func sceLsdbAppDatabaseBeginTransaction(database *AppDatabase) int32

func AppDatabaseBeginTransaction(database *AppDatabase) int32 {
	return sceLsdbAppDatabaseBeginTransaction(database)
}

//go:linkname sceLsdbAppDatabaseEndTransaction sceLsdbAppDatabaseEndTransaction
func sceLsdbAppDatabaseEndTransaction(database *AppDatabase, databaseVersionOrRollback int32) int32

func AppDatabaseEndTransaction(database *AppDatabase, databaseVersionOrRollback int32) int32 {
	return sceLsdbAppDatabaseEndTransaction(database, databaseVersionOrRollback)
}

//go:linkname sceLsdbGetAllAppInfo sceLsdbGetAllAppInfo
func sceLsdbGetAllAppInfo(database *AppDatabase, callback AppInfoCallback, userData unsafe.Pointer) int32

func GetAllAppInfo(database *AppDatabase, callback AppInfoCallback, userData unsafe.Pointer) int32 {
	return sceLsdbGetAllAppInfo(database, callback, userData)
}

//go:linkname sceLsdbRegisterAppInfoObserver sceLsdbRegisterAppInfoObserver
func sceLsdbRegisterAppInfoObserver(observer *AppInfoObserver, callback AppInfoObserverCallback, userData unsafe.Pointer) int32

func RegisterAppInfoObserver(observer *AppInfoObserver, callback AppInfoObserverCallback, userData unsafe.Pointer) int32 {
	return sceLsdbRegisterAppInfoObserver(observer, callback, userData)
}

//go:linkname sceLsdbUnregisterAppInfoObserver sceLsdbUnregisterAppInfoObserver
func sceLsdbUnregisterAppInfoObserver(observer *AppInfoObserver) int32

func UnregisterAppInfoObserver(observer *AppInfoObserver) int32 {
	return sceLsdbUnregisterAppInfoObserver(observer)
}

//go:linkname sceLsdbQueryContextInit sceLsdbQueryContextInit
func sceLsdbQueryContextInit(context *QueryContext) *QueryContext

func QueryContextInit(context *QueryContext) *QueryContext { return sceLsdbQueryContextInit(context) }

//go:linkname sceLsdbQueryContextInit2 sceLsdbQueryContextInit2
func sceLsdbQueryContextInit2(context *QueryContext) *QueryContext

func QueryContextInit2(context *QueryContext) *QueryContext { return sceLsdbQueryContextInit2(context) }

//go:linkname sceLsdbQueryContextClose sceLsdbQueryContextClose
func sceLsdbQueryContextClose(context *QueryContext) int32

func QueryContextClose(context *QueryContext) int32 { return sceLsdbQueryContextClose(context) }

//go:linkname sceLsdbQueryContextEnd sceLsdbQueryContextEnd
func sceLsdbQueryContextEnd(context *QueryContext) *QueryContext

func QueryContextEnd(context *QueryContext) *QueryContext { return sceLsdbQueryContextEnd(context) }

//go:linkname sceLsdbQueryContextEnd2 sceLsdbQueryContextEnd2
func sceLsdbQueryContextEnd2(context *QueryContext) *QueryContext

func QueryContextEnd2(context *QueryContext) *QueryContext { return sceLsdbQueryContextEnd2(context) }

//go:linkname sceLsdbQueryContextOpen sceLsdbQueryContextOpen
func sceLsdbQueryContextOpen(context *QueryContext) int32

func QueryContextOpen(context *QueryContext) int32 { return sceLsdbQueryContextOpen(context) }

//go:linkname sceLsdbQueryGetAppInfo sceLsdbQueryGetAppInfo
func sceLsdbQueryGetAppInfo(context *QueryContext, titleID *String, appInfo *AppInfo) int32

func QueryGetAppInfo(context *QueryContext, titleID *String, appInfo *AppInfo) int32 {
	return sceLsdbQueryGetAppInfo(context, titleID, appInfo)
}

//go:linkname sceLsdbQueryGetAppInfoValue sceLsdbQueryGetAppInfoValue
func sceLsdbQueryGetAppInfoValue(context *QueryContext, titleID *String, key uint32, value *Value) int32

func QueryGetAppInfoValue(context *QueryContext, titleID *String, key uint32, value *Value) int32 {
	return sceLsdbQueryGetAppInfoValue(context, titleID, key, value)
}

//go:linkname sceLsdbQueryAppInfoExists sceLsdbQueryAppInfoExists
func sceLsdbQueryAppInfoExists(context *QueryContext, titleID *String) int32

func QueryAppInfoExists(context *QueryContext, titleID *String) int32 {
	return sceLsdbQueryAppInfoExists(context, titleID)
}

//go:linkname sceLsdbQueryGetIconInfo sceLsdbQueryGetIconInfo
func sceLsdbQueryGetIconInfo(context *QueryContext, titleID *String, iconInfo *IconInfoRef, useFallback int32) int32

func QueryGetIconInfo(context *QueryContext, titleID *String, iconInfo *IconInfoRef, useFallback int32) int32 {
	return sceLsdbQueryGetIconInfo(context, titleID, iconInfo, useFallback)
}

//go:linkname sceLsdbQueryGetFilteredTitleIds sceLsdbQueryGetFilteredTitleIds
func sceLsdbQueryGetFilteredTitleIds(context *QueryContext, filter *AppInfoFilter, titleIDs *StringArray, flags uint32) int32

func QueryGetFilteredTitleIds(context *QueryContext, filter *AppInfoFilter, titleIDs *StringArray, flags uint32) int32 {
	return sceLsdbQueryGetFilteredTitleIds(context, filter, titleIDs, flags)
}

//go:linkname sceLsdbQueryGetRecentlyUsedTitleIdsByCategories sceLsdbQueryGetRecentlyUsedTitleIdsByCategories
func sceLsdbQueryGetRecentlyUsedTitleIdsByCategories(context *QueryContext, categories **byte, categoryCount common.Size, maxTitleCount int32, titleIDs *StringArray) int32

func QueryGetRecentlyUsedTitleIdsByCategories(context *QueryContext, categories **byte, categoryCount common.Size, maxTitleCount int32, titleIDs *StringArray) int32 {
	return sceLsdbQueryGetRecentlyUsedTitleIdsByCategories(context, categories, categoryCount, maxTitleCount, titleIDs)
}

//go:linkname sceLsdbQueryResolveUriTitleId sceLsdbQueryResolveUriTitleId
func sceLsdbQueryResolveUriTitleId(context *QueryContext, uri *byte, titleID *String, flags uint32) int32

func QueryResolveUriTitleId(context *QueryContext, uri *byte, titleID *String, flags uint32) int32 {
	return sceLsdbQueryResolveUriTitleId(context, uri, titleID, flags)
}

//go:linkname sceLsdbQueryGetUriPrefixes sceLsdbQueryGetUriPrefixes
func sceLsdbQueryGetUriPrefixes(context *QueryContext, schemes **byte, schemeCount common.Size, uriPrefixes *StringArray) int32

func QueryGetUriPrefixes(context *QueryContext, schemes **byte, schemeCount common.Size, uriPrefixes *StringArray) int32 {
	return sceLsdbQueryGetUriPrefixes(context, schemes, schemeCount, uriPrefixes)
}

//go:linkname sceLsdbQueryGetConfigString sceLsdbQueryGetConfigString
func sceLsdbQueryGetConfigString(context *QueryContext, key uint32, defaultValue *byte) String

func QueryGetConfigString(context *QueryContext, key uint32, defaultValue *byte) String {
	return sceLsdbQueryGetConfigString(context, key, defaultValue)
}

//go:linkname sceLsdbQueryGetConfigInt64 sceLsdbQueryGetConfigInt64
func sceLsdbQueryGetConfigInt64(context *QueryContext, key uint32, defaultValue int64) int64

func QueryGetConfigInt64(context *QueryContext, key uint32, defaultValue int64) int64 {
	return sceLsdbQueryGetConfigInt64(context, key, defaultValue)
}

//go:linkname sceLsdbQueryContextTestAndClearFlag sceLsdbQueryContextTestAndClearFlag
func sceLsdbQueryContextTestAndClearFlag(context *QueryContext, clear int32) int32

func QueryContextTestAndClearFlag(context *QueryContext, clear int32) int32 {
	return sceLsdbQueryContextTestAndClearFlag(context, clear)
}

//go:linkname sceLsdbQueryGetThemeIds sceLsdbQueryGetThemeIds
func sceLsdbQueryGetThemeIds(context *QueryContext, themeIDs *StringArray) int32

func QueryGetThemeIds(context *QueryContext, themeIDs *StringArray) int32 {
	return sceLsdbQueryGetThemeIds(context, themeIDs)
}

//go:linkname sceLsdbQueryGetTheme sceLsdbQueryGetTheme
func sceLsdbQueryGetTheme(context *QueryContext, themeID *String, languageIndex int32, themeInfo *ThemeInfo) int32

func QueryGetTheme(context *QueryContext, themeID *String, languageIndex int32, themeInfo *ThemeInfo) int32 {
	return sceLsdbQueryGetTheme(context, themeID, languageIndex, themeInfo)
}

//go:linkname sceLsdbQueryGetTotalThemeSize sceLsdbQueryGetTotalThemeSize
func sceLsdbQueryGetTotalThemeSize(context *QueryContext) int64

func QueryGetTotalThemeSize(context *QueryContext) int64 {
	return sceLsdbQueryGetTotalThemeSize(context)
}

//go:linkname sceLsdbSetAppInfoValueMasked sceLsdbSetAppInfoValueMasked
func sceLsdbSetAppInfoValueMasked(titleID *String, key uint32, value *Value, mask uint64) int32

func SetAppInfoValueMasked(titleID *String, key uint32, value *Value, mask uint64) int32 {
	return sceLsdbSetAppInfoValueMasked(titleID, key, value, mask)
}

//go:linkname sceLsdbGetAppInfoValue sceLsdbGetAppInfoValue
func sceLsdbGetAppInfoValue(titleID *String, key uint32, value *Value) int32

func GetAppInfoValue(titleID *String, key uint32, value *Value) int32 {
	return sceLsdbGetAppInfoValue(titleID, key, value)
}

//go:linkname sceLsdbSetConfigString sceLsdbSetConfigString
func sceLsdbSetConfigString(key uint32, value *byte) int32

func SetConfigString(key uint32, value *byte) int32 { return sceLsdbSetConfigString(key, value) }

//go:linkname sceLsdbSetConfigInt64Masked sceLsdbSetConfigInt64Masked
func sceLsdbSetConfigInt64Masked(key uint32, value int64, mask uint64) int32

func SetConfigInt64Masked(key uint32, value int64, mask uint64) int32 {
	return sceLsdbSetConfigInt64Masked(key, value, mask)
}

//go:linkname sceLsdbRefreshAppInfo sceLsdbRefreshAppInfo
func sceLsdbRefreshAppInfo(appInfo *AppInfo) int32

func RefreshAppInfo(appInfo *AppInfo) int32 { return sceLsdbRefreshAppInfo(appInfo) }

//go:linkname sceLsdbGetStitleKeyForLanguage sceLsdbGetStitleKeyForLanguage
func sceLsdbGetStitleKeyForLanguage(languageIndex int32) uint32

func GetStitleKeyForLanguage(languageIndex int32) uint32 {
	return sceLsdbGetStitleKeyForLanguage(languageIndex)
}

//go:linkname sceLsdbGetStitle sceLsdbGetStitle
func sceLsdbGetStitle(appInfo *AppInfo) *byte

func GetStitle(appInfo *AppInfo) *byte { return sceLsdbGetStitle(appInfo) }

//go:linkname sceLsdbGetTitle sceLsdbGetTitle
func sceLsdbGetTitle(appInfo *AppInfo) *byte

func GetTitle(appInfo *AppInfo) *byte { return sceLsdbGetTitle(appInfo) }

//go:linkname sceLsdbGetLiveAreaContentsPath sceLsdbGetLiveAreaContentsPath
func sceLsdbGetLiveAreaContentsPath(appInfo *AppInfo) *byte

func GetLiveAreaContentsPath(appInfo *AppInfo) *byte { return sceLsdbGetLiveAreaContentsPath(appInfo) }

//go:linkname sceLsdbGetOriginalPath sceLsdbGetOriginalPath
func sceLsdbGetOriginalPath(appInfo *AppInfo) *byte

func GetOriginalPath(appInfo *AppInfo) *byte { return sceLsdbGetOriginalPath(appInfo) }

//go:linkname sceLsdbGetAttribute sceLsdbGetAttribute
func sceLsdbGetAttribute(appInfo *AppInfo) int64

func GetAttribute(appInfo *AppInfo) int64 { return sceLsdbGetAttribute(appInfo) }

//go:linkname sceLsdbGetLiveAreaType sceLsdbGetLiveAreaType
func sceLsdbGetLiveAreaType(appInfo *AppInfo) int64

func GetLiveAreaType(appInfo *AppInfo) int64 { return sceLsdbGetLiveAreaType(appInfo) }

//go:linkname sceLsdbGetTotalMemoryBudget sceLsdbGetTotalMemoryBudget
func sceLsdbGetTotalMemoryBudget(appInfo *AppInfo) int64

func GetTotalMemoryBudget(appInfo *AppInfo) int64 { return sceLsdbGetTotalMemoryBudget(appInfo) }

//go:linkname sceLsdbGetCategory sceLsdbGetCategory
func sceLsdbGetCategory(appInfo *AppInfo) *byte

func GetCategory(appInfo *AppInfo) *byte { return sceLsdbGetCategory(appInfo) }

//go:linkname sceLsdbIsCategoryGda sceLsdbIsCategoryGda
func sceLsdbIsCategoryGda(appInfo *AppInfo) int32

func IsCategoryGda(appInfo *AppInfo) int32 { return sceLsdbIsCategoryGda(appInfo) }

//go:linkname sceLsdbGetPromoteAttribute sceLsdbGetPromoteAttribute
func sceLsdbGetPromoteAttribute(appInfo *AppInfo) int64

func GetPromoteAttribute(appInfo *AppInfo) int64 { return sceLsdbGetPromoteAttribute(appInfo) }

//go:linkname sceLsdbGetName sceLsdbGetName
func sceLsdbGetName(appInfo *AppInfo) *byte

func GetName(appInfo *AppInfo) *byte { return sceLsdbGetName(appInfo) }

//go:linkname sceLsdbGetForegroundTitleId sceLsdbGetForegroundTitleId
func sceLsdbGetForegroundTitleId(appInfo *AppInfo) *byte

func GetForegroundTitleId(appInfo *AppInfo) *byte { return sceLsdbGetForegroundTitleId(appInfo) }

//go:linkname sceLsdbGetBackgroundTitleId sceLsdbGetBackgroundTitleId
func sceLsdbGetBackgroundTitleId(appInfo *AppInfo) *byte

func GetBackgroundTitleId(appInfo *AppInfo) *byte { return sceLsdbGetBackgroundTitleId(appInfo) }

//go:linkname sceLsdbGetTitleId sceLsdbGetTitleId
func sceLsdbGetTitleId(appInfo *AppInfo) *byte

func GetTitleId(appInfo *AppInfo) *byte { return sceLsdbGetTitleId(appInfo) }

//go:linkname sceLsdbGetShellApplicationType sceLsdbGetShellApplicationType
func sceLsdbGetShellApplicationType(appInfo *AppInfo) int64

func GetShellApplicationType(appInfo *AppInfo) int64 { return sceLsdbGetShellApplicationType(appInfo) }

//go:linkname sceLsdbGetSelfPath sceLsdbGetSelfPath
func sceLsdbGetSelfPath(appInfo *AppInfo) *byte

func GetSelfPath(appInfo *AppInfo) *byte { return sceLsdbGetSelfPath(appInfo) }

//go:linkname sceLsdbGetPhysicalContiguousMemoryBudget sceLsdbGetPhysicalContiguousMemoryBudget
func sceLsdbGetPhysicalContiguousMemoryBudget(appInfo *AppInfo) int64

func GetPhysicalContiguousMemoryBudget(appInfo *AppInfo) int64 {
	return sceLsdbGetPhysicalContiguousMemoryBudget(appInfo)
}

//go:linkname sceLsdbGetBootParamAttribute sceLsdbGetBootParamAttribute
func sceLsdbGetBootParamAttribute(appInfo *AppInfo) int64

func GetBootParamAttribute(appInfo *AppInfo) int64 { return sceLsdbGetBootParamAttribute(appInfo) }

//go:linkname sceLsdbGetAppVer sceLsdbGetAppVer
func sceLsdbGetAppVer(appInfo *AppInfo) *byte

func GetAppVer(appInfo *AppInfo) *byte { return sceLsdbGetAppVer(appInfo) }

//go:linkname sceLsdbGetContentId sceLsdbGetContentId
func sceLsdbGetContentId(appInfo *AppInfo) *byte

func GetContentId(appInfo *AppInfo) *byte { return sceLsdbGetContentId(appInfo) }

//go:linkname sceLsdbGetNpCommunicationId sceLsdbGetNpCommunicationId
func sceLsdbGetNpCommunicationId(appInfo *AppInfo) *byte

func GetNpCommunicationId(appInfo *AppInfo) *byte { return sceLsdbGetNpCommunicationId(appInfo) }

//go:linkname sceLsdbGetSystemVersion sceLsdbGetSystemVersion
func sceLsdbGetSystemVersion(appInfo *AppInfo) int64

func GetSystemVersion(appInfo *AppInfo) int64 { return sceLsdbGetSystemVersion(appInfo) }

//go:linkname sceLsdbGetType sceLsdbGetType
func sceLsdbGetType(appInfo *AppInfo) int32

func GetType(appInfo *AppInfo) int32 { return sceLsdbGetType(appInfo) }

//go:linkname sceLsdbGetAppMetadataLocationType sceLsdbGetAppMetadataLocationType
func sceLsdbGetAppMetadataLocationType(appInfo *AppInfo) int32

func GetAppMetadataLocationType(appInfo *AppInfo) int32 {
	return sceLsdbGetAppMetadataLocationType(appInfo)
}

//go:linkname sceLsdbGetDiscId sceLsdbGetDiscId
func sceLsdbGetDiscId(appInfo *AppInfo) *byte

func GetDiscId(appInfo *AppInfo) *byte { return sceLsdbGetDiscId(appInfo) }

//go:linkname sceLsdbGetGameDataId sceLsdbGetGameDataId
func sceLsdbGetGameDataId(appInfo *AppInfo) *byte

func GetGameDataId(appInfo *AppInfo) *byte { return sceLsdbGetGameDataId(appInfo) }

//go:linkname sceLsdbGetParentalLevel sceLsdbGetParentalLevel
func sceLsdbGetParentalLevel(appInfo *AppInfo) int64

func GetParentalLevel(appInfo *AppInfo) int64 { return sceLsdbGetParentalLevel(appInfo) }

//go:linkname sceLsdbGetBootable sceLsdbGetBootable
func sceLsdbGetBootable(appInfo *AppInfo) int64

func GetBootable(appInfo *AppInfo) int64 { return sceLsdbGetBootable(appInfo) }

//go:linkname sceLsdbGetLiveAreaSystemVersion sceLsdbGetLiveAreaSystemVersion
func sceLsdbGetLiveAreaSystemVersion(appInfo *AppInfo) uint32

func GetLiveAreaSystemVersion(appInfo *AppInfo) uint32 {
	return sceLsdbGetLiveAreaSystemVersion(appInfo)
}

//go:linkname sceLsdbGetLiveAreaActivityDisabled sceLsdbGetLiveAreaActivityDisabled
func sceLsdbGetLiveAreaActivityDisabled(appInfo *AppInfo) uint32

func GetLiveAreaActivityDisabled(appInfo *AppInfo) uint32 {
	return sceLsdbGetLiveAreaActivityDisabled(appInfo)
}

//go:linkname sceLsdbGetBootInstallDir sceLsdbGetBootInstallDir
func sceLsdbGetBootInstallDir(appInfo *AppInfo) *byte

func GetBootInstallDir(appInfo *AppInfo) *byte { return sceLsdbGetBootInstallDir(appInfo) }

//go:linkname sceLsdbIsGameCategoryOrLiveAreaSystemVersion1Or2 sceLsdbIsGameCategoryOrLiveAreaSystemVersion1Or2
func sceLsdbIsGameCategoryOrLiveAreaSystemVersion1Or2(appInfo *AppInfo) int32

func IsGameCategoryOrLiveAreaSystemVersion1Or2(appInfo *AppInfo) int32 {
	return sceLsdbIsGameCategoryOrLiveAreaSystemVersion1Or2(appInfo)
}

//go:linkname sceLsdbIsGameOrEgCategory sceLsdbIsGameOrEgCategory
func sceLsdbIsGameOrEgCategory(appInfo *AppInfo) int32

func IsGameOrEgCategory(appInfo *AppInfo) int32 { return sceLsdbIsGameOrEgCategory(appInfo) }

//go:linkname sceLsdbIsLiveAreaActivitySupported sceLsdbIsLiveAreaActivitySupported
func sceLsdbIsLiveAreaActivitySupported(appInfo *AppInfo) int32

func IsLiveAreaActivitySupported(appInfo *AppInfo) int32 {
	return sceLsdbIsLiveAreaActivitySupported(appInfo)
}

//go:linkname sceLsdbGetContentLocation sceLsdbGetContentLocation
func sceLsdbGetContentLocation(appInfo *AppInfo) *byte

func GetContentLocation(appInfo *AppInfo) *byte { return sceLsdbGetContentLocation(appInfo) }

//go:linkname sceLsdbGetPic0Path sceLsdbGetPic0Path
func sceLsdbGetPic0Path(appInfo *AppInfo) *byte

func GetPic0Path(appInfo *AppInfo) *byte { return sceLsdbGetPic0Path(appInfo) }

//go:linkname sceLsdbGetLiveAreaPreviewDisabled sceLsdbGetLiveAreaPreviewDisabled
func sceLsdbGetLiveAreaPreviewDisabled(appInfo *AppInfo) int32

func GetLiveAreaPreviewDisabled(appInfo *AppInfo) int32 {
	return sceLsdbGetLiveAreaPreviewDisabled(appInfo)
}

//go:linkname sceLsdbGetLastLaunchTime sceLsdbGetLastLaunchTime
func sceLsdbGetLastLaunchTime(appInfo *AppInfo) *byte

func GetLastLaunchTime(appInfo *AppInfo) *byte { return sceLsdbGetLastLaunchTime(appInfo) }

//go:linkname sceLsdbGetUpdateStatus sceLsdbGetUpdateStatus
func sceLsdbGetUpdateStatus(appInfo *AppInfo) int64

func GetUpdateStatus(appInfo *AppInfo) int64 { return sceLsdbGetUpdateStatus(appInfo) }

//go:linkname sceLsdbGetSupportUri sceLsdbGetSupportUri
func sceLsdbGetSupportUri(appInfo *AppInfo) *byte

func GetSupportUri(appInfo *AppInfo) *byte { return sceLsdbGetSupportUri(appInfo) }

//go:linkname sceLsdbGetInstallDirSavedataAdd1 sceLsdbGetInstallDirSavedataAdd1
func sceLsdbGetInstallDirSavedataAdd1(appInfo *AppInfo) *byte

func GetInstallDirSavedataAdd1(appInfo *AppInfo) *byte {
	return sceLsdbGetInstallDirSavedataAdd1(appInfo)
}

//go:linkname sceLsdbGetExtendedMemoryMode sceLsdbGetExtendedMemoryMode
func sceLsdbGetExtendedMemoryMode(appInfo *AppInfo) int64

func GetExtendedMemoryMode(appInfo *AppInfo) int64 { return sceLsdbGetExtendedMemoryMode(appInfo) }

//go:linkname sceLsdbGetLiveAreaCompatibilityMode sceLsdbGetLiveAreaCompatibilityMode
func sceLsdbGetLiveAreaCompatibilityMode(titleID *byte) LiveAreaCompatibilityMode

func GetLiveAreaCompatibilityMode(titleID *byte) LiveAreaCompatibilityMode {
	return sceLsdbGetLiveAreaCompatibilityMode(titleID)
}

//go:linkname sceLsdbOpen sceLsdbOpen
func sceLsdbOpen(mode OpenMode) int32

func Open(mode OpenMode) int32 { return sceLsdbOpen(mode) }

//go:linkname sceLsdbClose sceLsdbClose
func sceLsdbClose() int32

func Close() int32 { return sceLsdbClose() }

//go:linkname sceLsdbReopen sceLsdbReopen
func sceLsdbReopen() int32

func Reopen() int32 { return sceLsdbReopen() }

//go:linkname sceLsdbUpdateLocalizedData sceLsdbUpdateLocalizedData
func sceLsdbUpdateLocalizedData(languageIndex int32) int32

func UpdateLocalizedData(languageIndex int32) int32 { return sceLsdbUpdateLocalizedData(languageIndex) }

//go:linkname sceLsdbGetDatabaseLanguageIndex sceLsdbGetDatabaseLanguageIndex
func sceLsdbGetDatabaseLanguageIndex() int32

func GetDatabaseLanguageIndex() int32 { return sceLsdbGetDatabaseLanguageIndex() }

//go:linkname sceLsdbResetNewEventsAndLiveArea sceLsdbResetNewEventsAndLiveArea
func sceLsdbResetNewEventsAndLiveArea() int32

func ResetNewEventsAndLiveArea() int32 { return sceLsdbResetNewEventsAndLiveArea() }

//go:linkname sceLsdbGetLastAppDatabaseError sceLsdbGetLastAppDatabaseError
func sceLsdbGetLastAppDatabaseError() int32

func GetLastAppDatabaseError() int32 { return sceLsdbGetLastAppDatabaseError() }

//go:linkname sceLsdbGetLiveAreaPath sceLsdbGetLiveAreaPath
func sceLsdbGetLiveAreaPath() String

func GetLiveAreaPath() String { return sceLsdbGetLiveAreaPath() }

//go:linkname sceLsdbSetLiveAreaPath sceLsdbSetLiveAreaPath
func sceLsdbSetLiveAreaPath(value *String) int32

func SetLiveAreaPath(value *String) int32 { return sceLsdbSetLiveAreaPath(value) }

//go:linkname sceLsdbGetSystemLanguageIndex sceLsdbGetSystemLanguageIndex
func sceLsdbGetSystemLanguageIndex() int32

func GetSystemLanguageIndex() int32 { return sceLsdbGetSystemLanguageIndex() }

//go:linkname sceLsdbGetRegion sceLsdbGetRegion
func sceLsdbGetRegion() String

func GetRegion() String { return sceLsdbGetRegion() }

//go:linkname sceLsdbMapLanguageIndex sceLsdbMapLanguageIndex
func sceLsdbMapLanguageIndex(liveAreaSystemVersion uint32, languageIndex int32) int32

func MapLanguageIndex(liveAreaSystemVersion uint32, languageIndex int32) int32 {
	return sceLsdbMapLanguageIndex(liveAreaSystemVersion, languageIndex)
}

//go:linkname sceLsdbGetNpLanguage sceLsdbGetNpLanguage
func sceLsdbGetNpLanguage() String

func GetNpLanguage() String { return sceLsdbGetNpLanguage() }

//go:linkname sceLsdbGetCountry sceLsdbGetCountry
func sceLsdbGetCountry(liveAreaSystemVersion uint32) String

func GetCountry(liveAreaSystemVersion uint32) String { return sceLsdbGetCountry(liveAreaSystemVersion) }

//go:linkname sceLsdbNormalizeBool sceLsdbNormalizeBool
func sceLsdbNormalizeBool(value int32) int32

func NormalizeBool(value int32) int32 { return sceLsdbNormalizeBool(value) }

//go:linkname sceLsdbSetContentRatingCallback sceLsdbSetContentRatingCallback
func sceLsdbSetContentRatingCallback(callback ContentRatingCallback) ContentRatingCallback

func SetContentRatingCallback(callback ContentRatingCallback) ContentRatingCallback {
	return sceLsdbSetContentRatingCallback(callback)
}

//go:linkname sceLsdbGetUserContentRating sceLsdbGetUserContentRating
func sceLsdbGetUserContentRating() int32

func GetUserContentRating() int32 { return sceLsdbGetUserContentRating() }

//go:linkname sceLsdbGetNpEnvironment sceLsdbGetNpEnvironment
func sceLsdbGetNpEnvironment() String

func GetNpEnvironment() String { return sceLsdbGetNpEnvironment() }

//go:linkname sceLsdbNewEventDatabaseInit sceLsdbNewEventDatabaseInit
func sceLsdbNewEventDatabaseInit(database *NewEventDatabase) *NewEventDatabase

func NewEventDatabaseInit(database *NewEventDatabase) *NewEventDatabase {
	return sceLsdbNewEventDatabaseInit(database)
}

//go:linkname sceLsdbNewEventDatabaseInit2 sceLsdbNewEventDatabaseInit2
func sceLsdbNewEventDatabaseInit2(database *NewEventDatabase) *NewEventDatabase

func NewEventDatabaseInit2(database *NewEventDatabase) *NewEventDatabase {
	return sceLsdbNewEventDatabaseInit2(database)
}

//go:linkname sceLsdbNewEventDatabaseOpen sceLsdbNewEventDatabaseOpen
func sceLsdbNewEventDatabaseOpen(database *NewEventDatabase) int32

func NewEventDatabaseOpen(database *NewEventDatabase) int32 {
	return sceLsdbNewEventDatabaseOpen(database)
}

//go:linkname sceLsdbNewEventDatabaseClose sceLsdbNewEventDatabaseClose
func sceLsdbNewEventDatabaseClose(database *NewEventDatabase) int32

func NewEventDatabaseClose(database *NewEventDatabase) int32 {
	return sceLsdbNewEventDatabaseClose(database)
}

//go:linkname sceLsdbInsertNewEvent sceLsdbInsertNewEvent
func sceLsdbInsertNewEvent(event *NewEvent, replaceExisting int32) int32

func InsertNewEvent(event *NewEvent, replaceExisting int32) int32 {
	return sceLsdbInsertNewEvent(event, replaceExisting)
}

//go:linkname sceLsdbUpdateNewEvents sceLsdbUpdateNewEvents
func sceLsdbUpdateNewEvents(events *NewEventRef, count common.Size, updateMask uint32) int32

func UpdateNewEvents(events *NewEventRef, count common.Size, updateMask uint32) int32 {
	return sceLsdbUpdateNewEvents(events, count, updateMask)
}

//go:linkname sceLsdbMarkNewEventsDeleted sceLsdbMarkNewEventsDeleted
func sceLsdbMarkNewEventsDeleted(selectors *NewEventSelector, count common.Size) int32

func MarkNewEventsDeleted(selectors *NewEventSelector, count common.Size) int32 {
	return sceLsdbMarkNewEventsDeleted(selectors, count)
}

//go:linkname sceLsdbDeleteNewEvents sceLsdbDeleteNewEvents
func sceLsdbDeleteNewEvents(selective uint8) int32

func DeleteNewEvents(selective uint8) int32 { return sceLsdbDeleteNewEvents(selective) }

//go:linkname sceLsdbGetNewEvent sceLsdbGetNewEvent
func sceLsdbGetNewEvent(database *NewEventDatabase, event *NewEvent) int32

func GetNewEvent(database *NewEventDatabase, event *NewEvent) int32 {
	return sceLsdbGetNewEvent(database, event)
}

//go:linkname sceLsdbGetNewEvents sceLsdbGetNewEvents
func sceLsdbGetNewEvents(database *NewEventDatabase, events *NewEventRefArray, maxCount common.Size, totalCount *common.Size, newCount *common.Size, clearNotification int32) int32

func GetNewEvents(database *NewEventDatabase, events *NewEventRefArray, maxCount common.Size, totalCount *common.Size, newCount *common.Size, clearNotification int32) int32 {
	return sceLsdbGetNewEvents(database, events, maxCount, totalCount, newCount, clearNotification)
}

//go:linkname sceLsdbGetNewEventIconData sceLsdbGetNewEventIconData
func sceLsdbGetNewEventIconData(database *NewEventDatabase, rowID *int64, error *int32) DbBlobRef

func GetNewEventIconData(database *NewEventDatabase, rowID *int64, error *int32) DbBlobRef {
	return sceLsdbGetNewEventIconData(database, rowID, error)
}

//go:linkname sceLsdbHasPendingNewEventNotification sceLsdbHasPendingNewEventNotification
func sceLsdbHasPendingNewEventNotification(database *NewEventDatabase) int32

func HasPendingNewEventNotification(database *NewEventDatabase) int32 {
	return sceLsdbHasPendingNewEventNotification(database)
}

//go:linkname sceLsdbClearPendingNewEventNotification sceLsdbClearPendingNewEventNotification
func sceLsdbClearPendingNewEventNotification(database *NewEventDatabase)

func ClearPendingNewEventNotification(database *NewEventDatabase) {
	sceLsdbClearPendingNewEventNotification(database)
}

//go:linkname sceLsdbGetNewEventPopupCount sceLsdbGetNewEventPopupCount
func sceLsdbGetNewEventPopupCount(database *NewEventDatabase) int32

func GetNewEventPopupCount(database *NewEventDatabase) int32 {
	return sceLsdbGetNewEventPopupCount(database)
}

//go:linkname sceLsdbGetFirstPopupNewEvent sceLsdbGetFirstPopupNewEvent
func sceLsdbGetFirstPopupNewEvent(database *NewEventDatabase, event *NewEvent) int32

func GetFirstPopupNewEvent(database *NewEventDatabase, event *NewEvent) int32 {
	return sceLsdbGetFirstPopupNewEvent(database, event)
}

//go:linkname sceLsdbClearNewEventPopup sceLsdbClearNewEventPopup
func sceLsdbClearNewEventPopup(database *NewEventDatabase, rowID *int64) int32

func ClearNewEventPopup(database *NewEventDatabase, rowID *int64) int32 {
	return sceLsdbClearNewEventPopup(database, rowID)
}

//go:linkname sceLsdbClearNewEventPopups sceLsdbClearNewEventPopups
func sceLsdbClearNewEventPopups(database *NewEventDatabase) int32

func ClearNewEventPopups(database *NewEventDatabase) int32 {
	return sceLsdbClearNewEventPopups(database)
}

//go:linkname sceLsdbUpdateNewEventFlags sceLsdbUpdateNewEventFlags
func sceLsdbUpdateNewEventFlags(database *NewEventDatabase, events *NewEventRef, count common.Size) int32

func UpdateNewEventFlags(database *NewEventDatabase, events *NewEventRef, count common.Size) int32 {
	return sceLsdbUpdateNewEventFlags(database, events, count)
}

//go:linkname sceLsdbClearNewEventFlags sceLsdbClearNewEventFlags
func sceLsdbClearNewEventFlags(database *NewEventDatabase) int32

func ClearNewEventFlags(database *NewEventDatabase) int32 { return sceLsdbClearNewEventFlags(database) }

//go:linkname sceLsdbGetNewEventActionTypeHigh sceLsdbGetNewEventActionTypeHigh
func sceLsdbGetNewEventActionTypeHigh(database *NewEventDatabase, titleID *String) uint32

func GetNewEventActionTypeHigh(database *NewEventDatabase, titleID *String) uint32 {
	return sceLsdbGetNewEventActionTypeHigh(database, titleID)
}

//go:linkname sceLsdbIsCurrentTimeInRange sceLsdbIsCurrentTimeInRange
func sceLsdbIsCurrentTimeInRange(range_ *TimeRange, ignoreStartTime int32, useAdNetworkClock int32) int32

func IsCurrentTimeInRange(range_ *TimeRange, ignoreStartTime int32, useAdNetworkClock int32) int32 {
	return sceLsdbIsCurrentTimeInRange(range_, ignoreStartTime, useAdNetworkClock)
}

//go:linkname sceLsdbLiveAreaFrameInit sceLsdbLiveAreaFrameInit
func sceLsdbLiveAreaFrameInit(frame *LiveAreaFrame) *LiveAreaFrame

func LiveAreaFrameInit(frame *LiveAreaFrame) *LiveAreaFrame { return sceLsdbLiveAreaFrameInit(frame) }

//go:linkname sceLsdbLiveAreaFrameGetItem sceLsdbLiveAreaFrameGetItem
func sceLsdbLiveAreaFrameGetItem(frame *LiveAreaFrame, index common.Size) *LiveAreaFrameItem

func LiveAreaFrameGetItem(frame *LiveAreaFrame, index common.Size) *LiveAreaFrameItem {
	return sceLsdbLiveAreaFrameGetItem(frame, index)
}

//go:linkname sceLsdbLiveAreaFrameListInit sceLsdbLiveAreaFrameListInit
func sceLsdbLiveAreaFrameListInit(frameList *LiveAreaFrameList) *LiveAreaFrameList

func LiveAreaFrameListInit(frameList *LiveAreaFrameList) *LiveAreaFrameList {
	return sceLsdbLiveAreaFrameListInit(frameList)
}

//go:linkname sceLsdbLiveAreaFrameListEnd sceLsdbLiveAreaFrameListEnd
func sceLsdbLiveAreaFrameListEnd(frameList *LiveAreaFrameList) *LiveAreaFrameList

func LiveAreaFrameListEnd(frameList *LiveAreaFrameList) *LiveAreaFrameList {
	return sceLsdbLiveAreaFrameListEnd(frameList)
}

//go:linkname sceLsdbParseVersion sceLsdbParseVersion
func sceLsdbParseVersion(version *String) int32

func ParseVersion(version *String) int32 { return sceLsdbParseVersion(version) }

//go:linkname sceLsdbParseVersion2 sceLsdbParseVersion2
func sceLsdbParseVersion2(version *String) int32

func ParseVersion2(version *String) int32 { return sceLsdbParseVersion2(version) }

//go:linkname sceLsdbLiveAreaParserInit sceLsdbLiveAreaParserInit
func sceLsdbLiveAreaParserInit(parser *LiveAreaParser, contentsPath *byte, filterHardwareModel int32, fallbackToDefaultTemplate int32) *LiveAreaParser

func LiveAreaParserInit(parser *LiveAreaParser, contentsPath *byte, filterHardwareModel int32, fallbackToDefaultTemplate int32) *LiveAreaParser {
	return sceLsdbLiveAreaParserInit(parser, contentsPath, filterHardwareModel, fallbackToDefaultTemplate)
}

//go:linkname sceLsdbLiveAreaParserEnd sceLsdbLiveAreaParserEnd
func sceLsdbLiveAreaParserEnd(parser *LiveAreaParser) *LiveAreaParser

func LiveAreaParserEnd(parser *LiveAreaParser) *LiveAreaParser {
	return sceLsdbLiveAreaParserEnd(parser)
}

//go:linkname sceLsdbParseLiveAreaTemplate sceLsdbParseLiveAreaTemplate
func sceLsdbParseLiveAreaTemplate(parser *LiveAreaParser) int32

func ParseLiveAreaTemplate(parser *LiveAreaParser) int32 { return sceLsdbParseLiveAreaTemplate(parser) }

//go:linkname sceLsdbLiveAreaParserSetLocale sceLsdbLiveAreaParserSetLocale
func sceLsdbLiveAreaParserSetLocale(parser *LiveAreaParser, languageIndex *int32, country *byte, contentRating int32) int32

func LiveAreaParserSetLocale(parser *LiveAreaParser, languageIndex *int32, country *byte, contentRating int32) int32 {
	return sceLsdbLiveAreaParserSetLocale(parser, languageIndex, country, contentRating)
}

//go:linkname sceLsdbLiveAreaParserSetDefaultTemplate sceLsdbLiveAreaParserSetDefaultTemplate
func sceLsdbLiveAreaParserSetDefaultTemplate(parser *LiveAreaParser) int32

func LiveAreaParserSetDefaultTemplate(parser *LiveAreaParser) int32 {
	return sceLsdbLiveAreaParserSetDefaultTemplate(parser)
}

//go:linkname sceLsdbGetCurrentRtcTick sceLsdbGetCurrentRtcTick
func sceLsdbGetCurrentRtcTick(tick *rtc.Tick) int32

func GetCurrentRtcTick(tick *rtc.Tick) int32 { return sceLsdbGetCurrentRtcTick(tick) }

//go:linkname sceLsdbGetAdNetworkRtcTick sceLsdbGetAdNetworkRtcTick
func sceLsdbGetAdNetworkRtcTick(tick *rtc.Tick) int32

func GetAdNetworkRtcTick(tick *rtc.Tick) int32 { return sceLsdbGetAdNetworkRtcTick(tick) }

//go:linkname sceLsdbParseLiveAreaFrame sceLsdbParseLiveAreaFrame
func sceLsdbParseLiveAreaFrame(frame **LiveAreaFrame, xml unsafe.Pointer, xmlLength common.Size, languageIndex *int32, country *byte, contentRating int32, filterHardwareModel int32, compatibilityMode LiveAreaCompatibilityMode) int32

func ParseLiveAreaFrame(frame **LiveAreaFrame, xml unsafe.Pointer, xmlLength common.Size, languageIndex *int32, country *byte, contentRating int32, filterHardwareModel int32, compatibilityMode LiveAreaCompatibilityMode) int32 {
	return sceLsdbParseLiveAreaFrame(frame, xml, xmlLength, languageIndex, country, contentRating, filterHardwareModel, compatibilityMode)
}

//go:linkname sceLsdbGetLiveAreaFrames sceLsdbGetLiveAreaFrames
func sceLsdbGetLiveAreaFrames(unused unsafe.Pointer, frames *LiveAreaFrameListRef, titleID *String, targetType uint8) int32

func GetLiveAreaFrames(unused unsafe.Pointer, frames *LiveAreaFrameListRef, titleID *String, targetType uint8) int32 {
	return sceLsdbGetLiveAreaFrames(unused, frames, titleID, targetType)
}

//go:linkname sceLsdbGetLiveAreaTitleIdNotInList sceLsdbGetLiveAreaTitleIdNotInList
func sceLsdbGetLiveAreaTitleIdNotInList(unused unsafe.Pointer, titleIDs *StringArray, titleID *String) int32

func GetLiveAreaTitleIdNotInList(unused unsafe.Pointer, titleIDs *StringArray, titleID *String) int32 {
	return sceLsdbGetLiveAreaTitleIdNotInList(unused, titleIDs, titleID)
}

//go:linkname sceLsdbGetLiveAreaFrameUserData sceLsdbGetLiveAreaFrameUserData
func sceLsdbGetLiveAreaFrameUserData(unused unsafe.Pointer, titleID *String, frameID *String, userData *String, activityDBHandle unsafe.Pointer) int32

func GetLiveAreaFrameUserData(unused unsafe.Pointer, titleID *String, frameID *String, userData *String, activityDBHandle unsafe.Pointer) int32 {
	return sceLsdbGetLiveAreaFrameUserData(unused, titleID, frameID, userData, activityDBHandle)
}

//go:linkname sceLsdb_29B275BA sceLsdb_29B275BA
func sceLsdb_29B275BA(titleID *String, contentsPath *byte)

func Type29b275ba(titleID *String, contentsPath *byte) { sceLsdb_29B275BA(titleID, contentsPath) }

//go:linkname sceLsdbRefreshLiveAreaRecords sceLsdbRefreshLiveAreaRecords
func sceLsdbRefreshLiveAreaRecords(titleID *String, originalPath *String) int32

func RefreshLiveAreaRecords(titleID *String, originalPath *String) int32 {
	return sceLsdbRefreshLiveAreaRecords(titleID, originalPath)
}

//go:linkname sceLsdbReplaceLiveAreaContents sceLsdbReplaceLiveAreaContents
func sceLsdbReplaceLiveAreaContents(unused unsafe.Pointer, titleID *String, contentsPath *String, changeFlags *uint32, lastModified *rtc.Tick, resolvedTitleID *String, processID common.PID) int32

func ReplaceLiveAreaContents(unused unsafe.Pointer, titleID *String, contentsPath *String, changeFlags *uint32, lastModified *rtc.Tick, resolvedTitleID *String, processID common.PID) int32 {
	return sceLsdbReplaceLiveAreaContents(unused, titleID, contentsPath, changeFlags, lastModified, resolvedTitleID, processID)
}

//go:linkname sceLsdbUpdateLiveAreaFrames sceLsdbUpdateLiveAreaFrames
func sceLsdbUpdateLiveAreaFrames(unused unsafe.Pointer, titleID *String, frames *LiveAreaFrameListRef, contentsPath *String, targetType uint8, changeFlags *uint32, resolvedTitleID *String, processID common.PID) int32

func UpdateLiveAreaFrames(unused unsafe.Pointer, titleID *String, frames *LiveAreaFrameListRef, contentsPath *String, targetType uint8, changeFlags *uint32, resolvedTitleID *String, processID common.PID) int32 {
	return sceLsdbUpdateLiveAreaFrames(unused, titleID, frames, contentsPath, targetType, changeFlags, resolvedTitleID, processID)
}

//go:linkname sceLsdbLiveAreaSfEntryExists sceLsdbLiveAreaSfEntryExists
func sceLsdbLiveAreaSfEntryExists(unused unsafe.Pointer, titleID *String, type_ int32) int32

func LiveAreaSfEntryExists(unused unsafe.Pointer, titleID *String, type_ int32) int32 {
	return sceLsdbLiveAreaSfEntryExists(unused, titleID, type_)
}

//go:linkname sceLsdbGetLiveAreaPccInfo sceLsdbGetLiveAreaPccInfo
func sceLsdbGetLiveAreaPccInfo(unused unsafe.Pointer, titleID *String, pccInfo *LiveAreaPccInfo) int32

func GetLiveAreaPccInfo(unused unsafe.Pointer, titleID *String, pccInfo *LiveAreaPccInfo) int32 {
	return sceLsdbGetLiveAreaPccInfo(unused, titleID, pccInfo)
}

//go:linkname sceLsdbUpdateLiveAreaPccInfo sceLsdbUpdateLiveAreaPccInfo
func sceLsdbUpdateLiveAreaPccInfo(unused unsafe.Pointer, titleID *String, includeEmptySfType0Entry int32, pccInfo *LiveAreaPccInfo, updateFlags uint32) int32

func UpdateLiveAreaPccInfo(unused unsafe.Pointer, titleID *String, includeEmptySfType0Entry int32, pccInfo *LiveAreaPccInfo, updateFlags uint32) int32 {
	return sceLsdbUpdateLiveAreaPccInfo(unused, titleID, includeEmptySfType0Entry, pccInfo, updateFlags)
}

//go:linkname sceLsdbSetLiveAreaSfEntry sceLsdbSetLiveAreaSfEntry
func sceLsdbSetLiveAreaSfEntry(unused unsafe.Pointer, titleID *String, entry *LiveAreaSfEntry) int32

func SetLiveAreaSfEntry(unused unsafe.Pointer, titleID *String, entry *LiveAreaSfEntry) int32 {
	return sceLsdbSetLiveAreaSfEntry(unused, titleID, entry)
}

//go:linkname sceLsdbDeleteLiveAreaSfEntry sceLsdbDeleteLiveAreaSfEntry
func sceLsdbDeleteLiveAreaSfEntry(unused unsafe.Pointer, titleID *String, type_ int32) int32

func DeleteLiveAreaSfEntry(unused unsafe.Pointer, titleID *String, type_ int32) int32 {
	return sceLsdbDeleteLiveAreaSfEntry(unused, titleID, type_)
}

//go:linkname sceLsdbGetLiveAreaModifiedDate sceLsdbGetLiveAreaModifiedDate
func sceLsdbGetLiveAreaModifiedDate(unused unsafe.Pointer, titleID *String, lastModified *rtc.Tick) int32

func GetLiveAreaModifiedDate(unused unsafe.Pointer, titleID *String, lastModified *rtc.Tick) int32 {
	return sceLsdbGetLiveAreaModifiedDate(unused, titleID, lastModified)
}

//go:linkname sceLsdbSetLiveAreaModifiedDate sceLsdbSetLiveAreaModifiedDate
func sceLsdbSetLiveAreaModifiedDate(unused unsafe.Pointer, titleID *String, lastModified *rtc.Tick) int32

func SetLiveAreaModifiedDate(unused unsafe.Pointer, titleID *String, lastModified *rtc.Tick) int32 {
	return sceLsdbSetLiveAreaModifiedDate(unused, titleID, lastModified)
}

//go:linkname sceLsdbUpdateLiveAreaFromContents sceLsdbUpdateLiveAreaFromContents
func sceLsdbUpdateLiveAreaFromContents(titleID *String, contentsPath *byte) int32

func UpdateLiveAreaFromContents(titleID *String, contentsPath *byte) int32 {
	return sceLsdbUpdateLiveAreaFromContents(titleID, contentsPath)
}

//go:linkname sceLsdbDeleteLiveArea sceLsdbDeleteLiveArea
func sceLsdbDeleteLiveArea(titleID *String) int32

func DeleteLiveArea(titleID *String) int32 { return sceLsdbDeleteLiveArea(titleID) }

//go:linkname sceLsdbGetLiveAreaRevision sceLsdbGetLiveAreaRevision
func sceLsdbGetLiveAreaRevision(titleID *String, frameID *byte, revision *uint64, originalPath *String) int32

func GetLiveAreaRevision(titleID *String, frameID *byte, revision *uint64, originalPath *String) int32 {
	return sceLsdbGetLiveAreaRevision(titleID, frameID, revision, originalPath)
}

//go:linkname sceLsdbIconLayoutClose sceLsdbIconLayoutClose
func sceLsdbIconLayoutClose() int32

func IconLayoutClose() int32 { return sceLsdbIconLayoutClose() }

//go:linkname sceLsdbIconLayoutOpen sceLsdbIconLayoutOpen
func sceLsdbIconLayoutOpen() int32

func IconLayoutOpen() int32 { return sceLsdbIconLayoutOpen() }

//go:linkname sceLsdbIconLayoutDeleteFile sceLsdbIconLayoutDeleteFile
func sceLsdbIconLayoutDeleteFile() int32

func IconLayoutDeleteFile() int32 { return sceLsdbIconLayoutDeleteFile() }

//go:linkname sceLsdbIconLayoutFileExists sceLsdbIconLayoutFileExists
func sceLsdbIconLayoutFileExists() int32

func IconLayoutFileExists() int32 { return sceLsdbIconLayoutFileExists() }

//go:linkname sceLsdbIconLayoutSetWritesDisabled sceLsdbIconLayoutSetWritesDisabled
func sceLsdbIconLayoutSetWritesDisabled(disabled int32) int32

func IconLayoutSetWritesDisabled(disabled int32) int32 {
	return sceLsdbIconLayoutSetWritesDisabled(disabled)
}

//go:linkname sceLsdbIconLayoutGetEntry sceLsdbIconLayoutGetEntry
func sceLsdbIconLayoutGetEntry(titleID *byte, entry *IconLayoutEntry) int32

func IconLayoutGetEntry(titleID *byte, entry *IconLayoutEntry) int32 {
	return sceLsdbIconLayoutGetEntry(titleID, entry)
}

//go:linkname sceLsdbIconLayoutSetEntry sceLsdbIconLayoutSetEntry
func sceLsdbIconLayoutSetEntry(titleID *byte, entry *IconLayoutEntry) int32

func IconLayoutSetEntry(titleID *byte, entry *IconLayoutEntry) int32 {
	return sceLsdbIconLayoutSetEntry(titleID, entry)
}

//go:linkname sceLsdbIconLayoutDeleteEntry sceLsdbIconLayoutDeleteEntry
func sceLsdbIconLayoutDeleteEntry(titleID *byte) int32

func IconLayoutDeleteEntry(titleID *byte) int32 { return sceLsdbIconLayoutDeleteEntry(titleID) }

//go:linkname sceLsdbIconLayoutUpdateParentByPageNo sceLsdbIconLayoutUpdateParentByPageNo
func sceLsdbIconLayoutUpdateParentByPageNo(pageNo int32, parentPageNo *int32, parentPosition *int32, parentTitleID *byte) int32

func IconLayoutUpdateParentByPageNo(pageNo int32, parentPageNo *int32, parentPosition *int32, parentTitleID *byte) int32 {
	return sceLsdbIconLayoutUpdateParentByPageNo(pageNo, parentPageNo, parentPosition, parentTitleID)
}

//go:linkname sceLsdbIconLayoutShiftPages sceLsdbIconLayoutShiftPages
func sceLsdbIconLayoutShiftPages(increment int32, pageNo int32) int32

func IconLayoutShiftPages(increment int32, pageNo int32) int32 {
	return sceLsdbIconLayoutShiftPages(increment, pageNo)
}

//go:linkname sceLsdbIconLayoutPositionExists sceLsdbIconLayoutPositionExists
func sceLsdbIconLayoutPositionExists(pageNo int32, position int32) int32

func IconLayoutPositionExists(pageNo int32, position int32) int32 {
	return sceLsdbIconLayoutPositionExists(pageNo, position)
}

//go:linkname sceLsdbIconLayoutGetSpecialPageCount sceLsdbIconLayoutGetSpecialPageCount
func sceLsdbIconLayoutGetSpecialPageCount() int32

func IconLayoutGetSpecialPageCount() int32 { return sceLsdbIconLayoutGetSpecialPageCount() }
