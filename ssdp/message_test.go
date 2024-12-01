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
			gotMap := Parse([]byte(want.String()))
			got.Unmarshal(gotMap)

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
			gotMap := Parse([]byte(want.String()))
			got.Unmarshal(gotMap)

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
