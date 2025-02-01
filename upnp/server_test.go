package upnp

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unsafe"
)

// Test context to store the TestSuite setup data
type testContext struct {
	cfg *Main
	dev *Root
	lgr *slog.Logger
}

// Setup the UPnP Device before each test
func (c *testContext) beforeEach() {

	// Setup the logger
	opts := &slog.HandlerOptions{
		Level:     slog.LevelDebug,
		AddSource: true,
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, opts))

	slog.SetDefault(logger)
	c.lgr = logger

	// Load the test config file
	cfg, err := LoadConfig(filepath.Join("testdata", "dylan.ini"))
	if err == nil {
		c.cfg = cfg
	}

	// Load the Device XML
	d, err := NewDevice(cfg, filepath.Join("testdata", "dylan_desc.xml"))
	if err == nil {
		c.dev = d
	}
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

func TestUpnpHttpMessages(t *testing.T) {

	t.Run("Test GET Device Description XMLfile",
		testCase(func(t *testing.T, c *testContext) {

			// Get system under test
			srv := NewUPnPHttpServer(c.cfg, c.dev, c.lgr)

			go func() {
				if err := srv.HttpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					t.Errorf("Could not listen on : %s\n%+v\n", srv.HttpServer.Addr, err)
				}
			}()

			// Test
			requestURL := fmt.Sprintf("http://%s/dylan_desc.xml", c.dev.Host)
			req, err := http.NewRequest(http.MethodGet, requestURL, nil)
			if err != nil {
				t.Errorf("client: could not create request: %s\n", err)
			}

			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Errorf("client: error making http request: %s\n", err)
			}

			if res.StatusCode < 200 || res.StatusCode > 299 {
				t.Errorf("client: did not find the document: %d\n", res.StatusCode)
			}

			resBody, err := io.ReadAll(res.Body)
			if err != nil {
				t.Errorf("client: could not read response body: %s\n", err)
			}

			if len(resBody) <= 0 {
				t.Error("client: empty response body")
			}

			body := unsafe.String(unsafe.SliceData(resBody), len(resBody))
			if strings.Contains(body, "<html") {
				t.Error("client: requested wrong file")
			}

			// Shutdown
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			srv.HttpServer.SetKeepAlivesEnabled(false)
			if err := srv.HttpServer.Shutdown(ctx); err != nil {
				t.Errorf("Could not gracefully shutdown the server %+v\n", err)
			}
		}),
	)
}
