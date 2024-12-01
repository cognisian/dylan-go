package ssdp

import (
	"net/url"
	"testing"
)

func TestAliveMessages(t *testing.T) {

	t.Run("Test Alive messages",
		testCase(func(t *testing.T, c *testContext) {

			// Create the ALIVE messages
			msgs, err := NewAliveMessages(*c.props, *c.dev)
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

			// Test
			wantedNTS := "ssdp:alive"
			for _, got := range msgs {
				t.Logf("\n%s", got.String())
				if got.NTS != wantedNTS {
					t.Errorf("Did not generate correct alive message. wanted: %s, got %s",
						wantedNTS, got.NTS)
				}
			}
		}),
	)
}

func TestByeByeMessages(t *testing.T) {

	t.Run("Test ByeBye messages",
		testCase(func(t *testing.T, c *testContext) {

			// Fixtures

			// Create the BYEBYE messages
			msgs, err := NewByeByeMessage(*c.props, *c.dev)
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
				t.Logf("\n%s", got.String())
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
			gotMap := Parse([]byte(want.String()))
			got.Unmarshal(gotMap)

			t.Logf("\n%s", got.String())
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

func TestUpdateMessage(t *testing.T) {

	t.Run("Test Update message",
		testCase(func(t *testing.T, c *testContext) {

			// Fixtures

			// Create the BYEBYE messages
			msgs, err := NewUpdateMessage(*c.props, *c.dev)
			if err != nil {
				t.Error("Unable to create new update message")
			}

			//Test
			want := 1
			got := len(msgs)
			if want != got {
				t.Errorf("Did not generate correct update message. wanted: %d, got %d",
					want, got)
			}

			// Test
			wantedNTS := "ssdp:update"
			for _, got := range msgs {
				t.Logf("\n%s", got.String())
				if got.NTS != wantedNTS {
					t.Errorf("Did not generate correct update message. wanted: %s, got %s",
						wantedNTS, got.NTS)
				}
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
			gotMap := Parse([]byte(want.String()))
			got.Unmarshal(gotMap)

			t.Logf("\n%s", got.String())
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

func TestSearchMessage(t *testing.T) {

	t.Run("Test Search message",
		testCase(func(t *testing.T, c *testContext) {

			// Fixtures
			st := "urn:schemas-upnp-org:device:MediaServer:1"
			userAgent := "Test/Machine UPnP/2.0 Some/Other"

			// Create the DISCOVER messages
			got, err := NewSearchMessage(*c.props, st, userAgent, "", "")
			if err != nil {
				t.Error("Unable to create new search message")
			}

			// Test
			wantedST := st
			t.Logf("\n%s", got.String())
			if got.ST != wantedST {
				t.Errorf("Did not generate correct search message. wanted: %s, got %s",
					wantedST, got.ST)
			}
		}),
	)
}

func TestSearchResponseMessage(t *testing.T) {

	t.Run("Test SearchResponse message",
		testCase(func(t *testing.T, c *testContext) {

			// Fixtures
			wantedST := "urn:schemas-upnp-org:device:MediaServer:1"
			wantedUSN := "uuid:" + c.dev.Device.UDN + "::" + wantedST
			userAgent := "Test/Machine UPnP/2.0 Some/Other"

			// Create the DISCOVER messages
			search, err := NewSearchMessage(*c.props, wantedST, userAgent, "", "")
			if err != nil {
				t.Error("Unable to create new search message")
			}

			got, err := NewSearchResponseMessage(*c.props, &search, *c.dev)
			if err != nil {
				t.Error("Unable to create new search response message")
			}

			// Test
			t.Logf("SEARCH:\n%s", search.String())
			t.Logf("RESPONSE:\n%s", got.String())
			if got.UserAgent != c.dev.Device.UPnPServerDesc {
				t.Errorf("Did not generate correct search response message UserAgent. wanted: %s, got %s",
					userAgent, got.UserAgent)
			}
			if got.Location != c.dev.DeviceXMLLocation {
				t.Errorf("Did not generate correct search response message Location. wanted: %s, got %s",
					wantedST, got.ST)
			}
			if got.ST != wantedST {
				t.Errorf("Did not generate correct search response message ST. wanted: %s, got %s",
					wantedST, got.ST)
			}
			if got.USN != wantedUSN {
				t.Errorf("Did not generate correct search response message USN. wanted: %s, got %s",
					wantedUSN, got.USN)
			}
		}),
	)
}
