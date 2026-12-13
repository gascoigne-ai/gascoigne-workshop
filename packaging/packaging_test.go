package packaging

import (
	"encoding/xml"
	"os"
	"strings"
	"testing"
)

// The bundle script cannot run here (it needs macOS tools), so the parts
// that can be checked are: the property list is well-formed, names the
// executable the script copies, and has the version placeholder the script
// replaces.
func TestMacInfoPlistIsWellFormedAndMatchesTheScript(t *testing.T) {
	data, err := os.ReadFile("macos/Info.plist")
	if err != nil {
		t.Fatal(err)
	}
	decoder := xml.NewDecoder(strings.NewReader(string(data)))
	decoder.Strict = false
	for {
		if _, err := decoder.Token(); err != nil {
			if err.Error() != "EOF" {
				t.Fatalf("Info.plist is not well-formed: %v", err)
			}
			break
		}
	}
	script, err := os.ReadFile("macos/make-app.sh")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<string>gascoigne-workshop</string>", "<string>icon</string>", "@VERSION@"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("Info.plist lacks %s", want)
		}
	}
	for _, want := range []string{"Contents/MacOS/gascoigne-workshop", "icon.icns", "@VERSION@"} {
		if !strings.Contains(string(script), want) {
			t.Errorf("make-app.sh lacks %s", want)
		}
	}
}

// The app ships its own renderer library (the program looks for it in
// Contents/Frameworks, see cmd/workshop/bundle.go), and a bundle with code in it
// must be signed from the inside out. The script cannot run here, so the order
// and the flags are checked in its text. Hardened runtime (--options runtime)
// would make macOS refuse the ad-hoc signed library, and --deep signs in an
// order of its own.
func TestMacBundleBundlesAndSignsTheLibrary(t *testing.T) {
	data, err := os.ReadFile("macos/make-app.sh")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, want := range []string{
		"Contents/Frameworks/libwgpu_native.dylib",
		"codesign --force --sign - \"$app/Contents/Frameworks/libwgpu_native.dylib\"",
		"codesign --force --sign - \"$app\"",
		"codesign --verify --strict",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("make-app.sh lacks %q", want)
		}
	}
	library := strings.Index(script, "codesign --force --sign - \"$app/Contents/Frameworks")
	bundle := strings.Index(script, "codesign --force --sign - \"$app\"")
	verify := strings.Index(script, "codesign --verify")
	if !(library >= 0 && library < bundle && bundle < verify) {
		t.Errorf("signing order wrong: library %d, bundle %d, verify %d; want library < bundle < verify", library, bundle, verify)
	}
	for _, banned := range []string{"--deep", "--options runtime"} {
		if strings.Contains(script, banned) {
			t.Errorf("make-app.sh uses %s", banned)
		}
	}
}

// wgpu-native is MIT or Apache-2.0 and both want the licence text to travel with
// a redistributed copy, so the bundle carries both files beside the library.
func TestMacBundleCarriesTheLibraryLicences(t *testing.T) {
	script, err := os.ReadFile("macos/make-app.sh")
	if err != nil {
		t.Fatal(err)
	}
	workflow, err := os.ReadFile("../.github/workflows/release.yml")
	if err != nil {
		t.Fatal(err)
	}
	if want := "Contents/Resources/licenses/wgpu-native"; !strings.Contains(string(script), want) {
		t.Errorf("make-app.sh lacks %q", want)
	}
	for _, want := range []string{"LICENSE.MIT", "LICENSE.APACHE"} {
		if !strings.Contains(string(script), want) {
			t.Errorf("make-app.sh lacks %q", want)
		}
		if !strings.Contains(string(workflow), want) {
			t.Errorf("release.yml lacks %q (the job must fetch it)", want)
		}
	}
}

// The workshop is Apache-2.0 (the tap's formula says so): the repo has the licence
// text at its root and the app carries a copy of it.
func TestWorkshopIsApacheLicensedAndTheAppCarriesTheLicence(t *testing.T) {
	licence, err := os.ReadFile("../LICENSE")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Apache License", "Version 2.0, January 2004", "END OF TERMS AND CONDITIONS"} {
		if !strings.Contains(string(licence), want) {
			t.Errorf("LICENSE lacks %q", want)
		}
	}
	script, err := os.ReadFile("macos/make-app.sh")
	if err != nil {
		t.Fatal(err)
	}
	if want := `"$here/../../LICENSE"`; !strings.Contains(string(script), want) {
		t.Errorf("make-app.sh does not copy the workshop licence (%s)", want)
	}
}

// macOS reads CFBundleShortVersionString as numbers and dots only, so a
// pre-release suffix such as -beta.1 must not reach it.
func TestMacShortVersionDropsThePreReleaseSuffix(t *testing.T) {
	plist, err := os.ReadFile("macos/Info.plist")
	if err != nil {
		t.Fatal(err)
	}
	script, err := os.ReadFile("macos/make-app.sh")
	if err != nil {
		t.Fatal(err)
	}
	if want := "<key>CFBundleShortVersionString</key>\n\t<string>@SHORT_VERSION@</string>"; !strings.Contains(string(plist), want) {
		t.Errorf("Info.plist lacks %q", want)
	}
	if want := "s/@SHORT_VERSION@/${version%%-*}/g"; !strings.Contains(string(script), want) {
		t.Errorf("make-app.sh lacks %q", want)
	}
}
