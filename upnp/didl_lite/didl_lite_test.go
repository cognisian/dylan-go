package didl_lite

import (
	"context"
	"encoding/xml"
	"log/slog"
	"main/upnp"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/google/go-cmp/cmp"
	xmlcmp "github.com/imflog/xmlcompare"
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

			// // Testing Struct -> XML string
			// fixture := `
			// <DIDL-Lite xmlns="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite/"
			// 	xmlns:dc="http://purl.org/dc/elements/1.1/"
			// 	xmlns:upnp="urn:schemas-upnp-org:metadata-1-0/upnp/"
			// 	xmlns:dlna="urn:schemas-dlna-org:metadata-1-0/"
			// 	xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
			// 	xsi:schemaLocation="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite/ http://www.upnp.org/schemas/av/didl-lite-v2-20060531.xsd urn:schemas-upnp-org:metadata-1-0/upnp/ http://www.upnp.org/schemas/av/upnp-v2-20061231.xsd">

			// 	<item id="1" parentID="0" restricted="false" refID="ident">
			// 	<dc:title>TEST</dc:title><upnp:class>object.item</upnp:class>
			// 	</item>
			// </DIDL-Lite>
			// `

			// // Create the equivalent data object to spit out XML
			// item := NewDidlItemXml("1", "0", false, "TEST",
			// 	Class.ITEM_CLASS, "ident")
			// items := make([]*xmlItem, 1)
			// items = append(items, item)
			// expected := CreateNewDidlXml(items, nil, nil)

			// // TEST Marshal the Struct
			// didlXml, err := xml.MarshalIndent(expected, " ", " ")
			// if err != nil {
			// 	t.Errorf("Unable to marshal XML: %s", err)
			// }

			// // Test if the XML we spit out is valid
			// diff, err := xmlcmp.Equal(string(didlXml), fixture)
			// if err != nil {
			// 	t.Errorf("XML could not be compared correctly: %s", err)
			// } else {
			// 	if diff {
			// 		t.Errorf("Unable to unmarshal XML")
			// 	}
			// }
		}),
	)

	t.Run("Test Unmarshal of DIDL-Lite Item",
		testCase(func(t *testing.T, c *testContext) {

			// // Testing XML string -> Struct
			// fixture := `
			// <?xml version="1.0" encoding="utf-8"?>
			// <DIDL-Lite xmlns="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite"
			// 	xmlns:dc="http://purl.org/dc/elements/1.1/"
			// 	xmlns:upnp="urn:schemas-upnp-org:metadata-1-0/upnp/"
			// 	xmlns:dlna="urn:schemas-dlna-org:metadata-1-0/"
			// 	xsi:schemaLocation="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite http://www.upnp.org/schemas/av/didl-lite-v2-20060531.xsd urn:schemas-upnp-org:metadata-1-0/upnp/ http://www.upnp.org/schemas/av/upnp-v2-20061231.xsd">

			// 	<item id="1" parentID="0" restricted="0" refID="ident">
			// 	<dc:title>TEST</dc:title><upnp:class>object.item</upnp:class>
			// 	</item>
			// </DIDL-Lite>
			// `

			// items := make([]*xmlItem, 0, 2)
			// item := NewDidlItemXml("1", "0", false, "TEST",
			// 	Class.ITEM_CLASS, "ident")
			// items = append(items, item)
			// expected := CreateNewDidlXml(items, nil, nil)

			// didlXml, err := xml.MarshalIndent(expected, " ", " ")
			// if err != nil {
			// 	t.Errorf("Unable to marshal XML: %s", err)
			// }

			// diff, err := xmlcmp.Equal(string(didlXml), fixture)
			// if err != nil {
			// 	t.Errorf("XML could not be compared correctly: %s", err)
			// } else {
			// 	if diff {
			// 		t.Errorf("Unable to unmarshal XML")
			// 	}
			// }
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
				
				<container childCount="0" id="1" parentID="0" restricted="true" searchable="false">
        		<upnp:storageUsed>-1</upnp:storageUsed>
        		<dc:title>Video</dc:title>
        		<upnp:class>object.container.storageFolder</upnp:class>
        		</container>
        		<container childCount="2" id="2" parentID="0" restricted="true" searchable="false">
        		<upnp:storageUsed>-1</upnp:storageUsed>
        		<dc:title>Music</dc:title>
        		<upnp:class>object.container.storageFolder</upnp:class>
				</container>
			</DIDL-Lite>
			`

			// Create the Didl Lite struct test fixture to marshal into XML
			containers := make([]*DidlLiteContainer, 0, 2)

			container := NewDidlLiteContainer("1", "0", true, "Video",
				Class.STORAGE_FOLDER_CNTNR_CLASS, false)
			containers = append(containers, container)

			container = NewDidlLiteContainer("2", "0", true, "Music",
				Class.STORAGE_FOLDER_CNTNR_CLASS, false)
			containers = append(containers, container)

			didlLite := NewDidlLite(nil, containers, nil)

			didlXml, err := xml.MarshalIndent(didlLite, " ", " ")
			if err != nil {
				t.Errorf("Unable to marshal XML: %s", err)
			}
			fixture := xml.Header + string(didlXml)

			equal, err := xmlcmp.Equal(expected, fixture)
			if err != nil || equal == false {
				t.Errorf("Correct XML was not marshaled:\nWanted: %s\n Got: %s",
					expected, fixture)
			}
		}),
	)

	t.Run("Test Unmarshal of XML to DIDL-Lite strcture",
		testCase(func(t *testing.T, c *testContext) {

			didlXml := `
			<?xml version="1.0" encoding="utf-8"?>
			<DIDL-Lite xmlns="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite/" 
				xmlns:dc="http://purl.org/dc/elements/1.1/"
				xmlns:upnp="urn:schemas-upnp-org:metadata-1-0/upnp/"
				xmlns:dlna="urn:schemas-dlna-org:metadata-1-0/"
				xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
				xsi:schemaLocation="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite/ http://www.upnp.org/schemas/av/didl-lite-v2-20060531.xsd urn:schemas-upnp-org:metadata-1-0/upnp/ http://www.upnp.org/schemas/av/upnp-v2-20061231.xsd">
				
				<container childCount="0" id="1" parentID="0" restricted="true" searchable="false">
        		<upnp:storageUsed>-1</upnp:storageUsed>
        		<dc:title>Video</dc:title>
        		<upnp:class>object.container.storageFolder</upnp:class>
        		</container>
        		<container childCount="2" id="2" parentID="0" restricted="1" searchable="0">
        		<upnp:storageUsed>-1</upnp:storageUsed>
        		<dc:title>Music</dc:title>
        		<upnp:class>object.container.storageFolder</upnp:class>
				</container>
			</DIDL-Lite>
			`

			// Unmarshal the given XML into a DidlLite structure
			var fixture *DidlLite
			err := xml.Unmarshal([]byte(didlXml), &fixture)
			if err != nil {
				t.Errorf("Unable to marshal XML to DIDL-Lite struct: %s", err)
			}

			// Create the Didl test structure to compare with
			// the unmarshaled XML
			containers := make([]*DidlLiteContainer, 0, 2)

			container := NewDidlLiteContainer("1", "0", true, "Video",
				Class.STORAGE_FOLDER_CNTNR_CLASS, false)
			containers = append(containers, container)

			container = NewDidlLiteContainer("2", "0", true, "Music",
				Class.STORAGE_FOLDER_CNTNR_CLASS, false)
			containers = append(containers, container)

			expected := NewDidlLite(nil, containers, nil)

			// Test
			if !cmp.Equal(expected, fixture) {
				t.Errorf("Unable to unmarshal DIDL XML correctly (-expected, +fixture):\n%s",
					cmp.Diff(expected, fixture))
			}
		}),
	)
}
