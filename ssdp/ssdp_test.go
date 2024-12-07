package ssdp

import (
	"log/slog"
	"main/upnp"
	"net"
	"os"
	"path/filepath"
	"testing"
)

// Test context to store the TestSuite setup data
type testContext struct {
	cfg   *upnp.Server
	dev   *upnp.Root
	props *ServerProps
	lgr   *slog.Logger
}

// Setup the UPnP Device before each test
func (c *testContext) beforeEach() {

	// Setup the logger
	opts := &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	slog.SetDefault(logger)
	c.lgr = logger

	// Load the test config file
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

			// Initialize our SSDP server
			server, cancel, err := New(c.props, c.dev, c.lgr)
			if err != nil {
				t.Error("Unable to create device/coonfig")
			}
			defer cancel()

			// Start our SSDP server
			go func() {
				err = server.Start()
				if err != nil {
					t.Error("Unable to start SSDP server")
				}
			}()

			// Start our SSDP client
			conn, err := net.DialUDP("udp", nil, c.props.Address)
			if err != nil {
				t.Error("Unable to create test client")
			}

			// Write the test Alive message
			msgs, err := NewAliveMessages(c.props, c.dev)
			if err != nil {
				t.Error("Unable to create test Alive Messages")
			}
			for _, msg := range msgs {
				conn.WriteToUDP([]byte(msg.String()), c.props.Address)
			}
		}),
	)
}
