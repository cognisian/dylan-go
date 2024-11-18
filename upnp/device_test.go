package upnp

import (
	"path/filepath"
	"testing"
)

func TestDeviceInit(t *testing.T) {
	// Load test config
	cfg, err := LoadConfig(filepath.Join("testdata", "dylan.ini"))
	if err != nil {
		t.Errorf("Unable to load configuration INI: %s", err)
	}

	// Load the Device XML
	d, err := NewDevice(cfg, filepath.Join("testdata", "dylan_desc.xml"))
	if err != nil {
		t.Errorf("Unable to load Device description XML: %s", err)
	}

	// Test that the details are loaded and host was properly set
	want := 1
	got := len(d.Device.Icons.IconList)
	if want != got {
		t.Errorf("Load XML did not get Icons list, wanted: %d got: %d", want, got)
	}

	// Test that the service details are loaded and host was properly set
	want = 2
	got = len(d.Device.Services.ServiceList)
	if want != got {
		t.Errorf("Load XML did not get Services list, wanted: %d got: %d", want, got)
	}
}
