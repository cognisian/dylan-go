package ssdp

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"main/upnp"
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
		"{{end}}\n" +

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
		"{{end}}\n" +

		"{{define \"Search\"}}" +
		"{{.RequestLine}}\r\n" +
		"HOST: {{.Host}}\r\n" +
		"MAN: {{.MAN}}\r\n" +
		"MX: {{.MX}}\r\n" +
		"ST: {{.ST}}\r\n" +
		"USER-AGENT: {{.UserAgent}}\r\n" +
		"\r\n" +
		"{{end}}\n" +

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
		"{{end}}\n"
)

// SSDP Message types
type SSDPMessage interface {
	String() string
	MessageType() string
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
	Host           string `ssdp:"host"`
	MAN            string `ssdp:"man"`
	MX             string `ssdp:"mx"`
	ST             string `ssdp:"st"`
	UserAgent      string `ssdp:"user-agent"`
	CpFriendlyName string `ssdp:"cpfn.upnp.org"`
	CpUUID         string `ssdp:"cpfn.upnp.org"`
}

type SearchResponse struct {
	message
	Date           string   `ssdp:"date"`
	EXT            string   `ssdp:"ext"`
	ST             string   `ssdp:"st"`
	USN            string   `ssdp:"usn"`
	Location       *url.URL `ssdp:"location"`
	UserAgent      string   `ssdp:"server"`
	CacheControl   uint16   `ssdp:"cache-control"`
	BootID         uint32   `ssdp:"bootid.upnp.org"`
	ConfigID       uint32   `ssdp:"configid.upnp.org"`
	SearchPort     uint32   `ssdp:"searchport.upnp.org"`
	SecureLocation *url.URL `ssdp:"searchport.upnp.org"`
}

// Parse a string SSDP message into a map
func Parse(buf []byte) map[string]string {

	// Create the map to hold the message headers name as key and
	// associated values
	fields := make(map[string]string)
	in := string(buf)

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
		fieldName = strings.ToLower(fieldName)

		val = strings.Trim(val, " ")
		val = strings.ReplaceAll(val, "\"", "")
		if fieldName == "cache-control" {
			_, val, _ = strings.Cut(line, "=")
		}

		fields[fieldName] = val
	}

	return fields
}

// Take a buffer containing the SSDP message and retuns the message type, the populated msg
// or the err if any
func Unmarshal(fields map[string]string) (msg SSDPMessage, err error) {

	// With the given message create it and set its values
	if action, ok := fields["nts"]; ok {
		switch action {
		case ALIVE:
			msg = new(Alive)
		case UPDATE:
			msg = new(Update)
		case BYEBYE:
			msg = new(ByeBye)
		default:
			return nil, errors.New("unrecognized SSDP notification type " + action)
		}
	} else if action, ok := fields["man"]; ok {
		switch action {
		case DISCOVER:
			msg = new(Search)
		default:
			return nil, errors.New("unrecognized SSDP notification type " + action)
		}
	} else {
		msg = new(SearchResponse)
	}

	msg.Unmarshal(fields)
	return msg, nil
}

// Create the set of ssdp:alive messages necessary to annouce the UPnP Device and
// its services.  The props is the set of properites to initialize the SSDP
// listener/writer, and the root UPnP device. It will return the list of announce
// messages to that shouled be sent.
func NewAliveMessages(props ServerProps, root upnp.Root) ([]Alive, error) {

	// create array with min 4 slots for messages: 3 root, 1 service
	announce := make([]Alive, 0, 4)

	// Get BootID
	if props.BootID == 0 {
		props.BootID = uint32(time.Now().Unix())
	}

	upnpURL, err := url.Parse(root.URLBase)
	if err != nil {
		return nil, err
	}

	// Announce the root device has arrived
	// 3 announce messages are required for the root device
	var rootDeviceMsg Alive
	for nt, usn := range root.Device.GetDeviceUSNs() {
		rootDeviceMsg = *new(Alive)
		rootDeviceMsg.notify = notify{
			message:  message{RequestLine: NOTIFY},
			Host:     props.Address.String(),
			NT:       nt,
			NTS:      ALIVE,
			USN:      usn,
			BootID:   props.BootID,
			ConfigID: 1,
		}
		rootDeviceMsg.Location = upnpURL
		rootDeviceMsg.UserAgent = root.Device.UPnPServerDesc
		rootDeviceMsg.CacheControl = props.CacheTime

		announce = append(announce, rootDeviceMsg)
	}

	// TODO Announce each  embedded devices

	// Announce each service in each of the devices (ie root and embedded) is available
	for nt, usn := range root.Device.GetServiceUSNs() {
		rootDeviceMsg = *new(Alive)
		rootDeviceMsg.notify = notify{
			message:  message{RequestLine: NOTIFY},
			Host:     props.Address.String(),
			NT:       nt,
			NTS:      ALIVE,
			USN:      usn,
			BootID:   props.BootID,
			ConfigID: 1,
		}
		rootDeviceMsg.Location = upnpURL
		rootDeviceMsg.UserAgent = root.Device.UPnPServerDesc
		rootDeviceMsg.CacheControl = props.CacheTime

		announce = append(announce, rootDeviceMsg)
	}

	return announce, nil
}

// Create the ssdp:bybye messages necessary to annouce the UPnP Device is leaving.  There
// should be 1 byebye message per 1 alive message
// The props is the set of properites to initialize the SSDP listener/writ
func NewByeByeMessage(props ServerProps, root upnp.Root) ([]ByeBye, error) {

	// create array with min 4 slots for messages: 3 root, 1 service
	announce := make([]ByeBye, 0, 4)

	// Announce the root device is leaving
	var rootDeviceMsg ByeBye
	for nt, usn := range root.Device.GetDeviceUSNs() {
		rootDeviceMsg = *new(ByeBye)
		rootDeviceMsg.notify = notify{
			message:  message{RequestLine: NOTIFY},
			Host:     props.Address.String(),
			NT:       nt,
			NTS:      BYEBYE,
			USN:      usn,
			BootID:   props.BootID,
			ConfigID: 1,
		}
		announce = append(announce, rootDeviceMsg)
	}

	// TODO Announce each  embedded devices

	// Announce each service in each of the devices (ie root and embedded) is available
	for nt, usn := range root.Device.GetServiceUSNs() {
		rootDeviceMsg = *new(ByeBye)
		rootDeviceMsg.notify = notify{
			message:  message{RequestLine: NOTIFY},
			Host:     props.Address.String(),
			NT:       nt,
			NTS:      BYEBYE,
			USN:      usn,
			BootID:   props.BootID,
			ConfigID: 1,
		}

		announce = append(announce, rootDeviceMsg)
	}

	return announce, nil
}

// Create the ssdp:bybye messages necessary to annouce the UPnP Device is leaving
// The props is the set of properites to initialize the SSDP listener/writ
func NewUpdateMessage(props ServerProps, root upnp.Root) ([]Update, error) {

	announce := make([]Update, 0, 4)

	// Get BootID
	nextBootID := uint32(time.Now().Unix())

	// Set the values
	upnpURL, err := url.Parse(root.URLBase)
	if err != nil {
		return nil, err
	}

	usns := root.Device.GetDeviceUSNs()
	usn := usns["upnp:rootdevice"]

	// Announce the root device is updating
	rootDeviceMsg := *new(Update)
	rootDeviceMsg.notify = notify{
		message:  message{RequestLine: NOTIFY},
		Host:     props.Address.String(),
		NT:       "upnp:rootdevice",
		NTS:      UPDATE,
		USN:      usn,
		BootID:   props.BootID,
		ConfigID: 1,
	}
	rootDeviceMsg.Location = upnpURL
	rootDeviceMsg.NextBootID = nextBootID

	announce = append(announce, rootDeviceMsg)

	// Update SSDP server props for next boot ID
	props.BootID = nextBootID

	return announce, nil
}

// Create the ssdp:discover message used by control point to find a networked device
func NewSearchMessage(props ServerProps, st string, userAgent string,
	CpName string, CpUUID string) (Search, error) {

	// Announce the root device is leaving
	rootDeviceMsg := *new(Search)
	rootDeviceMsg.message = message{RequestLine: SEARCH}
	rootDeviceMsg.Host = props.Address.String()
	rootDeviceMsg.MAN = quote(DISCOVER)
	rootDeviceMsg.MX = "upnp:rootdevice"
	rootDeviceMsg.ST = st
	rootDeviceMsg.UserAgent = userAgent
	if CpName != "" {
		rootDeviceMsg.CpFriendlyName = CpName
	}
	if CpUUID != "" {
		rootDeviceMsg.CpUUID = CpUUID
	}

	return rootDeviceMsg, nil
}

// Create the search response message to respond to the search request by finding
// the device/service which is being searched for.  Returns err if the search target
// cannot be found
func NewSearchResponseMessage(props ServerProps, search *Search, root upnp.Root) (SearchResponse, error) {

	var usn string
	var agent string

	// Find what is being searched for
	// TODO find USN/UserAgent from embedded devices
	if ok := root.Device.IsDevice(search.ST); ok {
		usn = root.Device.GetDeviceUSNs()[search.ST]
		agent = root.Device.UPnPServerDesc
	} else if serv, ok := root.Device.HasService(search.ST); ok {
		usn = serv.ServiceType
		agent = root.Device.UPnPServerDesc
	} else {
		err := fmt.Sprintf("unable to locate search target %s", search.ST)
		return SearchResponse{}, errors.New(err)
	}

	// Respond to search request
	responseMsg := SearchResponse{
		message:      message{RequestLine: RESPONSE},
		Date:         time.Now().Format(http.TimeFormat),
		EXT:          "",
		ST:           search.ST,
		USN:          usn,
		Location:     root.DeviceXMLLocation,
		UserAgent:    agent,
		CacheControl: props.CacheTime,
	}

	return responseMsg, nil
}

// Implement the SSDPMessage Interface for ALIVE
func (msg *Alive) String() string {
	return generateMessage("Alive", msg)
}

func (msg *Alive) MessageType() string {
	return msg.NTS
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

func (msg *Update) MessageType() string {
	return msg.NTS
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

func (msg *ByeBye) MessageType() string {
	return msg.NTS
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

func (msg *Search) MessageType() string {
	return msg.MAN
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

func (msg *SearchResponse) MessageType() string {
	return ""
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
					value = strings.ReplaceAll(value, "\"", "")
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
		slog.Error("Unable to generate SSDP message template",
			slog.Any("error", err))
		return ""
	}

	buf := new(bytes.Buffer)
	err = tmpl.Execute(buf, msg)
	if err != nil {
		slog.Error("Unable to generate SSDP message string",
			slog.Any("error", err))
		return ""
	}

	return buf.String()
}

func quote(m string) string {
	return "\"" + m + "\""
}
