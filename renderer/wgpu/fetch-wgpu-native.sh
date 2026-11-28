#!/bin/sh
# Downloads the pinned wgpu-native release for one platform, checks its sha256
# against the pin file and unpacks the headers and the shared library into
# <cache>/<version>/<goos>-<goarch>. Nothing of the archive is executed.
# An archive already in <cache>/<version>/download is checked the same way and
# not downloaded again.
set -eu

[ $# -eq 4 ] || { echo "usage: $0 <pin file> <cache dir> <goos> <goarch>" >&2; exit 2; }
pin=$1 cache=$2 goos=$3 goarch=$4

case $goos-$goarch in
linux-amd64) asset=wgpu-linux-x86_64-release.zip library=libwgpu_native.so ;;
linux-arm64) asset=wgpu-linux-aarch64-release.zip library=libwgpu_native.so ;;
darwin-arm64) asset=wgpu-macos-aarch64-release.zip library=libwgpu_native.dylib ;;
*) echo "no wgpu-native release is pinned for $goos-$goarch" >&2; exit 1 ;;
esac

version=$(awk '$1 == "version" { print $2 }' "$pin")
want=$(awk -v asset="$asset" '$1 == "sha256" && $2 == asset { print $3 }' "$pin")
[ -n "$version" ] && [ -n "$want" ] || { echo "$pin pins no version or no hash of $asset" >&2; exit 1; }

downloads=$cache/$version/download
archive=$downloads/$asset
if [ ! -f "$archive" ]; then
	mkdir -p "$downloads"
	curl -fsSL --retry 3 -o "$archive.part" \
		"https://github.com/gfx-rs/wgpu-native/releases/download/$version/$asset"
	mv "$archive.part" "$archive"
fi

if command -v sha256sum >/dev/null 2>&1; then
	got=$(sha256sum "$archive")
else
	got=$(shasum -a 256 "$archive")
fi
got=${got%% *}
if [ "$got" != "$want" ]; then
	echo "sha256 mismatch for $archive: got $got, pinned $want; remove it to download again" >&2
	exit 1
fi

# A new empty directory, so nothing that lay there before joins the archive.
unpacked=$(mktemp -d "$cache/$version/unpack.XXXXXX")
unzip -q "$archive" 'include/webgpu/webgpu.h' 'include/webgpu/wgpu.h' "lib/$library" \
	'wgpu-native-meta/wgpu-native-git-tag' -d "$unpacked"
destination=$cache/$version/$goos-$goarch
rm -rf "$destination"
mv "$unpacked" "$destination"
echo "wgpu-native $version unpacked into $destination"
