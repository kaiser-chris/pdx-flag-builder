#!/usr/bin/env bash
# Builds "PDX Flag Builder.app" into bin/macos, for both Apple silicon and
# Intel Macs, and zips it.
#
# The application is signed ad hoc only: Apple silicon refuses to run code
# without any signature, but a signature macOS trusts takes a paid Apple
# developer account. The README says how to open it all the same.
#
# The version comes from internal/app/version.go, which the release workflow
# writes. Needs a Mac with Go and the Xcode command line tools.
#
# usage: packaging/macos/build-app.sh [archive.zip]
set -euo pipefail

cd "$(dirname "$0")/../.."

archive="${1:-bin/macos/pdx-flag-builder_macos_universal.zip}"
version=$(sed -nE 's/^const applicationVersion = "([^"]*)".*/\1/p' internal/app/version.go)

# What Go itself supports at the least. clang and the linker read it, so that
# the C code is compiled for the same systems the Info.plist promises.
export MACOSX_DEPLOYMENT_TARGET=12.0

out="bin/macos"
app="$out/PDX Flag Builder.app"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

rm -rf "$app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources" "$(dirname "$archive")"

# Both kinds are built on either kind of Mac: clang compiles for both.
for arch in arm64 amd64; do
	clang_arch="$arch"
	if [[ "$arch" == amd64 ]]; then
		clang_arch=x86_64
	fi

	CGO_ENABLED=1 GOOS=darwin GOARCH="$arch" \
		CC="clang -arch $clang_arch" CXX="clang++ -arch $clang_arch" \
		go build -trimpath -ldflags "-s -w" -o "$work/$arch" ./cmd/pdx-flag-builder
done

lipo -create -output "$app/Contents/MacOS/pdx-flag-builder" "$work/arm64" "$work/amd64"

sed -e "s/>VERSION</>$version</" -e "s/>MINIMUM_SYSTEM</>$MACOSX_DEPLOYMENT_TARGET</" \
	packaging/macos/Info.plist >"$app/Contents/Info.plist"
plutil -lint "$app/Contents/Info.plist"

# The largest picture of the Store package is the only one of the icon with
# enough pixels. It has a wide empty margin, which is cut down to the narrow one
# the icons of a Mac have.
icon="$work/icon.png"
sips --cropToHeightWidth 960 960 packaging/msix/Assets/PDXFLAGBUILDER-Square310x310Logo.scale-400.png --out "$icon" >/dev/null

# An icon set holds every size once and again at twice the size.
iconset="$work/icon.iconset"
mkdir "$iconset"
for size in 16 32 128 256; do
	sips -z "$size" "$size" "$icon" --out "$iconset/icon_${size}x${size}.png" >/dev/null
	sips -z "$((size * 2))" "$((size * 2))" "$icon" --out "$iconset/icon_${size}x${size}@2x.png" >/dev/null
done
sips -z 512 512 "$icon" --out "$iconset/icon_512x512.png" >/dev/null
iconutil --convert icns --output "$app/Contents/Resources/icon.icns" "$iconset"

# The font is built into the application, and its licence asks to travel with
# it.
cp LICENSE "$app/Contents/Resources/LICENSE"
cp assets/fonts/roboto/OFL.txt "$app/Contents/Resources/Roboto-OFL.txt"

# Last, because the signature covers everything in the bundle.
codesign --force --sign - "$app"
codesign --verify --strict "$app"

# ditto keeps the permissions and the bundle as Finder's own archives do.
rm -f "$archive"
ditto -c -k --keepParent "$app" "$archive"

echo "built $app and $archive"
