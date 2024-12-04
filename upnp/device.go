package upnp

import (
	"encoding/xml"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// ///////////////////////////////////////////////
// UPnP Device Interface
// ///////////////////////////////////////////////
type UPnPDevice interface {
	GetDeviceType() string
	GetDeviceUSNs() []string
	IsDevice(string) bool
	GetServiceTypes() []string
	GetServiceUSNs() []string
	HasService(string) bool
}

// ///////////////////////////////////////////////
// UPnP XML description structures
// ///////////////////////////////////////////////
type Icon struct {
	Tag      xml.Name `xml:"icon"`
	Mimetype string   `xml:"mimetype"`
	Width    int      `xml:"width"`
	Height   int      `xml:"height"`
	URL      string   `xml:"url"`
}

type Service struct {
	Tag            xml.Name `xml:"service"`
	ServiceId      string   `xml:"serviceId"`
	ServiceType    string   `xml:"serviceType"`
	DescriptionURL string   `xml:"SCPDURL"`
	ControlURL     string   `xml:"controlURL"`
	EventSubURL    string   `xml:"eventSubURL"`
}

type Device struct {
	Tag             xml.Name  `xml:"device"`
	DeviceType      string    `xml:"deviceType"`
	FriendlyName    string    `xml:"friendlyName"`
	Manufacturer    string    `xml:"manufacturer"`
	ManufacturerURL string    `xml:"manufacturerURL"`
	ModelDesc       string    `xml:"modelDescription"`
	ModelName       string    `xml:"modelName"`
	ModelNumber     string    `xml:"modelNumber"`
	ModelURL        string    `xml:"modelURL"`
	SerialNumber    string    `xml:"serialNumber"`
	UDN             string    `xml:"UDN"`
	UPC             string    `xml:"UPC"`
	Icons           []Icon    `xml:"iconList>icon"`
	Services        []Service `xml:"serviceList>service"`
	Devices         []Device  `xml:"deviceList>device"`
	PresentationURL string    `xml:"presentationURL"`
	VersionMajor    int       `xml:"specVersion>major"`
	VersionMinor    int       `xml:"specVersion>minor"`
	UPnPServerDesc  string    `xml:"-"`
	Root            *Root     `xml:"-"`
	ParentDevice    *Device   `xml:"-"`
}

type Root struct {
	Tag               xml.Name     `xml:"root"`
	URLBase           string       `xml:"URLBase"`
	Device            Device       `xml:"device"`
	Host              *net.TCPAddr `xml:"-"`
	DeviceXMLLocation *url.URL     `xml:"-"`
}

// Create a new UPnP Device from the INI config and description XML file deviceFileName.
// It returns the intialized UPnP device and any errors encountered loading or parsing the device XML.
func NewDevice(config *Server, deviceFileName string) (*Root, error) {

	var root *Root = new(Root)

	// Read the UPnP XML description
	bytes, err := os.ReadFile(deviceFileName)
	if err != nil {
		slog.Error(fmt.Sprintf("unable to read device description file %s", err))
		return nil, err
	}

	// Replace strings in XML with their new values
	rep := strings.NewReplacer(
		"{host}", config.IP.String(),
		"{port}", strconv.Itoa(config.Port),
	)
	deviceXml := rep.Replace(string(bytes))
	bytes = []byte(deviceXml)

	// Parse XML
	err = xml.Unmarshal(bytes, root)
	if err != nil {
		slog.Error(fmt.Sprintf("unable to parse device description %s", err))
		return nil, err
	}

	// Set the default values
	tcp := &net.TCPAddr{IP: config.IP, Port: config.Port}
	root.Host = tcp

	loc, err := url.Parse(root.URLBase)
	if err != nil {
		return nil, err
	}
	loc.Path = filepath.Base(deviceFileName)
	root.DeviceXMLLocation = loc

	serverDesc := fmt.Sprintf("%s/%s UPnP/2.0 %s/%s",
		runtime.GOOS,
		runtime.Version(),
		root.Device.FriendlyName,
		strconv.Itoa(root.Device.VersionMajor)+"."+
			strconv.Itoa(root.Device.VersionMinor),
	)

	// Loop through embedded devices and set a pointer back to the root device
	// and its parent device
	root.Device.UPnPServerDesc = serverDesc
	root.Device.Root = root
	for _, v := range root.Device.Devices {
		v.Root = root
		v.ParentDevice = &root.Device

		serverDesc := fmt.Sprintf("%s/%s UPnP/2.0 %s/%s",
			runtime.GOOS,
			runtime.Version(),
			v.FriendlyName,
			strconv.Itoa(root.Device.VersionMajor)+"."+
				strconv.Itoa(root.Device.VersionMinor),
		)
		v.UPnPServerDesc = serverDesc
	}

	return root, nil
}

// ///////////////////////////////////////////////
// UPnPDevice interface implementation
// ///////////////////////////////////////////////
func (d *Device) GetDeviceType() string {
	return d.DeviceType
}

// USNs are the Unique Service Names and identifies a unique
// instance of a device or service.
// The key names of the returned map used in the Root, Embedded Device or
// Service discovery messages (ie the value of the NT header in notify messages).
// The value associated with the key is the USN with the prefix of the USN (the part
// that precedes the double colon '::') shall match the value of the device's UDN
// or the value from the ST header of M-SEARCH request.
func (d *Device) GetDeviceUSNs() map[string]string {

	nt := make(map[string]string, 0)

	// If this is the root/parent device (ie not an embedded device)
	if d.ParentDevice == nil {
		nt["upnp:rootdevice"] = "uuid:" + d.UDN + "::upnp:rootdevice"
	}

	nt["uuid:"+d.UDN] = "uuid:" + d.UDN
	nt[d.DeviceType] = "uuid:" + d.UDN + "::" + d.DeviceType

	return nt
}

// Given a string in NT (Notification Type) format determine if this device matches.
// This will take into account that the version of this device is greater than or equal
// to the version spcified in nt.  Returns the found device or nil if no
// device is found
func (d *Device) IsDevice(nt string) bool {

	var ntver int64
	var dver int64
	var err error

	nt = strings.ReplaceAll(nt, "\"", "")

	// Cut the device type and search string into its parts
	ntparts := strings.Split(nt, ":")
	ntname := ntparts[len(ntparts)-2]
	ntsver := ntparts[len(ntparts)-1]

	dparts := strings.Split(d.DeviceType, ":")
	dname := dparts[len(ntparts)-2]
	dsver := dparts[len(ntparts)-1]

	ntver, err = strconv.ParseInt(ntsver, 0, 8)
	if err != nil {
		return false
	}

	dver, err = strconv.ParseInt(dsver, 0, 8)
	if err != nil {
		return false
	}

	if dname == ntname && dver >= ntver {
		return true
	}

	return false
}

// Get the set of services supported by this device and return the list
// of USNs identifying those services
func (d *Device) GetServiceTypes() []string {
	serviceTypes := make([]string, 0, len(d.Services))
	for _, service := range d.Services {
		serviceTypes = append(serviceTypes, service.ServiceType)
	}
	return serviceTypes
}

// USNs are the Unique Service Names and identifies a unique
// instance of a device or service.
// The key names of the returned map used in the Root, Embedded Device or
// Service discovery messages (ie the value of the NT header in notify messages).
// The value associated with the key is the USN with the prefix of the USN (the part
// that precedes the double colon '::') shall match the value of the device's UDN
// or the value from the ST header of M-SEARCH request.
func (d *Device) GetServiceUSNs() map[string]string {

	nt := make(map[string]string)

	for _, v := range d.Services {
		nt[v.ServiceType] = "uuid:" + d.UDN + "::" + v.ServiceType
	}

	return nt
}

// Given a string in NT (Notification Type) format determine if a device's service
// matches.  This will take into account that the version of this device is
// greater than or equal to the version spcified in nt.  Returns the found
// service or nil if no device is found
func (d *Device) HasService(nt string) (s *Service, ok bool) {

	var ntver int64
	var sver int64
	var err error

	nt = strings.ReplaceAll(nt, "\"", "")

	// Cut the service type and search string into its parts
	ntparts := strings.Split(nt, ":")
	ntname := ntparts[len(ntparts)-2]
	ntsver := ntparts[len(ntparts)-1]

	for _, v := range d.Services {
		sparts := strings.Split(v.ServiceType, ":")
		sname := sparts[len(sparts)-2]
		ssver := sparts[len(sparts)-1]

		ntver, err = strconv.ParseInt(ntsver, 0, 8)
		if err != nil {
			return nil, false
		}

		sver, err = strconv.ParseInt(ssver, 0, 8)
		if err != nil {
			return nil, false
		}

		if sname == ntname && sver >= ntver {
			return &v, true
		}
	}

	return nil, false
}
