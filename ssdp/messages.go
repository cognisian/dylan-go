package ssdp

import (
	"bytes"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"text/template"
	"time"
)

const (
	ALIVE    = "ssdp:alive"
	BYEBYE   = "ssdp:byebye"
	UPDATE   = "ssdp:update"
	DISCOVER = "ssdp:discover"
)

const (
	NOTIFY   = "NOTIFY * HTTP/1.1"
	SEARCH   = "M-SEARCH * HTTP/1.1"
	RESPONSE = "HTTP/1.1 200 OK"
	NT_ROOT  = "upnp:rootdevice"
)

const (
	TEMPLATES = "{{define \"Alive\"}}" +
		"{{.RequestLine}}\r\n" +
		"HOST: {{.Host}}\r\n" +
		"CACHE-CONTROL: max-age={{.CacheControl}}\r\n" +
		"LOCATION: {{.Location.String}}\r\n" +
		"NT: {{.NT}}\r\n" +
		"NTS: {{.NTS}}\r\n" +
		"SERVER: {{.UserAgent}}\r\n" +
		"USN: {{.USN}}\r\n" +
		"\r\n" +
		"{{end}}" +

		"{{define \"Update\"}}" +
		"{{.RequestLine}}\r\n" +
		"HOST: {{.Host}}\r\n" +
		"LOCATION: {{.Location.String}}\r\n" +
		"NT: {{.NT}}\r\n" +
		"NTS: {{.NTS}}\r\n" +
		"USN: {{.USN}}\r\n" +
		"\r\n" +
		"{{end}}" +

		"{{define \"ByeBye\"}}" +
		"{{.RequestLine}}\r\n" +
		"HOST: {{.Host}}\r\n" +
		"NT: {{.NT}}\r\n" +
		"NTS: {{.NTS}}\r\n" +
		"USN: {{.USN}}\r\n" +
		"\r\n" +
		"{{end}}" +

		"{{define \"Response\"}}" +
		"{{.RequestLine}}\r\n" +
		"CACHE-CONTROL: max-age={{.CacheControl}}\r\n" +
		"DATE: {{.Date}}\r\n" +
		"EXT: {{.EXT}}\r\n" +
		"LOCATION: {{.Location.String}}\r\n" +
		"SERVER: {{.UserAgent}}\r\n" +
		"ST: {{.ST}}\r\n" +
		"USN: {{.USN}}\r\n" +
		"\r\n" +
		"{{end}}"
)

// SSDP Message types
type SSDPMessage interface {
	String() string
	Unmarshal(fields map[string]string)
}

type message struct {
	RequestLine string
}

type notify struct {
	message
	Host           string   `ssdp:"host"`
	NT             string   `ssdp:"nt"`
	NTS            string   `ssdp:"nts"`
	USN            string   `ssdp:"usn"`
	BootID         uint32   `ssdp:"bootid.upnp.org"`
	ConfigID       uint32   `ssdp:"configid.upnp.org"`
	SearchPort     uint32   `ssdp:"searchport.upnp.org"`
	SecureLocation *url.URL `ssdp:"securelocation.upnp.org"`
}

type Alive struct {
	notify
	Location     *url.URL `ssdp:"location"`
	UserAgent    string   `ssdp:"server"`
	CacheControl uint16   `ssdp:"cache-control"`
}

type ByeBye struct {
	notify
}

type Update struct {
	notify
	Location   *url.URL `ssdp:"location"`
	NextBootID uint32   `ssdp:"nextbootid.upnp.org"`
	SearchPort uint32   `ssdp:"searchport.upnp.org"`
}

type Search struct {
	message
	MAN            string `ssdp:"man"`
	MX             string `ssdp:"mx"`
	ST             string `ssdp:"st"`
	USN            string `ssdp:"usn"`
	UserAgent      string `ssdp:"user-agent"`
	CpFriendlyName string `ssdp:"cpfn.upnp.org"`
	CpUUID         string `ssdp:"cpfn.upnp.org"`
}

type SearchResponse struct {
	message
	Date           string   `ssdp:"date"`
	EXT            string   `ssdp:"ext"`
	ST             string   `ssdp:"st"`
	Location       *url.URL `ssdp:"location"`
	UserAgent      string   `ssdp:"server"`
	CacheControl   uint16   `ssdp:"cache-control"`
	BootID         uint32   `ssdp:"bootid.upnp.org"`
	ConfigID       uint32   `ssdp:"configid.upnp.org"`
	SearchPort     uint32   `ssdp:"searchport.upnp.org"`
	SecureLocation *url.URL `ssdp:"searchport.upnp.org"`
}

// Take a buffer containing the SSDP message and populate the
// appropriate SSDP message object ssdp
func Unmarshal(ssdp SSDPMessage, buf []byte) {

	in := string(buf)

	// Create the map to hold the message headers name as key and
	// associated values
	fields := make(map[string]string)

	// SSDP has \r\n as the line delimter
	// The first line will be one of NOTIFY/SEARCH/RESPONSE
	// Remove any lines that are empty
	orglines := strings.Split(in, "\r\n")
	lines := make([]string, 0)
	for i, v := range orglines {
		if orglines[i] != "" {
			lines = append(lines, v)
		}
	}

	fields["request"] = strings.Trim(lines[0], " ")

	// For each of the lines in the message split the message on ':' to get
	// the message header name and value and store in a map
	for _, line := range lines[1:] {
		line = strings.Trim(line, " ")
		fieldName, val, _ := strings.Cut(line, ":")
		fieldName = strings.Trim(fieldName, " ")
		val = strings.Trim(val, " ")

		fields[strings.ToLower(fieldName)] = val
	}

	// With the given message fields set its values
	ssdp.Unmarshal(fields)
}

// Create the set of ssdp:alive messages necessary to annouce the UPnP Device and its
// services.  The props is the set of properites to initialize the SSDP listener/writer,
// baseURL is the base URL the UPnP server will be listening on for requests,
// upnpServerDesc is the string to be in used in the Server key,
// deviceUUID is the device UUID string to use in the NT key,
// deviceUDNVer is the root unique device name and devices version in form of usn:ver
// of the device to use in the USN (unique service name) key,
// deviceServicesVer is the array of the device's services unique service names (USN) and versions
// in form of usn:ver.
// It will return the list of announce messages to that shouled be sent.
func NewAliveMessages(props ServerProps, baseURL string,
	upnpServerDesc string, deviceUUID string, deviceType string,
	deviceServicesVer []string) ([]*Alive, error) {

	// create array with min 4 slots for messages: 3 root, 1 service
	announce := make([]*Alive, 0, 4)

	// Get BootID
	if props.BootID == 0 {
		props.BootID = uint32(time.Now().Unix())
	}

	// Announce the root device has arrived
	// 3 announce messages are required for the root device
	rootDeviceUUID := "uuid:" + deviceUUID
	upnpURL, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}

	rootDeviceMsg1 := new(Alive)
	rootDeviceMsg1.notify = notify{
		message:  message{RequestLine: NOTIFY},
		Host:     props.Address.String(),
		NT:       NT_ROOT,
		NTS:      ALIVE,
		USN:      rootDeviceUUID + "::" + NT_ROOT,
		BootID:   props.BootID,
		ConfigID: 1,
	}
	rootDeviceMsg1.Location = upnpURL
	rootDeviceMsg1.UserAgent = upnpServerDesc
	rootDeviceMsg1.CacheControl = props.CacheTime

	announce = append(announce, rootDeviceMsg1)

	rootDeviceMsg2 := new(Alive)
	rootDeviceMsg2.notify = notify{
		message:  message{RequestLine: NOTIFY},
		Host:     props.Address.String(),
		NT:       rootDeviceUUID,
		NTS:      ALIVE,
		USN:      rootDeviceUUID,
		BootID:   props.BootID,
		ConfigID: 1,
	}
	rootDeviceMsg2.Location = upnpURL
	rootDeviceMsg2.UserAgent = upnpServerDesc
	rootDeviceMsg2.CacheControl = props.CacheTime

	announce = append(announce, rootDeviceMsg2)

	deviceTypeName := deviceType
	rootDeviceMsg3 := new(Alive)
	rootDeviceMsg3.notify = notify{
		message:  message{RequestLine: NOTIFY},
		Host:     props.Address.String(),
		NT:       deviceTypeName,
		NTS:      ALIVE,
		USN:      rootDeviceUUID + "::" + deviceTypeName,
		BootID:   props.BootID,
		ConfigID: 1,
	}
	rootDeviceMsg3.Location = upnpURL
	rootDeviceMsg3.UserAgent = upnpServerDesc
	rootDeviceMsg3.CacheControl = props.CacheTime

	announce = append(announce, rootDeviceMsg3)

	// TODO Announce each  embedded devices

	// Announce each service in each of the devices (ie root and embedded) is available
	for _, srvTypeVer := range deviceServicesVer {
		serviceName := "urn:schemas-upnp-org:service:" + srvTypeVer
		serviceTypeMsg := new(Alive)
		serviceTypeMsg.notify = notify{
			message:  message{RequestLine: NOTIFY},
			Host:     props.Address.String(),
			NT:       serviceName,
			NTS:      ALIVE,
			USN:      "uuid:" + deviceUUID + "::" + serviceName,
			BootID:   props.BootID,
			ConfigID: 1,
		}
		serviceTypeMsg.Location = upnpURL
		serviceTypeMsg.UserAgent = upnpServerDesc
		serviceTypeMsg.CacheControl = props.CacheTime

		announce = append(announce, serviceTypeMsg)
	}

	return announce, nil
}

// Create the ssdp:bybye messages necessary to annouce the UPnP Device is leaving.  There
// should be 1 byebye message per 1 alive message
// The props is the set of properites to initialize the SSDP listener/writ
func NewByeByeMessage(props ServerProps, deviceUUID string, deviceType string,
	deviceServicesVer []string) ([]*ByeBye, error) {

	// create array with min 4 slots for messages: 3 root, 1 service
	announce := make([]*ByeBye, 0, 4)

	// Announce the root device is leaving
	rootDeviceUUID := "uuid:" + deviceUUID + "::" + NT_ROOT
	rootDeviceMsg := new(ByeBye)
	rootDeviceMsg.notify = notify{
		message:  message{RequestLine: NOTIFY},
		Host:     props.Address.String(),
		NT:       NT_ROOT,
		NTS:      BYEBYE,
		USN:      rootDeviceUUID,
		BootID:   props.BootID,
		ConfigID: 1,
	}
	announce = append(announce, rootDeviceMsg)

	rootDeviceMsg2 := new(ByeBye)
	rootDeviceMsg2.notify = notify{
		message:  message{RequestLine: NOTIFY},
		Host:     props.Address.String(),
		NT:       rootDeviceUUID,
		NTS:      BYEBYE,
		USN:      rootDeviceUUID,
		BootID:   props.BootID,
		ConfigID: 1,
	}

	announce = append(announce, rootDeviceMsg2)

	deviceTypeName := deviceType
	rootDeviceMsg3 := new(ByeBye)
	rootDeviceMsg3.notify = notify{
		message:  message{RequestLine: NOTIFY},
		Host:     props.Address.String(),
		NT:       deviceTypeName,
		NTS:      BYEBYE,
		USN:      rootDeviceUUID + "::" + deviceTypeName,
		BootID:   props.BootID,
		ConfigID: 1,
	}

	announce = append(announce, rootDeviceMsg3)

	// TODO Announce each  embedded devices

	// Announce each service in each of the devices (ie root and embedded) is available
	for _, srvTypeVer := range deviceServicesVer {
		serviceName := "urn:schemas-upnp-org:service:" + srvTypeVer
		serviceTypeMsg := new(ByeBye)
		serviceTypeMsg.notify = notify{
			message:  message{RequestLine: NOTIFY},
			Host:     props.Address.String(),
			NT:       serviceName,
			NTS:      BYEBYE,
			USN:      "uuid:" + deviceUUID + "::" + serviceName,
			BootID:   props.BootID,
			ConfigID: 1,
		}

		announce = append(announce, serviceTypeMsg)
	}

	return announce, nil
}

// Create the ssdp:bybye messages necessary to annouce the UPnP Device is leaving
// The props is the set of properites to initialize the SSDP listener/writ
func NewUpdateMessage(props ServerProps, deviceUUID string, baseURL string) (*Update, error) {

	// Get BootID
	nextBootID := uint32(time.Now().Unix())

	// Announce the root device is updating
	rootDeviceUUID := "uuid:" + deviceUUID + "::" + NT_ROOT
	upnpURL, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}

	rootDeviceMsg := new(Update)
	rootDeviceMsg.notify = notify{
		message:  message{RequestLine: NOTIFY},
		Host:     props.Address.String(),
		NT:       NT_ROOT,
		NTS:      UPDATE,
		USN:      rootDeviceUUID,
		BootID:   props.BootID,
		ConfigID: 1,
	}
	rootDeviceMsg.Location = upnpURL
	rootDeviceMsg.NextBootID = nextBootID

	// Update SSDP server props for next boot ID
	props.BootID = nextBootID

	return rootDeviceMsg, nil
}

// Create the ssdp:bybye messages necessary to annouce the UPnP Device is leaving
// The props is the set of properites to initialize the SSDP listener/writ
func NewSearchMessage(props ServerProps, deviceUUID string, upnpServerDesc string) (*Search, error) {

	// Announce the root device is leaving
	rootDeviceMsg := new(Search)
	rootDeviceMsg.message = message{RequestLine: SEARCH}
	rootDeviceMsg.MAN = props.Address.String()
	rootDeviceMsg.MX = NT_ROOT
	rootDeviceMsg.ST = BYEBYE
	rootDeviceMsg.UserAgent = upnpServerDesc

	return rootDeviceMsg, nil
}

// Create the search response message to respond the request specified in search with the device
// desction XML URL baseUrl and the devices User Agent string upnpServerDesc.
func NewSearchResponseMessage(props ServerProps, search Search, baseURL string,
	upnpServerDesc string) (*SearchResponse, error) {

	upnpURL, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}

	// Announce the root device is leaving
	var responseMsg = new(SearchResponse)
	responseMsg.message = message{RequestLine: RESPONSE}
	responseMsg.Date = time.Now().Format(http.TimeFormat)
	responseMsg.EXT = ""
	responseMsg.ST = search.MX
	responseMsg.Location = upnpURL
	responseMsg.UserAgent = upnpServerDesc
	responseMsg.CacheControl = props.CacheTime

	return responseMsg, nil
}

// Implement the SSDPMessage Interface for ALIVE
func (msg *Alive) String() string {
	return generateMessage("Alive", msg)
}

func (msg *Alive) Unmarshal(fields map[string]string) {
	ssdpMsg := new(notify)
	ssdpMsg.RequestLine = fields["request"]

	msg.notify = *ssdpMsg
	setValues(msg, fields)
}

// Implement the AdvertiseMessage Interface for UPDATE
func (msg *Update) String() string {
	return generateMessage("Update", msg)
}

func (msg *Update) Unmarshal(fields map[string]string) {
	ssdpMsg := new(notify)
	ssdpMsg.RequestLine = fields["request"]

	msg.notify = *ssdpMsg
	setValues(msg, fields)
}

// Implement the AdvertiseMessage Interface for BYEBYE
func (msg *ByeBye) String() string {
	return generateMessage("ByeBye", msg)
}

func (msg *ByeBye) Unmarshal(fields map[string]string) {
	ssdpMsg := new(notify)
	ssdpMsg.RequestLine = fields["request"]

	msg.notify = *ssdpMsg
	setValues(msg, fields)
}

// Implement the AdvertiseMessage Interface for SEARCH
func (msg *Search) String() string {
	return generateMessage("Search", msg)
}

func (msg *Search) Unmarshal(fields map[string]string) {
	ssdpMsg := new(notify)
	ssdpMsg.RequestLine = fields["request"]

	setValues(msg, fields)
}

// Implement the SSDPMessage Interface for SEARCH
func (msg *SearchResponse) String() string {
	return generateMessage("Response", msg)
}

func (msg *SearchResponse) Unmarshal(fields map[string]string) {
	ssdpMsg := new(notify)
	ssdpMsg.RequestLine = fields["request"]

	setValues(msg, fields)
}

/////////////////////////////////////////////////
// Private functions
/////////////////////////////////////////////////

// Set the SSDP message d values from the parsed message data
func setValues(d any, data map[string]string) error {
	v := reflect.ValueOf(d)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	return setValue(v, data)
}

// Set the SSDP message field value from the parsed message provided
// in data where the keys are the tag names associated to values
func setValue(v reflect.Value, data map[string]string) error {

	for i := 0; i < v.NumField(); i++ {
		vf := v.Field(i)
		tf := v.Type().Field(i)
		// fmt.Printf("TYPE Name: %s Type: %s Tag: %s\n", tf.Name, tf.Type, tf.Tag)
		switch vf.Kind() {
		case reflect.Struct:
			setValue(vf, data)
		case reflect.String:
			tag := tf.Tag.Get("ssdp")
			if value, ok := data[tag]; ok {
				if vf.IsValid() && vf.CanSet() && vf.String() == "" {
					vf.SetString(value)
				}
			}
		case reflect.Pointer:
			tag := tf.Tag.Get("ssdp")
			if value, ok := data[tag]; ok {
				if meth, ok := tf.Type.MethodByName("Parse"); ok {
					// We found the method we are looking for
					in := make([]reflect.Value, meth.Type.NumIn())
					// Set the call params
					in[0] = vf                     // this is the pointer to struct we are setting
					in[1] = reflect.ValueOf(value) // this is the data that is being set
					// Get the result of func call
					res := meth.Func.Call(in)
					if vf.IsValid() && vf.CanSet() {
						vf.Set(res[0])
					}
				}
			}
		case reflect.Uint16, reflect.Uint32:
			tag := tf.Tag.Get("ssdp")
			// Check if the parsed data exists before setting struct value
			if val, ok := data[tag]; ok {
				if vf.IsValid() && vf.CanSet() && vf.CanUint() && vf.Uint() == 0 {
					bits := int(tf.Type.Size()) * 8
					value, err := strconv.ParseUint(val, 0, bits)
					if err == nil {
						vf.SetUint(value)
					}
				}
			}
		}
	}

	return nil
}

// Generate the SSDP message string from template named tmplName
// based on the contents of the msg
func generateMessage(tmplName string, msg SSDPMessage) string {
	tmpl, err := template.New(tmplName).Parse(TEMPLATES)
	if err != nil {
		return ""
	}

	buf := new(bytes.Buffer)
	err = tmpl.Execute(buf, msg)
	if err != nil {
		return ""
	}

	return buf.String()
}
