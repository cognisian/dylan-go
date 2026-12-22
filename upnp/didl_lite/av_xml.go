package didl_lite

import (
	"encoding/xml"
	"errors"
	"regexp"
)

///////////////////////////////////////////////////////////////////////////////
// Schema for UPnP A/V AV
///////////////////////////////////////////////////////////////////////////////

// Constants
const (
	DateTimeRegEx           = "[^\\.]*"
	SignedDurationRegEx     = "[-+]P([0-9]*D)?(2[0-3]|[0-1][0-9])(:[0-5][0-9]){2}"
	UnsignedDurationRegEx   = "P([0-9]*D)?(2[0-3]|[0-1][0-9])(:[0-5][0-9]){2}"
	CdsDurationdecimalRegEx = "[-+]?[0-9]+(:[0-5][0-9]){2}(\\.[0-9]+)?"
)

// AV Named Constants ENUM
var AV = newAVRegistry()

func newAVRegistry() *avNames {
	return &avNames{
		ALL:             "ALL",
		ANY:             "ANY",
		AUTO:            "AUTO",
		DEFAULT:         "DEFAULT",
		FIRST_RUN:       "FIRST_RUN",
		HIGHEST:         "HIGHEST",
		INFINITY:        "INFINITY",
		LOWEST:          "LOWEST",
		NOT_IMPLEMENTED: "NOT_IMPLEMENTED",
		NOW:             "NOW",
		OBJECTID:        "OBJECTID",
		PREDEF:          "PREDEF",
		REPEAT:          "REPEAT",
		UNBOUNDED:       "UNBOUNDED",
		UNKNOWN:         "UNKNOWN",
	}
}

type avNames struct {
	ALL             string
	ANY             string
	AUTO            string
	DEFAULT         string
	FIRST_RUN       string
	HIGHEST         string
	INFINITY        string
	LOWEST          string
	NOT_IMPLEMENTED string
	NOW             string
	OBJECTID        string
	PREDEF          string
	REPEAT          string
	UNBOUNDED       string
	UNKNOWN         string
}

var AVDays = newAVDaysRegistry()

func newAVDaysRegistry() *avDayOfWeek {
	return &avDayOfWeek{
		SUN: "SUN",
		MON: "MON",
		TUE: "TUE",
		WED: "WED",
		THU: "THU",
		FRI: "FRI",
		SAT: "SAT",
	}
}

type avDayOfWeek struct {
	SUN string
	MON string
	TUE string
	WED string
	THU string
	FRI string
	SAT string
}

// AV StorgeMedium Constants ENUM
var StorgeMedium = newStorgeMediumRegistry()

func newStorgeMediumRegistry() *storgeMediumNames {
	return &storgeMediumNames{
		UNKNOW:          "UNKNOW",
		DV:              "DV",
		MINI_DV:         "MINI_DV",
		VHS:             "VHS",
		W_VHS:           "W_VHS",
		S_VHS:           "S_VHS",
		D_VHS:           "D_VHS",
		VHSC:            "VHSC",
		VIDEO8:          "VIDEO8",
		HI8:             "HI8",
		CD_ROM:          "CD_ROM",
		CD_DA:           "CD_DA",
		CD_R:            "CD_R",
		CD_RW:           "CD_RW",
		VIDEO_CD:        "VIDEO_CD",
		SACD:            "SACD",
		MD_AUDIO:        "MD_AUDIO",
		MD_PICTURE:      "MD_PICTURE",
		DVD_ROM:         "DVD_ROM",
		DVD_VIDEO:       "DVD_VIDEO",
		DVD_PLUS_R:      "DVD_PLUS_R",
		DVD_R:           "DVD_R",
		DVD_PLUS_RW:     "DVD_PLUS_RW",
		DVD_RW:          "DVD_RW",
		DVD_RAM:         "DVD_RAM",
		DVD_AUDIO:       "DVD_AUDIO",
		DAT:             "DAT",
		LD:              "LD",
		HDD:             "HDD",
		MICRO_MV:        "MICRO_MV",
		NETWORK:         "NETWORK",
		NONE:            "NONE",
		NOT_IMPLEMENTED: "NOT_IMPLEMENTED",
		SD:              "SD",
		PC_CARD:         "PC_CARD",
		MMC:             "MMC",
		CF:              "CF",
		BD:              "BD",
		MS:              "MS",
		HD_DVD:          "HD_DVD",
	}
}

type storgeMediumNames struct {
	UNKNOW          string
	DV              string
	MINI_DV         string
	VHS             string
	W_VHS           string
	S_VHS           string
	D_VHS           string
	VHSC            string
	VIDEO8          string
	HI8             string
	CD_ROM          string
	CD_DA           string
	CD_R            string
	CD_RW           string
	VIDEO_CD        string
	SACD            string
	MD_AUDIO        string
	MD_PICTURE      string
	DVD_ROM         string
	DVD_VIDEO       string
	DVD_PLUS_R      string
	DVD_R           string
	DVD_PLUS_RW     string
	DVD_RW          string
	DVD_RAM         string
	DVD_AUDIO       string
	DAT             string
	LD              string
	HDD             string
	MICRO_MV        string
	NETWORK         string
	NONE            string
	NOT_IMPLEMENTED string
	SD              string
	PC_CARD         string
	MMC             string
	CF              string
	BD              string
	MS              string
	HD_DVD          string
}

// AV RadioBand names ENUM
var RadioBand = newRadioBandRegistry()

func newRadioBandRegistry() *radioBand {
	return &radioBand{
		AM:        "AM",
		FM:        "FM",
		SHORTWAVE: "Shortwave",
		INTERNET:  "Internet",
		SATELLITE: "Satellite",
	}
}

type radioBand struct {
	AM        string
	FM        string
	SHORTWAVE string
	INTERNET  string
	SATELLITE string
}

// AV RadioBand names ENUM
var Channel = newChannelRegistry()

func newChannelRegistry() *channel {
	return &channel{
		ANALOG:    "ANALOG",
		DIGITAL:   "DIGITAL",
		FREQUENCY: "FREQUENCY",
		SI:        "SI",
		LINE:      "LINE",
		NETWORK:   "NETWORK",
	}
}

type channel struct {
	ANALOG    string
	DIGITAL   string
	FREQUENCY string
	SI        string
	LINE      string
	NETWORK   string
}

// AV Rating Type names ENUM
var RatingType = newRatingTypeRegistry()

func newRatingTypeRegistry() *ratingType {
	return &ratingType{
		MPAA:         "MPAA.ORG",
		RIAA:         "RIAA.ORG",
		ESRB:         "ESRB.ORG",
		TVGUIDELINES: "TVGUIDELINES.ORG",
	}
}

type ratingType struct {
	MPAA         string
	RIAA         string
	ESRB         string
	TVGUIDELINES string
}

// AV MPAA Ratings names ENUM
var RatingMPAA = newRatingMPAARegistry()

func newRatingMPAARegistry() *ratingMPAA {
	return &ratingMPAA{
		G:     "G",
		PG:    "PG",
		R:     "R",
		PG_13: "PG_13",
		NC_17: "NC_17",
		NR:    "NR",
	}
}

type ratingMPAA struct {
	G     string
	PG    string
	R     string
	PG_13 string
	NC_17 string
	NR    string
}

// AV RIAA Ratings names ENUM
var RatingRIAA = newRatingRIAARegistry()

func newRatingRIAARegistry() *ratingRIAA {
	return &ratingRIAA{
		EMPTY: "",
		PA_EC: "PA-EC",
	}
}

type ratingRIAA struct {
	EMPTY string
	PA_EC string
}

// AV ESRB Ratings names ENUM
var RatingESRB = newRatingESRBRegistry()

func newRatingESRBRegistry() *ratingESRB {
	return &ratingESRB{
		EC:  "EC",
		E:   "E",
		E10: "E10+",
		T:   "E",
		A:   "A",
		AO:  "AO",
		RP:  "RP",
	}
}

type ratingESRB struct {
	EC  string
	E   string
	E10 string
	T   string
	A   string
	AO  string
	RP  string
}

// AV TVGUIDELINES Ratings names ENUM
var RatingTVGUIDE = newRatingTVGUIDERegistry()

func newRatingTVGUIDERegistry() *ratingTVGUIDE {
	return &ratingTVGUIDE{
		TV_Y:    "TV-Y",
		TV_Y7:   "TV-Y7",
		TV_Y7FV: "TV-Y7FV",
		TV_G:    "TV-G",
		TV_PG:   "TV-PG",
		TV_14:   "TV-14",
		TV_MA:   "TV-MA",
	}
}

type ratingTVGUIDE struct {
	TV_Y    string
	TV_Y7   string
	TV_Y7FV string
	TV_G    string
	TV_PG   string
	TV_14   string
	TV_MA   string
}

// Time Datatypes
//
// EBNF from ScheduledRecording:1 1.00
//
//	sched-start		::=	date-time	|
//						day-of-yr-time	|
//						named-day-time	|
//						T-labeled-time	|
//						'NOW'
//	start-range		::=	(date-time|'NOW') '/' (date-time|'INFINITY')
//
//	duration		::=	'P' [n 'D'] time
//	duration-long	::=	duration|'INFINITY'
//	duration-any	::=	duration|'INFINITY'|'ANY'
//	duration-adj	::=	('+'|'-') duration
//	duration-range	::=	duration '/' duration-long
//
//	date-time		::=	yyyy '-' mm '-' dd T-labeled-time
//	day-of-yr-time	::=	         mm '-' dd T-labeled-time
//	named-day-time	::=	         named-day T-labeled-time
//
//	T-labeled-time	::=	'T' time [zone]
//	time			::=	HH ':' MM ':' SS
//	zone			::=	'Z'|(('+'|'-') HH ':' MM)
//	month-day		::=	mm '-' dd
//	named-day		::=	'MON'|'TUE'|'WED'|'THU'|'FRI'|'SAT'|'SUN'|
//								'MON-FRI'|'MON-SAT'
//	n				::=	1*DIGIT (* non-negative integer *)
//	yyyy			::=	4DIGIT  (* 0001-9999 *)
//	mm				::=	2DIGIT  (* 01-12 *)
type AVDateTime struct {
	// Disallows fractional seconds value = "[^\.]*"
	DateTime string `xml:",chardata"`
}

// Implement StartDate encoding
func (d *AVDateTime) UnmarshalXML(decoder *xml.Decoder, start xml.StartElement) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}

	switch tok := token.(type) {
	case xml.StartElement:
		element := &AVDateTime{}

		if err = decoder.DecodeElement(element, &tok); err != nil {
			return err
		} else {
			match, err := regexp.MatchString(DateTimeRegEx, element.DateTime)
			if err != nil {
				return err
			} else if !match {
				if element.DateTime != AV.NOW {
					return errors.New("Content of dateTime does meet format standard")
				}
			} else {
				d.DateTime = element.DateTime
			}
		}
	case xml.EndElement:
		return nil
	}

	return nil
}

type AVSignedDuration struct {
	// Signed Duration in days,hrs and mins value="[-+]P([0-9]*D)?(2[0-3]|[0-1][0-9])(:[0-5][0-9]){2}"
	SignedDuration string `xml:",chardata"`
}

// Implement SignedDuration encoding
func (d *AVSignedDuration) UnmarshalXML(decoder *xml.Decoder, start xml.StartElement) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}

	switch tok := token.(type) {
	case xml.StartElement:
		element := &AVSignedDuration{}

		if err = decoder.DecodeElement(element, &tok); err != nil {
			return err
		} else {
			match, err := regexp.MatchString(DateTimeRegEx, element.SignedDuration)
			if err != nil {
				return err
			} else if !match {
				return errors.New("Content of signedDuration does meet format standard")
			} else {
				d.SignedDuration = element.SignedDuration
			}
		}
	case xml.EndElement:
		return nil
	}

	return nil
}

type AVUnsignedDuration struct {
	// Unsigned Duration in days,hrs and mins value="P([0-9]*D)?(2[0-3]|[0-1][0-9])(:[0-5][0-9]){2}"
	UnsignedDuration string `xml:",chardata"`
}

// Implement SignedDuration encoding
func (d *AVUnsignedDuration) UnmarshalXML(decoder *xml.Decoder, start xml.StartElement) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}

	switch tok := token.(type) {
	case xml.StartElement:
		element := &AVUnsignedDuration{}

		if err = decoder.DecodeElement(element, &tok); err != nil {
			return err
		} else {
			match, err := regexp.MatchString(DateTimeRegEx, element.UnsignedDuration)
			if err != nil {
				return err
			} else if !match {
				if element.UnsignedDuration != AV.INFINITY ||
					element.UnsignedDuration != AV.ANY {
					return errors.New("Content of unsignedDateTime does meet format standard")
				}
			} else {
				d.UnsignedDuration = element.UnsignedDuration
			}
		}
	case xml.EndElement:
		return nil
	}

	return nil
}

// Original duration definition in CDS:1
type CdsDurationDecimal struct {
	Duration string `xml:",chardata"`
}

type AnyAttribute struct {
	Attrs []xml.Attr `xml:",any,attr"`
}

type AnyElement struct {
	XMLName []xml.Name
	Content []byte `xml:",innerxml"`
}

type DateTimeRange struct {
	Token string `xml:",chardata"` // pattern ".+/.+"
}
