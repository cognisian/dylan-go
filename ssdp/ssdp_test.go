package ssdp

import (
	"main/upnp"
	"net"
	"path/filepath"
	"testing"
)

// Test context to store the TestSuite setup data
type testContext struct {
	cfg   *upnp.Server
	dev   *upnp.Root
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
	props.Inf = &net.Interface{Name: cfg.NetInterface}
	props.Address = &net.UDPAddr{IP: net.ParseIP(MADDR), Port: MPORT, Zone: ""}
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

func TestSSDPServer(t *testing.T) {

	t.Run("Test Create new SSDP Server",
		testCase(func(t *testing.T, c *testContext) {

			// Start our SSDP server
			server, err := New(c.props, c.dev)
			if err != nil {
				t.Error("Unable to create device/coonfig")
			}
			defer server.Stop()

			server.Start()
		}),
	)
}
