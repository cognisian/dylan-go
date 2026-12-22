package didl_lite

import (
	"context"
	"log/slog"
	"main/upnp"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	xmlcmp "github.com/imflog/xmlcompare"
	"github.com/nbio/xml"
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

	t.Run("Test Marshal of DIDL-Lite Item to XML",
		testCase(func(t *testing.T, c *testContext) {

			// Testing Struct -> XML string
			expected := `
			<?xml version="1.0" encoding="utf-8"?>
			<DIDL-Lite xmlns="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite/"
				xmlns:dc="http://purl.org/dc/elements/1.1/"
				xmlns:upnp="urn:schemas-upnp-org:metadata-1-0/upnp/"
				xmlns:dlna="urn:schemas-dlna-org:metadata-1-0/"
				xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
				xsi:schemaLocation="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite/ http://www.upnp.org/schemas/av/didl-lite-v2-20060531.xsd urn:schemas-upnp-org:metadata-1-0/upnp/ http://www.upnp.org/schemas/av/upnp-v2-20061231.xsd">

				<item id="1" parentID="0" restricted="false" refID="ident">
				<dc:title>TEST</dc:title><upnp:class>object.item</upnp:class>
				</item>
			</DIDL-Lite>
			`

			items := make([]DidlLiteItem, 0, 1)

			// Create the equivalent data object to spit out XML
			item := NewDidlLiteItem("1", "0", false, "TEST",
				Class.ITEM_CLASS, "ident")
			items = append(items, item)

			didlLite := NewDidlLite(items, nil, nil)

			// Test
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

	t.Run("Test Unmarshal of DIDL-Lite Item",
		testCase(func(t *testing.T, c *testContext) {

			// Testing XML string -> Struct
			didlXml := `
			<?xml version="1.0" encoding="utf-8"?>
			<DIDL-Lite xmlns="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite"
				xmlns:dc="http://purl.org/dc/elements/1.1/"
				xmlns:upnp="urn:schemas-upnp-org:metadata-1-0/upnp/"
				xmlns:dlna="urn:schemas-dlna-org:metadata-1-0/"
				xsi:schemaLocation="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite http://www.upnp.org/schemas/av/didl-lite-v2-20060531.xsd urn:schemas-upnp-org:metadata-1-0/upnp/ http://www.upnp.org/schemas/av/upnp-v2-20061231.xsd">

				<item id="1" parentID="0" restricted="0" refID="ident">
				<dc:title>TEST</dc:title>
				<upnp:class>object.item</upnp:class>
				</item>
			</DIDL-Lite>
			`

			// Unmarshal the given XML into a DidlLite structure
			var fixture DidlLite
			err := xml.Unmarshal([]byte(didlXml), &fixture)
			if err != nil {
				t.Errorf("Unable to unmarshal XML to DIDL-Lite struct: %s", err)
			}

			// Test
			items := len(fixture.Items)
			if items != 1 {
				t.Errorf("Unable to get the expected DIDL-Lite Item: wanted: %d, got %d",
					1, items)
			}

			item := fixture.Items[0]
			if item.Attributes.ID != "1" {
				t.Errorf("Unable to get the expected ID of Item: wanted: %s, got %s",
					"1", item.Attributes.ID)
			}
			if item.ParentID != "0" {
				t.Errorf("Unable to get the expected ParentID of Item: wanted: %s, got %s",
					"0", item.Attributes.ParentID)
			}
			if item.Restricted != false {
				t.Errorf("Unable to get the expected Restricted of Item: wanted: %t, got %t",
					false, item.Restricted)
			}
			if item.RefID != "ident" {
				t.Errorf("Unable to get the expected RefID of Item: wanted: %s, got %s",
					"ident", item.RefID)
			}
		}),
	)

	t.Run("Test Marshal of DIDL-Lite Container to XML",
		testCase(func(t *testing.T, c *testContext) {

			expected := `
			<?xml version="1.0" encoding="utf-8"?>
			<DIDL-Lite xmlns="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite/" 
				xmlns:dc="http://purl.org/dc/elements/1.1/"
				xmlns:upnp="urn:schemas-upnp-org:metadata-1-0/upnp/"
				xmlns:dlna="urn:schemas-dlna-org:metadata-1-0/"
				xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
				xsi:schemaLocation="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite/ http://www.upnp.org/schemas/av/didl-lite-v2-20060531.xsd urn:schemas-upnp-org:metadata-1-0/upnp/ http://www.upnp.org/schemas/av/upnp-v2-20061231.xsd">
				
				<container childCount="0" id="1" parentID="0" restricted="true" searchable="true">
        		<dc:title>Video</dc:title>
        		<upnp:class>object.container.storageFolder</upnp:class>
				<upnp:storageUsed>-1</upnp:storageUsed>
        		</container>
        		<container childCount="2" id="2" parentID="0" restricted="false" searchable="false">
        		<dc:title>Music</dc:title>
        		<upnp:class>object.container.storageFolder</upnp:class>
				<upnp:storageUsed>-1</upnp:storageUsed>
				</container>
			</DIDL-Lite>
			`

			// Create the Didl Lite struct test fixture to marshal into XML
			containers := make([]DidlLiteContainer, 0, 2)

			container := NewDidlLiteContainer("1", "0", true, "Video",
				Class.STORAGE_FOLDER_CNTNR_CLASS, true)
			container.ChildCount = 0
			container.UpnpStorage.StorageUsed = -1
			containers = append(containers, container)

			container = NewDidlLiteContainer("2", "0", false, "Music",
				Class.STORAGE_FOLDER_CNTNR_CLASS, false)
			container.ChildCount = 2
			container.UpnpStorage.StorageUsed = -1
			containers = append(containers, container)

			didlLite := NewDidlLite(nil, containers, nil)

			//Test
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

	t.Run("Test Unmarshal of XML DIDL-Lite Container to strcture",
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
					<dc:title>Video</dc:title>
					<upnp:class>object.container.storageFolder</upnp:class>
					<upnp:storageUsed>-1</upnp:storageUsed>
        		</container>
        		<container childCount="2" id="2" parentID="0" restricted="1" searchable="0">
					<dc:title>Music</dc:title>
					<upnp:class>object.container.storageFolder</upnp:class>
					<upnp:storageUsed>-1</upnp:storageUsed>
				</container>
			</DIDL-Lite>
			`

			// Unmarshal the given XML into a DidlLite structure
			var fixture DidlLite
			err := xml.Unmarshal([]byte(didlXml), &fixture)
			if err != nil {
				t.Errorf("Unable to unmarshal XML to DIDL-Lite struct: %s", err)
			}

			// Test
			containers := len(fixture.Containers)
			if containers != 2 {
				t.Errorf("Unable to get the expected 2 DIDL-Lite Containers: wanted: %d, got %d",
					2, containers)
			}

			container := fixture.Containers[0]

			if container.Attributes.ID != "1" {
				t.Errorf("Unable to get the expected ID of Container: wanted: %s, got %s",
					"1", container.Attributes.ID)
			}
			if container.ParentID != "0" {
				t.Errorf("Unable to get the expected ParentID of Container: wanted: %s, got %s",
					"0", container.Attributes.ParentID)
			}
			if container.ChildCount != 0 {
				t.Errorf("Unable to get the expected ChildCount of Container: wanted: %d, got %d",
					0, container.ChildCount)
			}
			if container.Restricted != true {
				t.Errorf("Unable to get the expected Restricted of Container: wanted: %t, got %t",
					true, container.Restricted)
			}
			if container.Searchable != false {
				t.Errorf("Unable to get the expected Searchable of Container: wanted: %t, got %t",
					false, container.Searchable)
			}
			if container.Title != "Video" {
				t.Errorf("Unable to get the expected Title of Container: wanted: %s, got %s",
					"Video", container.Title)
			}
			if container.Class != Class.STORAGE_FOLDER_CNTNR_CLASS {
				t.Errorf("Unable to get the expected Class of Container: wanted: %s, got %s",
					Class.STORAGE_FOLDER_CNTNR_CLASS, container.Class)
			}
			if container.UpnpStorage.StorageUsed != -1 {
				t.Errorf("Unable to get the expected Searchable of Container: wanted: %d, got %d",
					-1, container.StorageUsed)
			}

			container = fixture.Containers[1]

			if container.ID != "2" {
				t.Errorf("Unable to get the expected ID of Container: wanted: %s, got %s",
					"2", container.ID)
			}
			if container.ParentID != "0" {
				t.Errorf("Unable to get the expected ParentID of Container: wanted: %s, got %s",
					"0", container.ParentID)
			}
			if container.ChildCount != 2 {
				t.Errorf("Unable to get the expected ChildCount of Container: wanted: %d, got %d",
					2, container.ChildCount)
			}
			if container.Restricted != true {
				t.Errorf("Unable to get the expected Restricted of Container: wanted: %t, got %t",
					true, container.Restricted)
			}
			if container.Searchable != false {
				t.Errorf("Unable to get the expected Searchable of Container: wanted: %t, got %ts",
					false, container.Searchable)
			}
			if container.Title != "Music" {
				t.Errorf("Unable to get the expected Title of Container: wanted: %s, got %s",
					"Music", container.Title)
			}
			if container.Class != Class.STORAGE_FOLDER_CNTNR_CLASS {
				t.Errorf("Unable to get the expected Class of Container: wanted: %s, got %s",
					Class.STORAGE_FOLDER_CNTNR_CLASS, container.Class)
			}
			if container.StorageUsed != -1 {
				t.Errorf("Unable to get the expected Searchable of Container: wanted: %d, got %d",
					-1, container.StorageUsed)
			}
		}),
	)
}
