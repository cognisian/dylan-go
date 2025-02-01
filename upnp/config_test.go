package upnp

import (
	"path/filepath"
	"testing"
)

// Load the configuration file
func TestLoadConfig(t *testing.T) {

	cfg, err := LoadConfig(filepath.Join("testdata", "dylan.ini"))
	if err != nil {
		t.Errorf("Unable to load configuration: %s", err)
	}

	// Test values loaded
	// The test INI file does not have a Video section Key random_count but the DEFAULT does
	// Verify that the default value is loaded
	want := 25
	got := cfg.Video.RandomCount
	if want != got {
		t.Errorf("Video RandomCount wanted: %d, got: %d", want, got)
	}

	// Test values loaded as an array
	want = 7
	got = len(cfg.Video.VideoCategories)
	if want != got {
		t.Errorf("Video VideoCategories length wanted: %d, got: %d", want, got)
	}
}
