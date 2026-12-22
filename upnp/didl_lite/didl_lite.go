package didl_lite

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/nbio/xml"
)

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

// Helper function to take a struct and return the array of XML attributes
func toXMLAttr(src any) []xml.Attr {

	v := reflect.ValueOf(src)
	t := reflect.TypeOf(src)

	// Handle pointer types safely
	if t.Kind() == reflect.Ptr {
		v = v.Elem()
		t = v.Type()
	}

	attrs := make([]xml.Attr, 0, v.NumField())

	// Iterate over all struct fields
	for i := 0; i < v.NumField(); i++ {

		fieldInfo := t.Field(i)  // Get the metadata (name/tag/type etc)
		fieldValue := v.Field(i) // Actual value

		// Check if field can be export
		if fieldValue.CanInterface() {

			// Get returns "" if the tag is missing or empty
			xmlTags := fieldInfo.Tag.Get("xml")
			if xmlTags != "" {

				// Split the list of xml tags and check if field is marked as attr
				tags := strings.Split(xmlTags, ",")
				if slices.Contains(tags, "attr") && !slices.Contains(tags, "omitempty") {

					// Create the XML attribute
					attrName := tags[0]
					attrVal := xml.Attr{Name: xml.Name{Local: attrName}}
					attrVal.Value = fmt.Sprintf("%v", v.Field(i).Interface())

					// // Extract the xml tag's value
					// switch fieldValue.Kind() {
					// case reflect.String:
					// 	attrVal.Value = fieldValue.String()
					// case reflect.Bool:
					// 	attrVal.Value = "false"
					// 	if fieldValue.Bool() {
					// 		attrVal.Value = "true"
					// 	}
					// case reflect.Uint, reflect.Uint8, reflect.Uint16,
					// 	reflect.Uint32, reflect.Uint64:
					// 	attrVal.Value = strconv.FormatUint(fieldValue.Uint(), 10)
					// case reflect.Int, reflect.Int8, reflect.Int16,
					// 	reflect.Int32, reflect.Int64:
					// 	attrVal.Value = strconv.FormatInt(fieldValue.Int(), 10)
					// }

					// Add xml attribute
					attrs = append(attrs, attrVal)
				}
			}
		}
	}

	return attrs
}

// Extract the XML tags from a type and return the xml tag name, attributes and error
func getXmlTags(a any) (string, []string) {

	var tagName string
	tagAttrs := make([]string, 0, 3)

	v := reflect.ValueOf(a)
	t := reflect.TypeOf(a)

	// Handle pointer types safely
	if t.Kind() == reflect.Ptr {
		v = v.Elem()
		t = v.Type()
	}

	// Iterate over all struct fields
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// Extract the raw "xml" struct tag
		xmlTag := field.Tag.Get("xml")
		if xmlTag == "" || xmlTag == "-" {
			continue
		}

		parts := strings.Split(xmlTag, ",")
		tagName = parts[0]
		tagAttrs = parts[1:]

	}

	return tagName, tagAttrs
}

///////////////////////////////////////////////////////////
// DIDL-Lite types used by DIDL-Lite objects
// These are defined in the DC XSD, AV XSD, UPNP XSD etc.
// We prefix and use lower cas xml to name to keep the XML
// details/implementation private
///////////////////////////////////////////////////////////

// Subset of Dublin Core (DCNS) elements used by DIDL-Lite
type DublinElements struct {
	Contributor string `xml:"dc:contributor,omitempty"`
	Creator     string `xml:"dc:creator,omitempty"`
	Date        string `xml:"dc:date,omitempty"`
	Description string `xml:"dc:description,omitempty"`
	Language    string `xml:"dc:language,omitempty"`
	Publisher   string `xml:"dc:publisher,omitempty"`
	Relation    string `xml:"dc:relation,omitempty"`
	Rights      string `xml:"dc:rights,omitempty"`
}

///////////////////////////////////////////////////////////
// DIDL-Lite XML
///////////////////////////////////////////////////////////

// These are the set of required and optional attributes and child tags for
// high level DIDL container/item objects
type Attributes struct {
	ID            string `xml:"id,attr"`
	ParentID      string `xml:"parentID,attr"`
	Restricted    bool   `xml:"restricted,attr"`
	NeverPlayable bool   `xml:"neverPlayable,attr,omitempty"`
}

// DIDL-Lite Descriptor
// A'desc' element identifies a descriptor.
// A descriptor is intended to contain a block of metadata.
// The bio of a music artist is an example use of 'desc'.
// A 'desc' element may possess child elements from any namespace except the
// DIDL-Lite namespace.
// A value for 'id' is required.
// THis is the DTO struct used to define the XML structure
type DidlLiteDescriptor struct {
	XMLName   xml.Name `xml:"desc"`
	ID        string   `xml:"id,attr"`
	Namespace string   `xml:"namespace,attr"`
	Type      string   `xml:"type,attr,omitempty"`
	Data      string   `xml:",chardata"`
}

// DIDL-Lite Item
// An item most often represents a single piece of AV data, such as a CD track,
// a movie or an audio file. Items may be playable, meaning they have
// information that can be played on a rendering device.
//
// In all cases, the first element in each DidlLiteItem child element sequence is
// required to be "dc:title".
// The 'upnp:class' element must also appear under item.
// Each item is additionally required to specify a value for the 'id' attribute.
// If the item is actually a reference to another item, a value for 'refID' is specified.
// Each item is also required to specify a value for the 'parentID' attribute and
// the 'restricted' attribute (true, false, 1, 0).
// When restricted="true", the ability to change or delete the item is restricted.
//
// This is the DTO struct used to define the XML structure
type DidlLiteItem struct {
	XMLName    xml.Name `xml:"item"`
	Attributes          // Common DIDLLite attributes ID,parentID etc
	Title      string   `xml:"dc:title"`   // must be first child element of a container
	Class      string   `xml:"upnp:class"` // must follow Title element
	DublinElements
	UpnpElements
	RefID      string              `xml:"refID,attr"`
	Resource   *UpnpResource       `xml:"res,omitempty"`
	Descriptor *DidlLiteDescriptor `xml:"desc,omitempty"`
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
// When restricted="true", the ability to change or delete the DidlLiteContainer is restricted.
type DidlLiteContainer struct {
	XMLName    xml.Name `xml:"container"`
	Attributes          // Common DIDLLite attributes ID,parentID etc
	Title      string   `xml:"dc:title"`   // must be first child element of a container
	Class      string   `xml:"upnp:class"` // must follow Title element
	DublinElements
	UpnpElements
	Searchable   bool                 `xml:"searchable,attr"`
	ChildCount   uint32               `xml:"childCount,attr"`
	Items        []DidlLiteItem       `xml:"item,omitempty"`
	Containers   []DidlLiteContainer  `xml:"container,omitempty"`
	Descriptions []DidlLiteDescriptor `xml:"desc,omitempty"`
	Resource     *UpnpResource        `xml:"res,omitempty"`
}

// /////////////////////////////////////////////////////////////////////////////
// DIDL Lite Structure
// Root DIDL-Lite XML object
// Unmarshalling this structure will work but Marshaling this structure
// will not add the correct xmlns prefix to the attributes so need to
// implement a custom Marshaler
type DidlLite struct {
	XMLName      xml.Name             `xml:"DIDL-Lite"`
	Items        []DidlLiteItem       `xml:"item,omitempty"`
	Containers   []DidlLiteContainer  `xml:"container,omitempty"`
	Descriptions []DidlLiteDescriptor `xml:"desc,omitempty"`
}

func (dl DidlLite) MarshalXML(e *xml.Encoder, start xml.StartElement) error {

	// Alias the struct so we avoid infinite recursion
	type alias DidlLite

	// Set the DIDL-Lite root tag
	start.Name.Local = "DIDL-Lite"

	// Set the XML Namespace attributes
	didlNs := xml.Attr{
		Name:  xml.Name{Local: "xmlns"},
		Value: DIDL_NS,
	}
	dublinCoreNs := xml.Attr{
		Name:  xml.Name{Local: "xmlns:dc"},
		Value: DC_NS,
	}
	upnpNs := xml.Attr{
		Name:  xml.Name{Local: "xmlns:upnp"},
		Value: UPNP_NS,
	}
	dlnaNs := xml.Attr{
		Name:  xml.Name{Local: "xmlns:dlna"},
		Value: DLNA_NS,
	}
	xsdNs := xml.Attr{
		Name:  xml.Name{Local: "xmlns:xsi"},
		Value: XSI_NS,
	}
	xmlLocNs := xml.Attr{
		Name:  xml.Name{Local: "xsi:schemaLocation"},
		Value: SCHEMA_LOC,
	}

	start.Attr = append(start.Attr, didlNs, dublinCoreNs, upnpNs, dlnaNs, xsdNs, xmlLocNs)
	return e.EncodeElement(alias(dl), start)
}

// /////////////////////////////////////////////////////////////////////////////
// Create the public interface to collapse and simplify the DIDL Lite XML
// structs to a flat DIDLLite
// /////////////////////////////////////////////////////////////////////////////

// Create a new DIDL-Lite Container
func NewDidlLiteContainer(ID string, ParentID string, Restricted bool,
	Title string, Class string, Searchable bool) DidlLiteContainer {

	return DidlLiteContainer{
		Attributes: Attributes{
			ID:         ID,
			ParentID:   ParentID,
			Restricted: Restricted,
		},
		Title:        Title,
		Class:        Class,
		Searchable:   Searchable,
		Items:        []DidlLiteItem{},
		Containers:   []DidlLiteContainer{},
		Descriptions: []DidlLiteDescriptor{},
		Resource:     nil,
	}
}

// Create a new DIDL-Lite Item
func NewDidlLiteItemXml(ID string, ParentID string, Restricted bool,
	Title string, Class string, RefID string) DidlLiteItem {

	return DidlLiteItem{
		Attributes: Attributes{
			ID:         ID,
			ParentID:   ParentID,
			Restricted: Restricted,
		},
		Title: Title,
		Class: Class,
		RefID: RefID,
	}
}

// Create a new DIDL-Lite Item
func NewDidlLite(Items []DidlLiteItem, Containers []DidlLiteContainer,
	Descriptions []DidlLiteDescriptor) DidlLite {

	return DidlLite{
		Items:        Items,
		Containers:   Containers,
		Descriptions: Descriptions,
	}
}
