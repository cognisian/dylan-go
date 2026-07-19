package didl_lite

import (
	"context"
	"encoding/xml"
	"log/slog"
	"main/upnp"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	xmlcmp "github.com/imflog/xmlcompare"

	"github.com/stretchr/testify/assert"
)

// Test context to store the TestSuite setup data
type testContext struct {
	ctx context.Context
	cfg *upnp.Main
	lgr *slog.Logger
}

// Setup the UPnP Device before each test
func (c *testContext) beforeEach() {

	c.ctx = context.Background()

	// Setup the logger
	opts := &slog.HandlerOptions{
		Level:     slog.LevelDebug,
		AddSource: true,
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, opts))

	slog.SetDefault(logger)
	c.lgr = logger

	// Load the test config file relative this test
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		panic("No caller information available")
	}
	thisDir := filepath.Dir(filename)
	testDir, _ := filepath.Split(thisDir)

	// Combine with your local asset folder
	assetPath := filepath.Join(testDir, "testdata", "dylan.ini")

	cfg, err := upnp.LoadConfig(assetPath)
	if err == nil {
		c.cfg = cfg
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

func TestDataModel(t *testing.T) {

	t.Run("Test Marshal of DIDL-Lite Item",
		testCase(func(t *testing.T, c *testContext) {

			expected := `
        	<DIDL-Lite xmlns="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite/" 
        		xmlns:dc="http://purl.org/dc/elements/1.1/"
        		xmlns:upnp="urn:schemas-upnp-org:metadata-1-0/upnp/"
        		xmlns:dlna="urn:schemas-dlna-org:metadata-1-0/"
				xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
				xsi:schemaLocation="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite/
    			http://www.upnp.org/schemas/av/didl-lite-v2-20060531.xsd
   				urn:schemas-upnp-org:metadata-1-0/upnp/
    			http://www.upnp.org/schemas/av/upnp-v2-20061231.xsd">
        		
				<item id="1" parentID="0" restricted="false" refID="ident">
        		<dc:title>TEST</dc:title><upnp:class>object.item</upnp:class>
        		</item>
			</DIDL-Lite>
			`

			item := NewDidlItem("1", "0", false, "TEST",
				Class.ITEM_CLASS, "ident")
			items := make([]*Item, 1)
			items = append(items, item)
			root := CreateNewDidlDoc(items, nil, nil)

			didlXml, err := xml.MarshalIndent(root, " ", " ")
			if err != nil {
				t.Errorf("Unable to marshal XML: %s", err)
			}

			wanted := &Root{}
			err = xml.NewDecoder(strings.NewReader(expected)).Decode(&wanted)
			assert.Nil(t, err)
			got := &Root{}
			err = xml.NewDecoder(strings.NewReader(string(didlXml))).Decode(&got)
			assert.Nil(t, err)

			assert.Equal(t, wanted, got)
		}),
	)

	t.Run("Test Unmarshal of DIDL-Lite Item",
		testCase(func(t *testing.T, c *testContext) {

			fixture := `
			<?xml version="1.0" encoding="utf-8"?>
        	<DIDL-Lite xmlns="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite" 
        		xmlns:dc="http://purl.org/dc/elements/1.1/"
        		xmlns:upnp="urn:schemas-upnp-org:metadata-1-0/upnp/"
        		xmlns:dlna="urn:schemas-dlna-org:metadata-1-0/"
				xsi:schemaLocation="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite
    			http://www.upnp.org/schemas/av/didl-lite-v2-20060531.xsd
   				urn:schemas-upnp-org:metadata-1-0/upnp/
    			http://www.upnp.org/schemas/av/upnp-v2-20061231.xsd">
        		
				<item id="1" parentID="0" restricted="0" refID="ident">
        		<dc:title>TEST</dc:title><upnp:class>object.item</upnp:class>
        		</item>
			</DIDL-Lite>
			`

			expected := NewDidlItem("1", "0", false, "TEST",
				Class.ITEM_CLASS, "ident")

			root := &Root{}
			err := xml.Unmarshal([]byte(fixture), &root)
			if err != nil {
				t.Errorf("Unable to unmarshal XML: %s", err)
			}

			if reflect.DeepEqual(expected, root) {
				t.Errorf("Correct struct was not unmarshaled:\nWanted: %#v\n Got: %#v",
					expected, root)
			}
		}),
	)

	t.Run("Test Marshal of DIDL-Lite Container",
		testCase(func(t *testing.T, c *testContext) {

			expected := `
			<?xml version="1.0" encoding="utf-8"?>
			<DIDL-Lite xmlns="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite/" 
				xmlns:dc="http://purl.org/dc/elements/1.1/"
				xmlns:upnp="urn:schemas-upnp-org:metadata-1-0/upnp/"
				xmlns:dlna="urn:schemas-dlna-org:metadata-1-0/"
				xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
				xsi:schemaLocation="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite/ http://www.upnp.org/schemas/av/didl-lite-v2-20060531.xsd urn:schemas-upnp-org:metadata-1-0/upnp/ http://www.upnp.org/schemas/av/upnp-v2-20061231.xsd">
				<container childCount="0" id="1" parentID="0" restricted="1" searchable="1">
        		<dc:title>Video</dc:title>
        		<upnp:class>object.container.storageFolder</upnp:class>
        		</container>
			</DIDL-Lite>
			`

			// Create the Didl object
			container := NewDidlContainer("1", "0", true, "Video",
				Class.STORAGE_FOLDER_CNTNR_CLASS, true)
			items := make([]*Container, 1)
			items = append(items, container)
			root := CreateNewDidlDoc(nil, items, nil)

			didlXml, err := xml.MarshalIndent(root, " ", " ")
			if err != nil {
				t.Errorf("Unable to marshal XML: %s", err)
			}

			equal, err := xmlcmp.Equal(expected, string(didlXml))
			if err != nil || equal == false {
				t.Errorf("Correct XML was not marshaled:\nWanted: %s\n Got: %s",
					expected, didlXml)
			}
		}),
	)

	t.Run("Test Unmarshal of DIDL-Lite Container",
		testCase(func(t *testing.T, c *testContext) {

			fixture := `
			<?xml version="1.0" encoding="utf-8"?>
			<DIDL-Lite xmlns="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite/" 
				xmlns:dc="http://purl.org/dc/elements/1.1/"
				xmlns:upnp="urn:schemas-upnp-org:metadata-1-0/upnp/"
				xmlns:dlna="urn:schemas-dlna-org:metadata-1-0/"
				xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
				xsi:schemaLocation="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite/
				http://www.upnp.org/schemas/av/didl-lite-v2-20060531.xsd
				urn:schemas-upnp-org:metadata-1-0/upnp/
				http://www.upnp.org/schemas/av/upnp-v2-20061231.xsd">
				
				<container childCount="0" id="1" parentID="0" restricted="1" searchable="1">
        		<upnp:storageUsed>-1</upnp:storageUsed>
        		<dc:title>Video</dc:title>
        		<upnp:class>object.container.storageFolder</upnp:class>
        		</container>
        		<container childCount="2" id="2" parentID="0" restricted="1" searchable="1">
        		<upnp:storageUsed>-1</upnp:storageUsed>
        		<dc:title>Music</dc:title>
        		<upnp:class>object.container.storageFolder</upnp:class>
				</container>
			</DIDL-Lite>
			`

			expected := NewDidlContainer("1", "0", false, "TEST",
				Class.STORAGE_FOLDER_CNTNR_CLASS, false)

			root := &Root{}
			err := xml.Unmarshal([]byte(fixture), &root)
			if err != nil {
				t.Errorf("Unable to unmarshal XML: %s", err)
			}

			if reflect.DeepEqual(expected, root) {
				t.Errorf("Correct struct was not unmarshaled:\nWanted: %#v\n Got: %#v",
					expected, root)
			}
		}),
	)
}
