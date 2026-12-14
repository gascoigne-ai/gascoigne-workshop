#!/bin/sh
# Build "Gascoigne Workshop.app" on macOS from a built binary and the renderer library.
#   packaging/macos/make-app.sh VERSION BINARY OUTDIR LIBRARY LICENSES
# LIBRARY is libwgpu_native.dylib, fetched and checked against the toolkit's pin; the
# program finds it in Contents/Frameworks (cmd/workshop/bundle.go). LICENSES is a folder
# with wgpu-native's LICENSE.MIT and LICENSE.APACHE, which travel with the library.
# Needs sips, iconutil and codesign, which ship with macOS.
set -eu
version=$1 binary=$2 out=$3 library=$4 licenses=$5
here=$(cd "$(dirname "$0")" && pwd)
app="$out/Gascoigne Workshop.app"
rm -rf "$app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Frameworks" "$app/Contents/Resources/licenses/wgpu-native"
cp "$binary" "$app/Contents/MacOS/gascoigne-workshop"
chmod 755 "$app/Contents/MacOS/gascoigne-workshop"
cp "$library" "$app/Contents/Frameworks/libwgpu_native.dylib"
cp "$licenses/LICENSE.MIT" "$licenses/LICENSE.APACHE" "$app/Contents/Resources/licenses/wgpu-native/"
# The workshop's own licence (Apache-2.0) sits beside them.
cp "$here/../../LICENSE" "$app/Contents/Resources/licenses/LICENSE"
sed -e "s/@SHORT_VERSION@/${version%%-*}/g" -e "s/@VERSION@/$version/g" "$here/Info.plist" > "$app/Contents/Info.plist"

# The icon is drawn by the program itself: write it large, scale it down.
iconset=$(mktemp -d)/icon.iconset
mkdir -p "$iconset"
"$binary" -icon-png "$iconset/icon_256x256.png"
for size in 16 32 64 128; do
	sips -z $size $size "$iconset/icon_256x256.png" --out "$iconset/icon_${size}x${size}.png" >/dev/null
done
cp "$iconset/icon_32x32.png" "$iconset/icon_16x16@2x.png"
cp "$iconset/icon_64x64.png" "$iconset/icon_32x32@2x.png"
cp "$iconset/icon_256x256.png" "$iconset/icon_128x128@2x.png"
iconutil -c icns "$iconset" -o "$app/Contents/Resources/icon.icns"

# Ad-hoc signature (no Apple account): Apple Silicon refuses unsigned code. Inner code
# first, then the bundle, which re-signs the main executable and seals the rest. Each
# step is its own call, never the recursive flag (it picks its own order), and the
# hardened runtime stays off (library validation would refuse a library that has no
# team id).
codesign --force --sign - "$app/Contents/Frameworks/libwgpu_native.dylib"
codesign --force --sign - "$app"
codesign --verify --strict --verbose=2 "$app"
echo "$app"
