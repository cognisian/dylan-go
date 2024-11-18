package ssdp

import (
	"main/upnp"
	"net"
	"net/url"
	"path/filepath"
	"testing"
)

type testContext struct {
	cfg   *upnp.Server
	dev   *upnp.RootDevice
	props *ServerProps
}

// Setup the UPnP Device before each test
func (c *testContext) beforeEach() {
	// Setup code for context goes here
	cfg, err := upnp.LoadConfig(filepath.Join("testdata", "dylan.ini"))
	if err == nil {
		c.cfg = cfg
	}

	// Load the Device XML
	d, err := upnp.NewDevice(cfg, filepath.Join("testdata", "dylan_desc.xml"))
	if err == nil {
		c.dev = d
	}

	props := new(ServerProps)
	props.Address = net.UDPAddr{IP: net.ParseIP(MADDR), Port: MPORT, Zone: ""}
	props.CacheTime = CACHE_TIME
	props.Ttl = MULTICAST_TTL
	c.props = props
}

// Teardown the UPnP Device before each test
func (c *testContext) afterEach() {
	// Teardown code for context goes here
}

// Wrapper function to call the setup/teardown before/after the test function
// using the a test context c to store the created device
func testCase(test func(t *testing.T, c *testContext)) func(*testing.T) {
	return func(t *testing.T) {
		context := &testContext{}
		context.beforeEach()
		defer context.afterEach()
		test(t, context)
	}
}

func TestAliveMessages(t *testing.T) {

	t.Run("Test Alive messages",
		testCase(func(t *testing.T, c *testContext) {

			// Set up device properties
			serviceTypes := make([]string, 0, len(c.dev.Device.Services.ServiceList))
			for _, service := range c.dev.Device.Services.ServiceList {
				serviceTypes = append(serviceTypes, service.ServiceType)
			}

			// Create the ALIVE messages
			msgs, err := NewAliveMessages(*c.props, c.dev.URLBase,
				c.dev.Device.UPnPServerDesc, c.dev.Device.UDN,
				c.dev.Device.DeviceType, serviceTypes)
			if err != nil {
				t.Error("Unable to create new alive messages")
			}

			//Test we got what w wanted
			for _, msg := range msgs {
				t.Logf("\n%s\n", msg.String())
			}
			want := 5
			got := len(msgs)
			if want != got {
				t.Errorf("Did not generate correct alive messages. wanted: %d, got %d",
					want, got)
			}
		}),
	)
}

func TestByeByeMessages(t *testing.T) {

	t.Run("Test ByeBye messages",
		testCase(func(t *testing.T, c *testContext) {

			// Fixtures
			// Set up device properties
			serviceTypes := make([]string, 0, len(c.dev.Device.Services.ServiceList))
			for _, service := range c.dev.Device.Services.ServiceList {
				serviceTypes = append(serviceTypes, service.ServiceType)
			}

			// Create the BYEBYE messages
			msgs, err := NewByeByeMessage(*c.props, c.dev.Device.UDN,
				c.dev.Device.DeviceType, serviceTypes)
			if err != nil {
				t.Error("Unable to create new byebye message")
			}

			//Test
			want := 5
			got := len(msgs)
			if want != got {
				t.Errorf("Did not generate correct byebye messages. wanted: %d, got %d",
					want, got)
			}

			// Test
			wantedNTS := "ssdp:byebye"
			for _, got := range msgs {
				t.Logf("%s\n", got.String())
				if got.NTS != wantedNTS {
					t.Errorf("Did not generate correct byebye message. wanted: %s, got %s",
						wantedNTS, got.NTS)
				}
			}
		}),
	)
}

func TestByeByeMessageUnmarshal(t *testing.T) {

	t.Run("Test Unmarshal ByeBye messages",
		testCase(func(t *testing.T, c *testContext) {

			// Fixture
			want := ByeBye{
				notify: notify{
					message: message{RequestLine: NOTIFY},
					Host:    "0.0.0.0:1900",
					NT:      c.dev.Device.DeviceType,
					NTS:     BYEBYE,
					USN:     "uuid:" + c.dev.Device.UDN,
				},
			}

			// Test
			got := new(ByeBye)
			Unmarshal(got, []byte(want.String()))

			t.Logf("%s\n", got.String())
			if got.RequestLine != want.RequestLine {
				t.Errorf("Did not generate correct byebye message Request. wanted: %s, got %s",
					want.RequestLine, got.RequestLine)
			}
			if got.Host != want.Host {
				t.Errorf("Did not generate correct byebye message Host. wanted: %s, got %s",
					want.Host, got.Host)
			}
			if got.NT != want.NT {
				t.Errorf("Did not generate correct byebye message NT. wanted: %s, got %s",
					want.NT, got.NT)
			}
			if got.NTS != want.NTS {
				t.Errorf("Did not generate correct byebye message NTS. wanted: %s, got %s",
					want.NTS, got.NTS)
			}
			if got.USN != want.USN {
				t.Errorf("Did not generate correct byebye message USN. wanted: %s, got %s",
					want.USN, got.USN)
			}
		}),
	)
}

func TestUpdateMessageUnmarshal(t *testing.T) {

	t.Run("Test Unmarshal Update messages",
		testCase(func(t *testing.T, c *testContext) {

			// Fixture
			var upnpURL = new(url.URL)
			upnpURL, err := url.Parse(c.dev.URLBase)
			if err != nil {
				t.Errorf("Did not generate correct UPnP URL: %s", err)
			}

			want := Update{
				notify: notify{
					message: message{RequestLine: NOTIFY},
					Host:    "0.0.0.0:1900",
					NT:      c.dev.Device.DeviceType,
					NTS:     UPDATE,
					USN:     "uuid:" + c.dev.Device.UDN,
				},
				Location: upnpURL,
			}

			// Test
			got := new(Update)
			Unmarshal(got, []byte(want.String()))

			t.Logf("%s\n", got.String())
			if got.RequestLine != want.RequestLine {
				t.Errorf("Did not generate correct update message Request. wanted: %s, got %s",
					want.RequestLine, got.RequestLine)
			}
			if got.Host != want.Host {
				t.Errorf("Did not generate correct update message Host. wanted: %s, got %s",
					want.Host, got.Host)
			}
			if got.NT != want.NT {
				t.Errorf("Did not generate correct update message NT. wanted: %s, got %s",
					want.NT, got.NT)
			}
			if got.NTS != want.NTS {
				t.Errorf("Did not generate correct update message NTS. wanted: %s, got %s",
					want.NTS, got.NTS)
			}
			if got.USN != want.USN {
				t.Errorf("Did not generate correct update message USN. wanted: %s, got %s",
					want.USN, got.USN)
			}
			if *got.Location != *want.Location {
				t.Errorf("Did not generate correct update message Location. wanted: %s, got %s",
					want.Location, got.Location)
			}
		}),
	)
}
