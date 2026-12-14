package main

import (
	"os"
	"path/filepath"

	wgpuwindow "github.com/gascoigne-ai/uitoolkit/backend/wgpu/window"
)

const (
	// libraryEnv is the variable the renderer reads to find its library; a user
	// who sets it chose a library, so the bundled one stays out of the way.
	libraryEnv = "UITOOLKIT_WGPU_LIB"
	// bundledLibraryName is the file packaging/macos/make-app.sh puts in the
	// app's Frameworks folder.
	bundledLibraryName = "libwgpu_native.dylib"
)

// libraryOptions are the window options that point the renderer at the bundled
// library and forbid a download; none outside a bundle.
func libraryOptions(executable string, getenv func(string) string) []wgpuwindow.Option {
	library, found := bundledLibrary(executable, getenv)
	if !found {
		return nil
	}
	return []wgpuwindow.Option{wgpuwindow.LibraryPath(library), wgpuwindow.NoDownload()}
}

// bundledLibrary is the renderer library inside the app bundle that executable
// belongs to, or false when there is none (a plain binary, a dev build) or the
// user set libraryEnv.
//
// Why here and not in the toolkit: a bare dlopen does not look beside the
// executable and a Go binary has no rpath, so the renderer cannot find the file
// by itself. The program passes the path (see openWindow) instead of a launcher
// script setting an environment variable: Finder starts an app with no
// environment, and a script as the signed main executable is one more file to
// sign. Revisit when a second app needs the same rule: it belongs in the toolkit.
//
// The executable is resolved through symlinks first: the cask links it onto the
// PATH, and os.Executable on macOS does not follow a link.
func bundledLibrary(executable string, getenv func(string) string) (string, bool) {
	if getenv(libraryEnv) != "" {
		return "", false
	}
	resolved, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return "", false
	}
	// Contents/MacOS/<executable> -> Contents/Frameworks/<library>
	library := filepath.Join(filepath.Dir(resolved), "..", "Frameworks", bundledLibraryName)
	if info, err := os.Stat(library); err != nil || info.IsDir() {
		return "", false
	}
	return filepath.Clean(library), true
}
