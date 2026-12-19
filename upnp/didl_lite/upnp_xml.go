package didl_lite

import (
	"encoding/xml"
	"net/url"
)

const (
	ClassNameRegEx  = "object\\.(item|container)(\\.[\\i-[:]][\\c-[\\.:]]*)*" // min len 11
	DomainNameRegEx = "([^\\.]+\\.)+[^\\.]+\\.?"
)

// UPnP Class names ENUM
var Class = newClassRegistry()

func newClassRegistry() *classNames {
	return &classNames{
		ITEM_CLASS:                      "object.item",
		IMAGE_ITEM_CLASS:                "object.item.imageItem",
		PHOTO_ITEM_CLASS:                "object.item.imageItem.photo",
		AUDIO_ITEM_CLASS:                "object.item.audioItem",
		MUSIC_TRACK_ITEM_CLASS:          "object.item.audioItem.musicTrack",
		AUDIO_BROADCAST_ITEM_CLASS:      "object.item.audioItem.audioBroadcast",
		AUDIO_BOOK_ITEM_CLASS:           "object.item.audioItem.audioBook",
		VIDEO_ITEM_CLASS:                "object.item.videoItem",
		MOVIE_ITEM_CLASS:                "object.item.videoItem.movie",
		VIDEO_BROADCAST_ITEM_CLASS:      "object.item.videoItem.videoBroadcast",
		MUSIC_VIDEO_CLIP_ITEM_CLASS:     "object.item.videoItem.musicVideoClip",
		PLAYLIST_ITEM_CLASS:             "object.item.playlistItem",
		TEXT_ITEM_CLASS:                 "object.item.textItem",
		BOOKMARK_ITEM_CLASS:             "object.item.bookmarkItem",
		EPG_ITEM_CLASS:                  "object.item.epgItem",
		AUDIO_PROGRAM_ITEM_CLASS:        "object.item.epgItem.audioProgram",
		VIDEO_PROGRAM_ITEM_CLASS:        "object.item.epgItem.videoProgram",
		PERSON_CNTNR_CLASS:              "object.container.person",
		MUSIC_ARTIST_CNTNR_CLASS:        "object.container.person.musicArtist",
		PLAYLIST_CNTNR_CLASS:            "object.container.playlistContainer",
		ALBUM_CNTNR_CLASS:               "object.container.album",
		MUSIC_ALBUM_CNTNR_CLASS:         "object.container.album.musicAlbum",
		PHOTO_ALBUM_CNTNR_CLASS:         "object.container.album.photoAlbum",
		GENRE_CNTNR_CLASS:               "object.container.genre",
		MUSIC_GENRE_CNTNR_CLASS:         "object.container.genre.musicGenre",
		MOVIE_GENRE_CNTNR_CLASS:         "object.container.genre.movieGenre",
		CHANNEL_GROUP_CNTNR_CLASS:       "object.container.channelGroup",
		AUDIO_CHANNEL_GROUP_CNTNR_CLASS: "object.container.channelGroup.audioChannelGroup",
		VIDEO_CHANNEL_GROUP_CNTNR_CLASS: "object.container.channelGroup.videoChannelGroup",
		EPG_CNTNR_CLASS:                 "object.container.epgContainer",
		STORAGE_SYSTEM_CNTNR_CLASS:      "object.container.storageSystem",
		STORAGE_VOLUME_CNTNR_CLASS:      "object.container.storageVolume",
		STORAGE_FOLDER_CNTNR_CLASS:      "object.container.storageFolder",
		BOOKMARK_FOLDER_CNTNR_CLASS:     "object.container.bookmarkFolder",
	}
}

type classNames struct {
	ITEM_CLASS                      string
	IMAGE_ITEM_CLASS                string
	PHOTO_ITEM_CLASS                string
	AUDIO_ITEM_CLASS                string
	MUSIC_TRACK_ITEM_CLASS          string
	AUDIO_BROADCAST_ITEM_CLASS      string
	AUDIO_BOOK_ITEM_CLASS           string
	VIDEO_ITEM_CLASS                string
	MOVIE_ITEM_CLASS                string
	VIDEO_BROADCAST_ITEM_CLASS      string
	MUSIC_VIDEO_CLIP_ITEM_CLASS     string
	PLAYLIST_ITEM_CLASS             string
	TEXT_ITEM_CLASS                 string
	BOOKMARK_ITEM_CLASS             string
	EPG_ITEM_CLASS                  string
	AUDIO_PROGRAM_ITEM_CLASS        string
	VIDEO_PROGRAM_ITEM_CLASS        string
	PERSON_CNTNR_CLASS              string
	MUSIC_ARTIST_CNTNR_CLASS        string
	PLAYLIST_CNTNR_CLASS            string
	ALBUM_CNTNR_CLASS               string
	MUSIC_ALBUM_CNTNR_CLASS         string
	PHOTO_ALBUM_CNTNR_CLASS         string
	GENRE_CNTNR_CLASS               string
	MUSIC_GENRE_CNTNR_CLASS         string
	MOVIE_GENRE_CNTNR_CLASS         string
	CHANNEL_GROUP_CNTNR_CLASS       string
	AUDIO_CHANNEL_GROUP_CNTNR_CLASS string
	VIDEO_CHANNEL_GROUP_CNTNR_CLASS string
	EPG_CNTNR_CLASS                 string
	STORAGE_SYSTEM_CNTNR_CLASS      string
	STORAGE_VOLUME_CNTNR_CLASS      string
	STORAGE_FOLDER_CNTNR_CLASS      string
	BOOKMARK_FOLDER_CNTNR_CLASS     string
}

// UPnP Mode names ENUM
var Mode = newModeRegistry()

func newModeRegistry() *modeNames {
	return &modeNames{
		PLAYBACK_MODE: "Playback",
		STEP_MODE:     "Step",
		INDEX_MODE:    "Index",
	}
}

type modeNames struct {
	PLAYBACK_MODE string
	STEP_MODE     string
	INDEX_MODE    string
}

// UPnP ComponentClass names ENUM
var ComponentClass = newComponentClassRegistry()

func newComponentClassRegistry() *componentClass {
	return &componentClass{
		AUDIO:    "Audio",
		VIDEO:    "Video",
		CAPTION:  "Caption",
		SUBTITLE: "Subtitle",
		UNKOWN:   "Unknown",
	}
}

type componentClass struct {
	AUDIO    string
	VIDEO    string
	CAPTION  string
	SUBTITLE string
	UNKOWN   string
}

// Allowed attributes of a 'res' element indentifies a resource.
// A resource is typically some type of binary asset,
// such as a photo, song, video, etc.
// A 'res' element contains a URI that identifies the resource
type UpnpResource struct {
	ImportURI        url.URL `xml:"upnp:importUri,attr,omitempty"`
	ProtoInfo        string  `xml:"upnp:protocolInfo,attr"` //required
	Size             uint64  `xml:"upnp:size,attr,omitempty"`
	Duration         string  `xml:"upnp:duration,attr,omitempty"` // av:duration.cds1 regex
	BitRate          uint64  `xml:"upnp:bitrate,attr,omitempty"`
	SampleFreq       uint64  `xml:"upnp:sampleFrequency,attr,omitempty"`
	BitsPerSample    uint64  `xml:"upnp:bitsPerSample,attr,omitempty"`
	NumAudioChannels uint64  `xml:"upnp:nrAudioChannels,attr,omitempty"`
	Resolution       string  `xml:"upnp:resolution,attr,omitempty"` // custom string "[0-9]+x[0-9]+"
	ColorDepth       string  `xml:"upnp:colorDepth,attr,omitempty"`
	TSpec            string  `xml:"upnp:tspec,attr,omitempty"`
	AllowedUse       string  `xml:"upnp:allowedUse,attr,omitempty"`
	ValidityStart    string  `xml:"upnp:validityStart,attr,omitempty"`
	ValidityEnd      string  `xml:"upnp:validityEnd,attr,omitempty"`
	RemainingTime    string  `xml:"upnp:remainingTime,attr,omitempty"` // av:unsignedDuration
	UpdateCount      uint64  `xml:"upnp:updateCount,attr,omitempty"`
	UsageInfo        string  `xml:"upnp:usageInfo,attr,omitempty"`
	RightsInfoURI    url.URL `xml:"upnp:rightsInfoURI,attr,omitempty"`
	ContentInfoURI   url.URL `xml:"upnp:contentInfoURI,attr,omitempty"`
	RecordQuality    string  `xml:"upnp:recordQuality,attr,omitempty"` // av:csv.1_.colonDelimPairs
	Protection       string  `xml:"upnp:protection,attr,omitempty"`
	DaylightSaving   string  `xml:"upnp:daylightSaving,attr,omitempty"`
}

// Need custom marshaller to correctly add the xmlns prefix to Dublin Element tags
func (upnp UpnpResource) MarshalXML(e *xml.Encoder, start xml.StartElement) error {

	// Shadow struct to add the xmlns prefix to tag names
	type shadowUpnpResource struct {
		ImportURI        string `xml:"upnp:importUri,attr,omitempty"`
		ProtoInfo        string `xml:"upnp:protocolInfo,attr"` //required
		Size             uint64 `xml:"upnp:size,attr,omitempty"`
		Duration         string `xml:"upnp:duration,attr,omitempty"` // av:duration.cds1 regex
		BitRate          uint64 `xml:"upnp:bitrate,attr,omitempty"`
		SampleFreq       uint64 `xml:"upnp:sampleFrequency,attr,omitempty"`
		BitsPerSample    uint64 `xml:"upnp:bitsPerSample,attr,omitempty"`
		NumAudioChannels uint64 `xml:"upnp:nrAudioChannels,attr,omitempty"`
		Resolution       string `xml:"upnp:resolution,attr,omitempty"` // custom string "[0-9]+x[0-9]+"
		ColorDepth       string `xml:"upnp:colorDepth,attr,omitempty"`
		TSpec            string `xml:"upnp:tspec,attr,omitempty"`
		AllowedUse       string `xml:"upnp:allowedUse,attr,omitempty"`
		ValidityStart    string `xml:"upnp:validityStart,attr,omitempty"`
		ValidityEnd      string `xml:"upnp:validityEnd,attr,omitempty"`
		RemainingTime    string `xml:"upnp:remainingTime,attr,omitempty"` // av:unsignedDuration
		UpdateCount      uint64 `xml:"upnp:updateCount,attr,omitempty"`
		UsageInfo        string `xml:"upnp:usageInfo,attr,omitempty"`
		RightsInfoURI    string `xml:"upnp:rightsInfoURI,attr,omitempty"`
		ContentInfoURI   string `xml:"upnp:contentInfoURI,attr,omitempty"`
		RecordQuality    string `xml:"upnp:recordQuality,attr,omitempty"` // av:csv.1_.colonDelimPairs
		Protection       string `xml:"upnp:protection,attr,omitempty"`
		DaylightSaving   string `xml:"upnp:daylightSaving,attr,omitempty"`
	}
	aux := shadowUpnpResource{
		ImportURI:        upnp.ImportURI.String(),
		ProtoInfo:        upnp.ProtoInfo,
		Size:             upnp.Size,
		Duration:         upnp.Duration,
		BitRate:          upnp.BitRate,
		SampleFreq:       upnp.SampleFreq,
		BitsPerSample:    upnp.BitsPerSample,
		NumAudioChannels: upnp.NumAudioChannels,
		Resolution:       upnp.Resolution,
		ColorDepth:       upnp.ColorDepth,
		TSpec:            upnp.TSpec,
		AllowedUse:       upnp.AllowedUse,
		ValidityStart:    upnp.ValidityStart,
		ValidityEnd:      upnp.ValidityEnd,
		RemainingTime:    upnp.RemainingTime,
		UpdateCount:      upnp.UpdateCount,
		UsageInfo:        upnp.UsageInfo,
		RightsInfoURI:    upnp.RightsInfoURI.String(),
		ContentInfoURI:   upnp.ContentInfoURI.String(),
		RecordQuality:    upnp.RecordQuality,
		Protection:       upnp.Protection,
		DaylightSaving:   upnp.DaylightSaving,
	}

	return e.EncodeElement(aux, start)
}

//
// The Following types apply for DIDL-Lite Containers or Items
//

// =============================-=============================
//
//	Base Properties
//
// =============================-=============================
type UpnpContainerElement struct {
	UpnpCommonElements
	UpnpStorage
}

type UpnpCommonElements struct {
	SearchClass string `xml:"upnp searchClass,omitempty"`
	CreateClass string `xml:"upnp createClass,omitempty"`
	WriteStatus string `xml:"upnp writeStatus,omitempty"`
}

// =============================-=============================
//
//	Object Link Feature Properties
//
// =============================-=============================
type UpnpObjectLinkElements struct {
	ObjectLink    []UpnpObjectLink `xml:"upnp objectLink,omitempty"`
	ObjectLinkRef []UpnpObjectLink `xml:"upnp objectLinkRef,omitempty"`
}

type UpnpObjectLink struct {
	Title       string `xml:"upnp title"`
	StartObject bool   `xml:"upnp startObject,omitempty"`
	Mode        string `xml:"upnp mode"`
}

// =============================-=============================
//
//	resExt Feature Properties
//
// =============================-=============================
type CompRes struct {
	IsSyncAnchor string         `xml:"upnp isSyncAnchor,omitempty"`
	RefUDN       string         `xml:"upnp refUDN,omitempty"`
	RefObjectID  string         `xml:"upnp refObjectID,omitempty"`
	RefResID     string         `xml:"upnp refResID,omitempty"`
	Res          []UpnpResource `xml:"upnp res,omitempty"`
}

type Content struct {
	MIMEType     string `xml:"upnp MIMEType"`
	ExtendedType string `xml:"upnp extendedType"`
}

type Component struct {
	ComponentID    string  `xml:"upnp:componentId,attr"`
	Supportive     bool    `xml:"upnp:supportive,attr,omitempty"`
	SupportID      string  `xml:"upnp:supportID,attr,omitempty"`
	ComponentClass string  `xml:"upnp required"`
	ContentType    Content `xml:"upnp contentType"`
	Language       string  `xml:"upnp language,omitempty"`
	CompRes        CompRes `xml:"upnp compRes,omitempty"`
}

type ComponentGroup struct {
	XMLName  xml.Name `xml:"upnp componentGroup"`
	GroupID  string   `xml:"upnp:groupId,attr"`
	Required bool     `xml:"upnp:required,attr,omitempty"`
	Component
}

type ComponentInfo struct {
	XMLName     xml.Name `xml:"upnp componentInfo"`
	ComponentID string   `xml:"upnp:componentId,attr,omitempty"`
	ComponentGroup
}

// Identifies the timestamp mechanism that will be used when the associated
// content-binary is streamed to the network by the device. Its value MUST equal
// the value of the associated deviceClockInfo@id in a <Feature> element and
// the value of the associated supportedTimestamps@id in a <Features> element.
type ClockSync struct {
	DeviceClockInfoID     string `xml:"upnp:deviceClockInfoID,attr"`
	SupportedTimestampsID string `xml:"upnp:supportedTimestampsID,attr"`
}

type DRMInfo struct {
	DRMInfo []*UpnpForeignMetaData `xml:"upnp drmInfo,omitempty"`
}

type TimeRange struct {
	Start *CdsDurationDecimal `xml:"upnp:start,attr"`
	End   *CdsDurationDecimal `xml:"upnp:end,attr"`
}

type NumberRange struct {
	Start uint64 `xml:"upnp:start,attr"`
	End   uint64 `xml:"upnp:end,attr"`
}

type SegmentInfo struct {
	BaseObjectID string       `xml:"upnp:baseObjectID,attr"`
	BaseResID    string       `xml:"upnp:baseResID,attr"`
	TimeRange    *TimeRange   `xml:"upnp timeRange"`
	ByteRange    *NumberRange `xml:"upnp byteRange"`
	FrameRange   *NumberRange `xml:"upnp frameRange,omitempty"`
}

// Defines the permitted child elements of <resExt>. All children are optional
// and can be listed in any order in an unbounded manner.
type ResExt struct {
	DeviceClockInfoID     string         `xml:"upnp:deviceClockInfoID,attr"`
	SupportedTimestampsID string         `xml:"upnp:supportedTimestampsID,attr"`
	SegmentInfo           []*SegmentInfo `xml:"upnp segementInfo,omitempty"`
	ClockSync             []*ClockSync   `xml:"upnp clockSync,omitempty"`
	DRMInfo               []*DRMInfo     `xml:"upnp DRMInfo,omitempty"`
	IsSyncAnchor          []string       `xml:"upnp isSyncAnchor,omitempty"`
	ComponentInfo         []*ComponentInfo
}

// The <resExt> object must be a child of <item> or <container>.
// The ID value must match the res@id value.
type UpnpResExt struct {
	XMLName xml.Name `xml:"upnp resExt"`
	ID      string   `xml:"upnp:id,attr"`
	ResExt
}

// =============================-=============================
//
//	Contributor Feature Properties
//
// =============================-=============================
type Person struct {
	Content string `xml:",chardata"`
}

type PersonWithRole struct {
	Role string `xml:"upnp:role,attr"`
	Person
}

type UpnpContributor struct {
	Artist   *PersonWithRole `xml:"upnp artist,omitempty"`
	Actor    *PersonWithRole `xml:"upnp actor,omitempty"`
	Author   *PersonWithRole `xml:"upnp author,omitempty"`
	Producer *Person         `xml:"upnp producer,omitempty"`
	Director *Person         `xml:"upnp director,omitempty"`
}

// =============================-=============================
//
//	Affiliation Feature Properties
//
// =============================-=============================
type UpnpAffiliation struct {
	AlbumArtURI          url.URL `xml:"upnp albumArtURI,omitempty"`
	ArtistDiscographyURI url.URL `xml:"upnp artistDiscographyURI,omitempty"`
	LyricsURI            url.URL `xml:"upnp lyricsURI,omitempty"`
}

// =============================-=============================
//
//	Storage Feature Properties
//
// =============================-=============================
type StorageMedium struct {
	Val string `xml:"upnp:val,attr"`
}

type UpnpStorage struct {
	StorageTotal        uint64         `xml:"upnp:storageTotal,omitempty"`
	StorageUsed         uint64         `xml:"upnp:storageUsed,omitempty"`
	StorageFree         uint64         `xml:"upnp:storageFree,omitempty"`
	StorageMaxPartition uint64         `xml:"upnp:storageMaxPartition,omitempty"`
	StorageMedium       *StorageMedium `xml:"upnp:storageMedium,omitempty"`
}

// =============================-=============================
//
//	General Description (mainly UI) Feature Properties
//
// =============================-=============================
type UpnpGeneralDesc struct {
	LongDescription       string             `xml:"upnp longDescription"`
	Icon                  url.URL            `xml:"upnp icon"`
	Region                string             `xml:"upnp region"`
	Rights                string             `xml:"upnp rights"`
	PlaybackCount         int8               `xml:"upnp playbackCount"`
	LastPlaybackTime      ISO8601            `xml:"upnp lastPlaybackTime"`
	LastPlaybackPosition  AVUnsignedDuration `xml:"upnp lastPlaybackPosition"`
	RecordedStartDateTime ISO8601            `xml:"upnp recordedStartDateTime"`
	RecordedDuration      AVUnsignedDuration `xml:"upnp recordedDuration"`
	RecordedDayOfWeek     string             `xml:"upnp recordedDayOfWeek"` // AVDays ENUM
	SrsRecordSchedule     string             `xml:"upnp srsRecordSchedule"`
	SrsRecordTaskID       string             `xml:"upnp srsRecordTaskID"`
	Recordable            bool               `xml:"upnp recordable"`
}

// =============================-=============================
//
//	Recorded Object Feature Properties
//
// =============================-=============================
type ProgramType struct {
	Type string `xml:"upnp:type,attr"`
}

// string.domainNamePrefixed == Domain Name Prefix type
// This type is defined in ContentDirectory:2 and ScheduledRecording:1 as
// string.domainNamePrefixed ::= domain-name '_' string
// Therefore, the only requirement imposed here is the occurrence of at
// least one underscore that has at least one character before and after it.
type ProgramCode struct {
	Type    string `xml:"upnp:type,attr"`
	Content string `xml:",chardata"` //pattern ".+_.+"
}

type Rating struct {
	Type    string `xml:"upnp:type,attr"` // RatingType ENUM
	Content string `xml:",chardata"`      // Union RatingMPAA/ESRB/RIAA/TVGUIDE NUM
}

type ProgramPreserved struct {
	StartTime               string `xml:"upnp:startTime,attr,omitempty"` //required for ProgramPreserved
	StartTimeDaylightSaving string `xml:"upnp:startTimeDaylightSaving,attr,omitempty"`
	EndTime                 string `xml:"upnp:endTime,attr,omitempty"`
	EndTimeDaylightSaving   string `xml:"upnp:endTimeDaylightSaving,attr,omitempty"`
}

type Program struct {
	XMLName   xml.Name `xml:"upnp program"`
	Preserved string   `xml:"upnp:preserved,attr"`
	Content   string   `xml:",chardata"`
}

type UpnpRecordedObject struct {
	ProgramTitle       string            `xml:"upnp price"`
	SeriesTitle        string            `xml:"upnp seriesTitle"`
	ProgramID          *ProgramType      `xml:"upnp programID"`
	SeriesID           *ProgramType      `xml:"upnp seriesID"`
	ChannelID          string            `xml:"upnp channel"` // Channel ENUM
	EpisodeCount       uint64            `xml:"upnp episodeCount"`
	EpisodeNumber      uint64            `xml:"upnp episodeNumber"`
	ProgramCode        *ProgramCode      `xml:"upnp programCode"`
	Rating             *Rating           `xml:"upnp rating"`
	EpisodeType        string            `xml:"upnp episodeType"`
	ProgramPreserved   *ProgramPreserved `xml:"upnp programPreserved"`
	PreservedTimeRange *ProgramPreserved `xml:"upnp preservedTimeRange"`
	ProgramList        []*ProgramType    `xml:"upnp programList"`
}

// =============================-=============================
//
//	User Channel and EPG Feature Properties
//
// =============================-=============================
type ChannelGroupName struct {
	Id string `xml:"upnp:id,attr"` // pattern ".+_.+"
}

type Price struct {
	XMLName  xml.Name `xml:"upnp price"`
	Currency string   `xml:"upnp currency,attr"`
	Content  float64  `xml:",chardata"`
}

type UpnpUserChannelEPG struct {
	ChannelGroupName   *ChannelGroupName `xml:"upnp channelGroupName"`
	CallSign           string            `xml:"upnp callSign"`
	NetworkAffiliation string            `xml:"upnp networkAffiliation"`
	ServiceProvider    string            `xml:"upnp serviceProvider"`
	Price              *Price
	PayPerView         bool     `xml:"upnp payPerView"`
	EpgProviderName    string   `xml:"upnp epgProviderName"`
	DateTimeRange      *ISO8601 `xml:"upnp dateTimeRange"`
}

// =============================-=============================
//
//	Radio Broadcast Feature Properties
//
// =============================-=============================
type UpnpRadioBroadcast struct {
	RadioCallSign  string `xml:"upnp radioCallSign"`
	RadioStationID string `xml:"upnp radioStationID"`
	RadioBand      string `xml:"upnp radioBand"`
}

// =============================-=============================
//
//	Video Broadcast Feature Properties
//
// =============================-=============================
type ISO8601 struct {
	DaylightSaving string `xml:"upnp:daylightSaving,attr,omitempty"`
	Content        string `xml:",chardata"`
}

type UpnpVideoBroadcast struct {
	ChannelNr          int64               `xml:"upnp channelNr"`
	ChannelName        string              `xml:"upnp channelName"`
	ScheduledStartTime *ISO8601            `xml:"upnp scheduledStartTime"`
	ScheduledEndTime   *ISO8601            `xml:"upnp scheduledEndTime"`
	ScheduledDuration  *AVUnsignedDuration `xml:"upnp scheduledDuration"`
}

// =============================-=============================
//
//	Physical Tuner Feature Properties
//
// =============================-=============================
type UpnpTunerStatus struct {
	SignalStrength int8   `xml:"upnp signalStrength"` // values between -1 and 100
	SignalLocked   bool   `xml:"upnp signalLocked"`
	Tuned          string `xml:"upnp tuned"`
}

// =============================-=============================
//
//	Bookmark Feature Properties
//
// =============================-=============================
type UDN struct {
	XMLName     xml.Name `xml:"upnp deviceUDN"`
	ServiceType string   `xml:"upnp:serviceType,attr"`
	ServiceId   string   `xml:"upnp:serviceId,attr"`
	Content     url.URL  `xml:",chardata"` // startwith 'uuid:'
}

type UpnpBookmark struct {
	BookmarkID              string `xml:"upnp bookmarkID"`
	BookmarkedObjectID      string `xml:"upnp bookmarkedObjectID"`
	DeviceUDN               UDN
	StateVariableCollection string `xml:"upnp stateVariableCollection"`
}

// =============================-=============================
//
//	Foreign MetaData Feature Properties
//
// =============================-=============================
type ForeignMetaDataBody struct {
	XmlFlag          bool `xml:"upnp:xmlFlag,attr"`
	MIMEType         bool `xml:"upnp:mimeType,attr,omitempty"` //pattern "[a-zA-Z0-9_./]+
	Attrs            AnyAttribute
	FmEmbeddedXML    AnyElement   `xml:"upnp fmEmbeddedXML"`
	FmEmbeddedString AnyAttribute `xml:"upnp fmEmbeddedString"`
	FmURI            AnyAttribute `xml:"upnp fmURI"`
}

type UpnpForeignMetaData struct {
	Type       string `xml:"upnp:type,attr"` // string pattern "[a-zA-Z0-9_.]+
	Attrs      AnyAttribute
	Elems      AnyElement          `xml:",any"`
	FmID       string              `xml:"upnp fmId,omitempty"`
	FmClass    string              `xml:"upnp fmClass,omitempty"`
	FmProvider string              `xml:"upnp fmProvider,omitempty"`
	FmBody     ForeignMetaDataBody `xml:"upnp fmBody,omitempty"`
}

// =============================-=============================
//
//	Miscellaneous Feature Properties
//
// =============================-=============================
type UpnpMisc struct {
	DVDRegionCode       int64  `xml:"upnp DVDRegionCode"`
	OriginalTrackNumber int64  `xml:"upnp originalTrackNumber"`
	Toc                 string `xml:"upnp toc"`
	UserAnnotation      string `xml:"upnp userAnnotation"`
}

// =============================-=============================
//
//	Object Tracking Feature Properties
//
// =============================-=============================
type UpnpObjectTracking struct {
	ContainerUpdateID      uint64 `xml:"upnp containerUpdateID"`
	ObjectUpdateID         uint64 `xml:"upnp objectUpdateID"`
	TotalDeletedChildCount uint64 `xml:"upnp totalDeletedChildCount"`
	SegmentID              string `xml:"upnp segmentID"`
}

// =============================-=============================
//
//	Content Protection Feature Properties
//
// =============================-=============================
type Owner struct {
	XMLName xml.Name `xml:"upnp role"`
	Lock    bool     `xml:"lock,attr"`
	Content string   `xml:",chardata"`
}

type InclusionControl struct {
	XMLName xml.Name `xml:"upnp role"`
	Content string   `xml:",chardata"`
}

type UpnpContentProtection struct {
	ObjectOwner      []*Owner            `xml:"upnp objectOwner"`
	InclusionControl []*InclusionControl `xml:"upnp inclusionControl"`
}
