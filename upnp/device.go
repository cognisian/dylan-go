package upnp

import (
	"encoding/xml"
	"fmt"
	"log/slog"
	"net"
	"os"
	"runtime"
	"strconv"
	"strings"
)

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

type Icons struct {
	Tag      xml.Name `xml:"iconList"`
	IconList []Icon   `xml:"icon"`
}

type Service struct {
	Tag            xml.Name `xml:"service"`
	ServiceId      string   `xml:"serviceId"`
	ServiceType    string   `xml:"serviceType"`
	DescriptionURL string   `xml:"SCPDURL"`
	ControlURL     string   `xml:"controlURL"`
	EventSubURL    string   `xml:"eventSubURL"`
}

type Services struct {
	Tag         xml.Name  `xml:"serviceList"`
	ServiceList []Service `xml:"service"`
}

type embeddedDevice struct {
	Tag xml.Name `xml:"embedDevice"`
}

type Device struct {
	Tag               xml.Name         `xml:"device"`
	DeviceType        string           `xml:"deviceType"`
	FriendlyName      string           `xml:"friendlyName"`
	Manufacturer      string           `xml:"manufacturer"`
	ManufacturerURL   string           `xml:"manufacturerURL"`
	ModelDesc         string           `xml:"modelDescription"`
	ModelName         string           `xml:"modelName"`
	ModelNumber       string           `xml:"modelNumber"`
	ModelURL          string           `xml:"modelURL"`
	SerialNumber      string           `xml:"serialNumber"`
	UDN               string           `xml:"UDN"`
	UPC               string           `xml:"UPC"`
	Icons             Icons            `xml:"iconList"`
	Services          Services         `xml:"serviceList"`
	Devices           []embeddedDevice `xml:"deviceList"`
	PresentationURL   string           `xml:"presentationURL"`
	Version           string           `default:"1.0"`
	Host              net.TCPAddr
	DeviceXMLLocation string
	UPnPServerDesc    string
}

type RootDevice struct {
	Tag     xml.Name `xml:"root"`
	URLBase string   `xml:"URLBase"`
	Device  Device   `xml:"device"`
}

// Create a new UPnP Device from the INI config and description XML file deviceFileName.
// It returns the intialized UPnP device and any errors encountered loading or parsing the device XML.
func NewDevice(config *Server, deviceFileName string) (*RootDevice, error) {

	var root *RootDevice = new(RootDevice)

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
	root.Device.Version = "1.0"
	tcp := net.TCPAddr{IP: config.IP, Port: config.Port}
	root.Device.Host = tcp
	root.Device.DeviceXMLLocation = deviceFileName
	osver := runtime.GOOS + "/" + runtime.Version()
	root.Device.UPnPServerDesc = fmt.Sprintf("%s UPnP/2.0 %s/%s",
		osver,
		root.Device.FriendlyName,
		root.Device.Version,
	)

	return root, nil
}
