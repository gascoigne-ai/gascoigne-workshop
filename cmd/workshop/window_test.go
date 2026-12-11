package main

import (
	"slices"
	"testing"

	"github.com/gascoigne-ai/uitoolkit/window"
)

// The window asked for an icon on every system, and the wgpu window refuses
// one on macOS, so the program logged "window: Icon is not supported by the
// wgpu renderer on macOS" there and opened no window.
func TestWindowConfigAsksForAnIconOnlyWhereTheWindowHasOne(t *testing.T) {
	tests := []struct {
		goos     string
		wantIcon bool
	}{
		{goos: "darwin", wantIcon: false},
		{goos: "linux", wantIcon: true},
	}
	for _, test := range tests {
		t.Run(test.goos, func(t *testing.T) {
			asked := windowConfig(test.goos, 800, 600).Asked()
			if got := slices.Contains(asked, window.FeatureIcon); got != test.wantIcon {
				t.Errorf("icon asked = %v, want %v (asked %v)", got, test.wantIcon, asked)
			}
		})
	}
}
