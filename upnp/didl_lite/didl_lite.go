package didl_lite

import (
	"encoding/xml"
	"strings"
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
///////////////////////////////////////////////////////////

// Subset of Dublin Core (DCNS) elements used by DIDL-Lite
type DublinElements struct {
	Contributor string `xml:"dc contributor,omitempty"`
	Creator     string `xml:"dc creator,omitempty"`
	Date        string `xml:"dc date,omitempty"`
	Description string `xml:"dc description,omitempty"`
	Language    string `xml:"dc language,omitempty"`
	Publisher   string `xml:"dc publisher,omitempty"`
	Relation    string `xml:"dc relation,omitempty"`
	Rights      string `xml:"dc rights,omitempty"`
}

// This a type used to set the child element of the DIDL root tag
// The DIDL-Lite specification list these as an unbounded choice.
type DeclarationType struct {
	Items        []*Item       `xml:"item,omitempty"`
	Containers   []*Container  `xml:"container,omitempty"`
	Descriptions []*Descriptor `xml:"desc,omitempty"`
}

type DeclarationTypeNode interface {
	AddItem(Item Item)
	GetItems() []Item
	AddContainer(Container Container)
	GetContainers() []Container
	AddDescription(Desc Descriptor)
	GetDescriptions() []Descriptor
}

func (Node *DeclarationType) AddItem(Item *Item) {
	Node.Items = append(Node.Items, Item)
}

func (Node *DeclarationType) GetItems() []*Item {
	return Node.Items
}

func (Node *DeclarationType) AddContainer(Container *Container) {
	Node.Containers = append(Node.Containers, Container)
}

func (Node *DeclarationType) GetContainers() []*Container {
	return Node.Containers
}

func (Node *DeclarationType) AddDescription(Desc *Descriptor) {
	Node.Descriptions = append(Node.Descriptions, Desc)
}

func (Node *DeclarationType) GetDescriptions() []*Descriptor {
	return Node.Descriptions
}

///////////////////////////////////////////////////////////
// DIDL-Lite XML
///////////////////////////////////////////////////////////

// Create type to process booleans (true/false, 1/0)
type BoolInt bool

// MarshalText converts the boolean to "1" or "0"
func (b BoolInt) MarshalText() ([]byte, error) {
	if b {
		return []byte("1"), nil
	}
	return []byte("0"), nil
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

// Root DIDL-Lite XML object
type Root struct {
	XMLName  xml.Name `xml:"DIDL-Lite"`
	DidlNS   string   `xml:"xmlns,attr"`
	DcNS     string   `xml:"xmlns:dc,attr"`
	UpnpNS   string   `xml:"xmlns:upnp,attr"`
	DlnaNS   string   `xml:"xmlns:dlna,attr"`
	SchemaNS string   `xml:"xmlns:xsi,attr"`
	Xloc     string   `xml:"xsi:schemaLocation,attr"`
	DeclarationType
}

// These are the set of required and optional attributes and child tags for
// high level DIDL container/item objects
type Object struct {
	ID            string  `xml:"id,attr"`
	ParentID      string  `xml:"parentID,attr"`
	Restricted    BoolInt `xml:"restricted,attr"`
	NeverPlayable BoolInt `xml:"neverPlayable,attr,omitempty"`
	Title         string  `xml:"dc:title"`   // must be first child element of a container
	Class         string  `xml:"upnp:class"` // must follow Title element
}

// DIDL-Lite Item
// An item most often represents a single piece of AV data, such as a CD track,
// a movie or an audio file. Items may be playable, meaning they have
// information that can be played on a rendering device.
//
// In all cases, the first element in each Item child element sequence is
// required to be "dc:title".
// The 'upnp:class' element must also appear under item.
// Each item is additionally required to specify a value for the 'id' attribute.
// If the item is actually a reference to another item, a value for 'refID' is specified.
// Each item is also required to specify a value for the 'parentID' attribute and
// the 'restricted' attribute (true, false, 1, 0).
// When restricted="true", the ability to change or delete the item is restricted.
type Item struct {
	XMLName xml.Name `xml:"item"`
	Object
	DublinElements
	UpnpCommonElements
	RefID      string        `xml:"refID,attr"`
	Resource   *UpnpResource `xml:"res,omitempty"`
	Descriptor *Descriptor   `xml:"desc,omitempty"`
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
// When restricted="true", the ability to change or delete the Container is restricted.
type Container struct {
	XMLName xml.Name `xml:"container"`
	Object
	UpnpCommonElements
	DublinElements
	Searchable BoolInt `xml:"searchable,attr"`
	ChildCount uint32  `xml:"childCount,attr"`
	DeclarationType
	Resource *UpnpResource `xml:"res,omitempty"`
}

// A'desc' element identifies a descriptor.
// A descriptor is intended to contain a block of metadata.
// The bio of a music artist is an example use of 'desc'.
// A 'desc' element may possess child elements from any namespace except the
// DIDL-Lite namespace.
// A value for 'id' is required.
type Descriptor struct {
	XMLName   xml.Name `xml:"desc"`
	ID        string   `xml:"id,attr"`
	Namespace string   `xml:"namespace,attr"`
	Type      string   `xml:"type,attr,omitempty"`
	Data      string   `xml:",chardata"`
}

// Create a new DIDL Container
func NewDidlContainer(ID string, ParentID string, Restricted BoolInt,
	Title string, Class string, Searchable BoolInt) *Container {

	return &Container{
		Object: Object{
			ID:         ID,
			ParentID:   ParentID,
			Restricted: Restricted,
			Title:      Title,
			Class:      Class,
		},
		Searchable: Searchable,
	}
}

// Create a new DIDL Item
func NewDidlItem(ID string, ParentID string, Restricted BoolInt,
	Title string, Class string, RefID string) *Item {

	return &Item{
		Object: Object{
			ID:         ID,
			ParentID:   ParentID,
			Restricted: Restricted,
			Title:      Title,
			Class:      Class,
		},
		RefID: RefID,
	}
}

func CreateNewDidlDoc(Items []*Item, Containers []*Container, Descs []*Descriptor) *Root {
	return &Root{
		DidlNS:   DIDL_NS,
		DcNS:     DC_NS,
		UpnpNS:   UPNP_NS,
		DlnaNS:   DLNA_NS,
		SchemaNS: XSI_NS,
		Xloc:     SCHEMA_LOC,
		DeclarationType: DeclarationType{
			Items:        Items,
			Containers:   Containers,
			Descriptions: Descs,
		},
	}
}
