package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Inside a bundle the window is told where the library is and not to download
// one; elsewhere it gets no options and keeps its own lookup and download.
func TestLibraryOptionsOnlyInABundle(t *testing.T) {
	app := filepath.Join(t.TempDir(), "Contents")
	for _, dir := range []string{"MacOS", "Frameworks"} {
		if err := os.MkdirAll(filepath.Join(app, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	executable := filepath.Join(app, "MacOS", "gascoigne-workshop")
	if err := os.WriteFile(executable, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	noEnv := func(string) string { return "" }
	if got := libraryOptions(executable, noEnv); len(got) != 0 {
		t.Errorf("without a library: %d options, want none", len(got))
	}
	if err := os.WriteFile(filepath.Join(app, "Frameworks", bundledLibraryName), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := libraryOptions(executable, noEnv); len(got) != 2 { // LibraryPath and NoDownload
		t.Errorf("with a library: %d options, want 2", len(got))
	}
}

// A release app on a Mac carries its renderer library in Contents/Frameworks,
// and the program must use it instead of downloading its own.
func TestBundledLibrary(t *testing.T) {
	// layout builds Gascoigne Workshop.app and returns its executable and library.
	layout := func(t *testing.T, withLibrary bool) (executable, library string) {
		t.Helper()
		app := filepath.Join(t.TempDir(), "Gascoigne Workshop.app", "Contents")
		for _, dir := range []string{"MacOS", "Frameworks"} {
			if err := os.MkdirAll(filepath.Join(app, dir), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		executable = filepath.Join(app, "MacOS", "gascoigne-workshop")
		library = filepath.Join(app, "Frameworks", "libwgpu_native.dylib")
		if err := os.WriteFile(executable, nil, 0o755); err != nil {
			t.Fatal(err)
		}
		if withLibrary {
			if err := os.WriteFile(library, nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return executable, library
	}
	noEnv := func(string) string { return "" }

	t.Run("found beside the executable in a bundle", func(t *testing.T) {
		executable, library := layout(t, true)
		got, ok := bundledLibrary(executable, noEnv)
		if !ok {
			t.Fatalf("bundledLibrary(%q) found nothing, want %q", executable, library)
		}
		// The temp dir may sit behind a symlink (macOS /var), so compare the real files.
		want, _ := filepath.EvalSymlinks(library)
		if real, _ := filepath.EvalSymlinks(got); real != want {
			t.Errorf("bundledLibrary = %q, want the file %q", got, want)
		}
	})
	t.Run("found through a symlink to the executable", func(t *testing.T) {
		executable, library := layout(t, true)
		link := filepath.Join(t.TempDir(), "gascoigne-workshop")
		if err := os.Symlink(executable, link); err != nil {
			t.Fatal(err)
		}
		got, ok := bundledLibrary(link, noEnv)
		if !ok {
			t.Fatalf("bundledLibrary(%q) found nothing, want %q", link, library)
		}
		// The temp dir may itself sit behind a symlink (macOS /var), so compare the real files.
		want, _ := filepath.EvalSymlinks(library)
		if real, _ := filepath.EvalSymlinks(got); real != want {
			t.Errorf("bundledLibrary = %q, want the file %q", got, want)
		}
	})
	t.Run("nothing when the bundle has no library", func(t *testing.T) {
		executable, _ := layout(t, false)
		if got, ok := bundledLibrary(executable, noEnv); ok {
			t.Errorf("bundledLibrary = %q, true; want no library", got)
		}
	})
	t.Run("nothing when the library path is set by the user", func(t *testing.T) {
		executable, _ := layout(t, true)
		env := func(name string) string {
			if name == "UITOOLKIT_WGPU_LIB" {
				return "/somewhere/libwgpu_native.dylib"
			}
			return ""
		}
		if got, ok := bundledLibrary(executable, env); ok {
			t.Errorf("bundledLibrary = %q, true; the user's UITOOLKIT_WGPU_LIB must win", got)
		}
	})
	t.Run("nothing for a plain binary outside a bundle", func(t *testing.T) {
		executable := filepath.Join(t.TempDir(), "workshop")
		if err := os.WriteFile(executable, nil, 0o755); err != nil {
			t.Fatal(err)
		}
		if got, ok := bundledLibrary(executable, noEnv); ok {
			t.Errorf("bundledLibrary = %q, true; want no library", got)
		}
	})
}
