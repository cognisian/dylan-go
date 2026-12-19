package didl_lite

import (
	"encoding/xml"
	"errors"
	"reflect"
	"strings"
)

func DeepCopy(src, dst any) error {
	if src == nil || dst == nil {
		return errors.New("src and dst cannot be nil")
	}

	dstVal := reflect.ValueOf(dst)
	if dstVal.Kind() != reflect.Ptr || dstVal.IsNil() {
		return errors.New("dst must be a non-nil pointer")
	}

	srcVal := reflect.ValueOf(src)
	return deepCopyValue(srcVal, dstVal.Elem())
}

func deepCopyValue(src, dst reflect.Value) error {
	if !src.IsValid() || !dst.CanSet() {
		return nil
	}

	// Unwrap source pointers
	for src.Kind() == reflect.Ptr {
		if src.IsNil() {
			return nil
		}
		src = src.Elem()
	}

	// Allocate destination pointers if needed
	if dst.Kind() == reflect.Ptr {
		if dst.IsNil() {
			dst.Set(reflect.New(dst.Type().Elem()))
		}
		return deepCopyValue(src, dst.Elem())
	}

	switch src.Kind() {
	case reflect.Struct:
		if dst.Kind() != reflect.Struct {
			return nil
		}
		// Special case: copy value-types like time.Time directly if assignable
		if src.Type().AssignableTo(dst.Type()) && src.Type().PkgPath() == "time" {
			dst.Set(src)
			return nil
		}
		for i := 0; i < src.NumField(); i++ {
			srcFieldType := src.Type().Field(i)
			if !srcFieldType.IsExported() {
				continue
			}

			// Handle embedded (anonymous) structs by recursing into dst
			if srcFieldType.Anonymous {
				if err := deepCopyValue(src.Field(i), dst); err != nil {
					return err
				}
				continue
			}

			dstField := dst.FieldByName(srcFieldType.Name)
			if dstField.IsValid() && dstField.CanSet() {
				if err := deepCopyValue(src.Field(i), dstField); err != nil {
					return err
				}
			}
		}

	case reflect.Slice:
		if dst.Kind() != reflect.Slice || src.IsNil() {
			return nil
		}
		newSlice := reflect.MakeSlice(dst.Type(), src.Len(), src.Len())
		for i := 0; i < src.Len(); i++ {
			if err := deepCopyValue(src.Index(i), newSlice.Index(i)); err != nil {
				return err
			}
		}
		dst.Set(newSlice)

	case reflect.Map:
		if dst.Kind() != reflect.Map || src.IsNil() {
			return nil
		}
		newMap := reflect.MakeMapWithSize(dst.Type(), src.Len())
		iter := src.MapRange()
		for iter.Next() {
			newKey := reflect.New(dst.Type().Key()).Elem()
			newVal := reflect.New(dst.Type().Elem()).Elem()
			if err := deepCopyValue(iter.Key(), newKey); err != nil {
				return err
			}
			if err := deepCopyValue(iter.Value(), newVal); err != nil {
				return err
			}
			newMap.SetMapIndex(newKey, newVal)
		}
		dst.Set(newMap)

	default:
		if src.Type().AssignableTo(dst.Type()) {
			dst.Set(src)
		} else if src.Type().ConvertibleTo(dst.Type()) {
			dst.Set(src.Convert(dst.Type()))
		}
	}

	return nil
}

// Golang XML Marshal/Unmarshal bools
// Create type to process booleans (true/false, 1/0)
type BoolInt bool

// MarshalText converts the boolean to "1" or "0"
func (b BoolInt) MarshalText() ([]byte, error) {
	if b {
		return []byte("true"), nil
	}
	return []byte("false"), nil
}

// UnmarshalXMLAttr converts the XML attribute string into a BoolInt
func (b *BoolInt) UnmarshalXMLAttr(attr xml.Attr) error {
	val := strings.ToLower(attr.Value)
	if val == "true" || val == "1" {
		*b = true
	} else {
		*b = false
	}
	return nil
}

// XML Namespaces for DIDL-Lite
const (
	DIDL_NS    = "urn:schemas-upnp-org:metadata-1-0/DIDL-Lite/"
	DC_NS      = "http://purl.org/dc/elements/1.1/"
	UPNP_NS    = "urn:schemas-upnp-org:metadata-1-0/upnp/"
	DLNA_NS    = "urn:schemas-dlna-org:metadata-1-0/"
	XSI_NS     = "http://www.w3.org/2001/XMLSchema-instance"
	AV_NS      = "http://www.upnp.org/schemas/av/av.xsd"
	SCHEMA_LOC = "urn:schemas-upnp-org:metadata-1-0/DIDL-Lite/ " +
		"http://www.upnp.org/schemas/av/didl-lite-v2-20060531.xsd " +
		"urn:schemas-upnp-org:metadata-1-0/upnp/ " +
		"http://www.upnp.org/schemas/av/upnp-v2-20061231.xsd"
)

// DIDL-Lite Container WriteStatus ENUM
var Status = newStatusRegistry()

func newStatusRegistry() *statusNames {
	return &statusNames{
		WRITEABLE_STATUS:     "WRITEABLE",
		PROTECTED_STATUS:     "PROTECTED",
		NOT_WRITEABLE_STATUS: "NOT_WRITEABLE",
		UNKNOWN_STATUS:       "UNKNOWN",
		MIXED_STATUS:         "MIXED",
	}
}

type statusNames struct {
	WRITEABLE_STATUS     string
	PROTECTED_STATUS     string
	NOT_WRITEABLE_STATUS string
	UNKNOWN_STATUS       string
	MIXED_STATUS         string
}

///////////////////////////////////////////////////////////
// DIDL-Lite types used by DIDL-Lite objects
// These are defined in the DC XSD, AV XSD, UPNP XSD etc.
// We prefix and use lower cas xml to name to keep the XML
// details/implementation private
///////////////////////////////////////////////////////////

// Subset of Dublin Core (DCNS) elements used by DIDL-Lite
type xmlDublinElements struct {
	Contributor string `xml:"contributor,omitempty"`
	Creator     string `xml:"creator,omitempty"`
	Date        string `xml:"date,omitempty"`
	Description string `xml:"description,omitempty"`
	Language    string `xml:"language,omitempty"`
	Publisher   string `xml:"publisher,omitempty"`
	Relation    string `xml:"relation,omitempty"`
	Rights      string `xml:"rights,omitempty"`
}

// Need custom marshaller to correctly add the xmlns prefix to Dublin Element tags
func (de xmlDublinElements) MarshalXML(e *xml.Encoder, start xml.StartElement) error {

	// Shadow struct to add the xmlns prefix to tag names
	type showdowDublinElems struct {
		Contributor string `xml:"dc:contributor,omitempty"`
		Creator     string `xml:"dc:creator,omitempty"`
		Date        string `xml:"dc:date,omitempty"`
		Description string `xml:"dc:description,omitempty"`
		Language    string `xml:"dc:language,omitempty"`
		Publisher   string `xml:"dc:publisher,omitempty"`
		Relation    string `xml:"dc:relation,omitempty"`
		Rights      string `xml:"dc:rights,omitempty"`
	}
	aux := showdowDublinElems{
		Contributor: de.Contributor,
		Creator:     de.Creator,
		Date:        de.Date,
		Description: de.Description,
		Language:    de.Language,
		Publisher:   de.Publisher,
		Relation:    de.Relation,
		Rights:      de.Rights,
	}

	return e.EncodeElement(aux, start)
}

// This a type used to set the child element of the DIDL root tag
// The DIDL-Lite specification list these as an unbounded choice.
type xmlDeclarationType struct {
	Items        []*xmlItem       `xml:"item,omitempty"`
	Containers   []*xmlContainer  `xml:"container,omitempty"`
	Descriptions []*xmlDescriptor `xml:"desc,omitempty"`
}

///////////////////////////////////////////////////////////
// DIDL-Lite XML
///////////////////////////////////////////////////////////

// These are the set of required and optional attributes and child tags for
// high level DIDL container/item objects
type xmlObject struct {
	ID            string  `xml:"id,attr"`
	ParentID      string  `xml:"parentID,attr"`
	Restricted    BoolInt `xml:"restricted,attr"`
	NeverPlayable BoolInt `xml:"neverPlayable,attr,omitempty"`
	Title         string  `xml:"title"` // must be first child element of a container
	Class         string  `xml:"class"` // must follow Title element
}

// Need custom marshaller to correctly add the xmlns prefix to Title/Class tags
func (o xmlObject) MarshalXML(e *xml.Encoder, start xml.StartElement) error {

	// Encode the parent <tag> opening element
	// (ie container/item tags that this Object attrs belong to)
	if err := e.EncodeToken(start); err != nil {
		return err
	}

	// Add the title/class tags in correct order with the correct xmlns prefix
	titleStart := xml.StartElement{
		Name: xml.Name{
			Local: "dc:title",
			Space: DC_NS,
		}}
	if err := e.EncodeElement(o.Title, titleStart); err != nil {
		return err
	}

	classStart := xml.StartElement{
		Name: xml.Name{
			Local: "upnp:class",
			Space: UPNP_NS,
		}}
	if err := e.EncodeElement(o.Class, classStart); err != nil {
		return err
	}

	return e.EncodeToken(start.End())
}

// DIDL-Lite Descriptor
// A'desc' element identifies a descriptor.
// A descriptor is intended to contain a block of metadata.
// The bio of a music artist is an example use of 'desc'.
// A 'desc' element may possess child elements from any namespace except the
// DIDL-Lite namespace.
// A value for 'id' is required.
// THis is the DTO struct used to define the XML structure
type xmlDescriptor struct {
	XMLName   xml.Name `xml:"desc"`
	ID        string   `xml:"id,attr"`
	Namespace string   `xml:"namespace,attr"`
	Type      string   `xml:"type,attr,omitempty"`
	Data      string   `xml:",chardata"`
}

// This is the public data structure to be manipulated by app
type DidlLiteDescriptor struct {
	ID        string
	Namespace string
	Type      string
	Data      string
}

// Marshal the DidlLiteItem to the xmlItem struct
func (src *DidlLiteDescriptor) CopyToXmlDescriptor() *xmlDescriptor {

	return &xmlDescriptor{
		ID:        src.ID,
		Namespace: src.Namespace,
		Type:      src.Type,
		Data:      src.Data,
	}
}

// DIDL-Lite Item
// An item most often represents a single piece of AV data, such as a CD track,
// a movie or an audio file. Items may be playable, meaning they have
// information that can be played on a rendering device.
//
// In all cases, the first element in each xmlItem child element sequence is
// required to be "dc:title".
// The 'upnp:class' element must also appear under item.
// Each item is additionally required to specify a value for the 'id' attribute.
// If the item is actually a reference to another item, a value for 'refID' is specified.
// Each item is also required to specify a value for the 'parentID' attribute and
// the 'restricted' attribute (true, false, 1, 0).
// When restricted="true", the ability to change or delete the item is restricted.
//
// This is the DTO struct used to define the XML structure
type xmlItem struct {
	XMLName xml.Name `xml:"item"`
	xmlObject
	xmlDublinElements
	UpnpCommonElements
	RefID      string         `xml:"refID,attr"`
	Resource   *UpnpResource  `xml:"res,omitempty"`
	Descriptor *xmlDescriptor `xml:"desc,omitempty"`
}

// This is the public data structure to be manipulated by app
type DidlLiteItem struct {
	// Object
	ID            string
	ParentID      string
	Restricted    bool
	NeverPlayable bool
	Title         string
	Class         string
	// DublinElements
	Contributor string
	Creator     string
	Date        string
	Description string
	Language    string
	Publisher   string
	Relation    string
	Rights      string
	// UpnpCommonElements
	SearchClass string
	CreateClass string
	WriteStatus string
	// Didl Item
	RefID      string
	Resource   *UpnpResource
	Descriptor *DidlLiteDescriptor
}

// Marshal the DidlLiteItem to the xmlItem struct
func (src *DidlLiteItem) CopyToXmlItem() *xmlItem {

	xmlDublin := xmlDublinElements{}
	DeepCopy(src, &xmlDublin)

	xmlUpnpCommon := UpnpCommonElements{}
	DeepCopy(src, xmlUpnpCommon)

	xmlDesc := xmlDescriptor{}
	DeepCopy(src, &xmlDesc)

	xmlUpnpRes := UpnpResource{}
	DeepCopy(src.Resource, &xmlUpnpRes)

	return &xmlItem{
		xmlObject: xmlObject{
			ID:            src.ID,
			ParentID:      src.ParentID,
			Restricted:    BoolInt(src.Restricted),
			NeverPlayable: BoolInt(src.NeverPlayable),
			Title:         src.Title,
			Class:         src.Class,
		},
		xmlDublinElements:  xmlDublin,
		UpnpCommonElements: xmlUpnpCommon,
		RefID:              src.RefID,
		Resource:           &xmlUpnpRes,
		Descriptor:         &xmlDesc,
	}
}

// DIDL-Lite Container
// A container instance represents a collection of objects. Containers can
// represent the physical organization of objects (storage containers) or logical
// collections.  Logical collections can have formal definitions of their contents
// or they can be arbitrary collections. Containers can be either homogeneous,
// containing objects that are all of the same class, or heterogeneous,
// containing objects of mixed class. Containers can contain other containers.
//
// In all cases, the first element in container child element sequence is required to be "dc:title".
// The 'upnp:class' must also appear under container.
// Each container is required to specify a value for the 'id' and
// 'parentID' attributes.
// Each container is also required to specify a value for the 'restricted' attribute
// (true, false, 1, 0).
// When restricted="true", the ability to change or delete the xmlContainer is restricted.
type xmlContainer struct {
	XMLName xml.Name `xml:"container"`
	xmlObject
	UpnpContainerElement
	xmlDublinElements
	Searchable BoolInt `xml:"searchable,attr"`
	ChildCount uint32  `xml:"childCount,attr"`
	xmlDeclarationType
	Resource *UpnpResource `xml:"res,omitempty"`
}

// This is the public data structure to be manipulated by app
type DidlLiteContainer struct {
	// Object
	ID            string
	ParentID      string
	Restricted    bool
	NeverPlayable bool
	Title         string
	Class         string
	// DublinElements
	Contributor string
	Creator     string
	Date        string
	Description string
	Language    string
	Publisher   string
	Relation    string
	Rights      string
	// UpnpCommonElements
	SearchClass string
	CreateClass string
	WriteStatus string
	// Didl Container
	Searchable   bool
	ChildCount   uint32
	Items        []*DidlLiteItem
	Containers   []*DidlLiteContainer
	Descriptions []*DidlLiteDescriptor
	Resource     *UpnpResource
}

// Marshal the DidlLiteItem to the xmlItem struct
func (src *DidlLiteContainer) CopyToXmlContainer() *xmlContainer {

	items := make([]*xmlItem, len(src.Items))
	for _, v := range src.Items {

		xmlItem := v.CopyToXmlItem()
		items = append(items, xmlItem)
	}

	containers := make([]*xmlContainer, len(src.Containers))
	for _, v := range src.Containers {

		xmlContainer := v.CopyToXmlContainer()
		containers = append(containers, xmlContainer)
	}

	descs := make([]*xmlDescriptor, len(src.Descriptions))
	for _, v := range src.Descriptions {

		xmlDesc := v.CopyToXmlDescriptor()
		descs = append(descs, xmlDesc)
	}

	// Make the DIDL-Lite XML container struct
	res := &xmlContainer{
		xmlObject: xmlObject{
			ID:            src.ID,
			ParentID:      src.ParentID,
			Restricted:    BoolInt(src.Restricted),
			NeverPlayable: BoolInt(src.NeverPlayable),
			Title:         src.Title,
			Class:         src.Class,
		},
		Searchable: BoolInt(src.Searchable),
		ChildCount: src.ChildCount,
		xmlDeclarationType: xmlDeclarationType{
			Items:        items,
			Containers:   containers,
			Descriptions: descs,
		},
	}

	xmlDublin := xmlDublinElements{}
	DeepCopy(src, &xmlDublin)
	res.xmlDublinElements = xmlDublin

	xmlUpnpContainerElem := UpnpContainerElement{}
	DeepCopy(src, &xmlUpnpContainerElem)
	res.UpnpContainerElement = xmlUpnpContainerElem

	xmlUpnpRes := UpnpResource{}
	if src.Resource != nil {
		DeepCopy(src, &xmlUpnpRes)
		res.Resource = &xmlUpnpRes
	}

	return res
}

// /////////////////////////////////////////////////////////////////////////////
// DIDL Lite Structure
// Root DIDL-Lite XML object
// Unmarshalling this structure will work but Marshaling this structure
// will not add the correct xmlns prefix to the attributes so need to
// implement a custom Marshaler
type xmlRoot struct {
	XMLName  xml.Name `xml:"DIDL-Lite"`
	DidlNS   string   `xml:"xmlns,attr"`
	DcNS     string   `xml:"dc,attr"`
	UpnpNS   string   `xml:"upnp,attr"`
	DlnaNS   string   `xml:"dlna,attr"`
	SchemaNS string   `xml:"xsi,attr"`
	Xloc     string   `xml:"schemaLocation,attr"`
	xmlDeclarationType
}

// This is the publicly managed object to be maniplated by app. It is also
// the entry point for marshalling and unmarshalling the Didl Lite XML
type DidlLite struct {
	Items        []*DidlLiteItem
	Containers   []*DidlLiteContainer
	Descriptions []*DidlLiteDescriptor
}

// Custom Marshal to convert the flat DidlLite into the correct XML struct
func (dl DidlLite) MarshalXML(e *xml.Encoder, start xml.StartElement) error {

	type shadowXmlRoot struct {
		XMLName  xml.Name `xml:"DIDL-Lite"`
		DidlNS   string   `xml:"xmlns,attr"`
		DcNS     string   `xml:"xmlns:dc,attr"`
		UpnpNS   string   `xml:"xmlns:upnp,attr"`
		DlnaNS   string   `xml:"xmlns:dlna,attr"`
		SchemaNS string   `xml:"xmlns:xsi,attr"`
		Xloc     string   `xml:"xsi:schemaLocation,attr"`
		xmlDeclarationType
	}
	dto := shadowXmlRoot{
		XMLName: xml.Name{
			Local: "DIDL-Lite",
			Space: DIDL_NS,
		},
		DidlNS:   DIDL_NS,
		DcNS:     DC_NS,
		UpnpNS:   UPNP_NS,
		DlnaNS:   DLNA_NS,
		SchemaNS: XSI_NS,
		Xloc:     SCHEMA_LOC,
	}

	items := make([]*xmlItem, len(dl.Items))
	for _, v := range dl.Items {

		xmlItem := v.CopyToXmlItem()
		items = append(items, xmlItem)
	}
	dto.xmlDeclarationType.Items = items

	containers := make([]*xmlContainer, len(dl.Containers))
	for _, v := range dl.Containers {

		xmlContainer := v.CopyToXmlContainer()
		containers = append(containers, xmlContainer)
	}
	dto.xmlDeclarationType.Containers = containers

	descs := make([]*xmlDescriptor, len(dl.Descriptions))
	for _, v := range dl.Descriptions {

		xmlDesc := v.CopyToXmlDescriptor()
		descs = append(descs, xmlDesc)
	}
	dto.xmlDeclarationType.Descriptions = descs

	return e.Encode(dto)
}

// /////////////////////////////////////////////////////////////////////////////
// Create the public interface to collapse and simplify the DIDL Lite XML
// structs to a flat DIDLLite
// /////////////////////////////////////////////////////////////////////////////

// Create a new DIDL-Lite Container
func NewDidlLiteContainer(ID string, ParentID string, Restricted bool,
	Title string, Class string, Searchable bool) *DidlLiteContainer {

	return &DidlLiteContainer{
		ID:           ID,
		ParentID:     ParentID,
		Restricted:   Restricted,
		Title:        Title,
		Class:        Class,
		Searchable:   Searchable,
		Items:        []*DidlLiteItem{},
		Containers:   []*DidlLiteContainer{},
		Descriptions: []*DidlLiteDescriptor{},
		Resource:     nil,
	}
}

// Create a new DIDL-Lite Item
func NewDidlLiteItemXml(ID string, ParentID string, Restricted bool,
	Title string, Class string, RefID string) *DidlLiteItem {

	return &DidlLiteItem{
		ID:         ID,
		ParentID:   ParentID,
		Restricted: Restricted,
		Title:      Title,
		Class:      Class,
		RefID:      RefID,
	}
}

// Create a new DIDL-Lite Item
func NewDidlLite(Items []*DidlLiteItem, Containers []*DidlLiteContainer,
	Descriptions []*DidlLiteDescriptor) *DidlLite {

	if Items == nil {
		Items = []*DidlLiteItem{}
	}

	if Containers == nil {
		Containers = []*DidlLiteContainer{}
	}

	if Descriptions == nil {
		Descriptions = []*DidlLiteDescriptor{}
	}

	return &DidlLite{
		Items:        Items,
		Containers:   Containers,
		Descriptions: Descriptions,
	}
}
