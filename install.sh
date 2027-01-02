#!/bin/sh
# Installs touchgrass on macOS and Linux:
#   curl -fsSL https://raw.githubusercontent.com/Rajarshi44/touchgrass/main/install.sh | sh
#
# It downloads the newest release from GitHub, compares its SHA-256 with the published one, and puts
# one file into ~/.local/bin (or $TOUCHGRASS_BIN). It needs no sudo and changes nothing else.
# To remove touchgrass, delete that file.
set -eu

base="${TOUCHGRASS_RELEASE:-https://github.com/Rajarshi44/touchgrass/releases/latest/download}"
bin="${TOUCHGRASS_BIN:-$HOME/.local/bin}"

stop() { echo "touchgrass was not installed: $1" >&2; exit 1; }

case "$(uname -s)" in
  Darwin) os=darwin ;;
  Linux) os=linux ;;
  *) stop "this script is for macOS and Linux. On Windows use install.ps1" ;;
esac
case "$(uname -m)" in
  x86_64 | amd64) arch=amd64 ;;
  arm64 | aarch64) arch=arm64 ;;
  *) stop "there is no build for $(uname -m). With Go installed: go install github.com/Rajarshi44/touchgrass/cmd/touchgrass@latest" ;;
esac

if command -v curl >/dev/null 2>&1; then get() { curl -fsSL "$1" -o "$2"; }
elif command -v wget >/dev/null 2>&1; then get() { wget -qO "$2" "$1"; }
else stop "curl or wget is needed"; fi
if command -v sha256sum >/dev/null 2>&1; then sum() { sha256sum "$1" | cut -d' ' -f1; }
elif command -v shasum >/dev/null 2>&1; then sum() { shasum -a 256 "$1" | cut -d' ' -f1; }
else stop "sha256sum or shasum is needed to check the download"; fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT INT TERM

get "$base/checksums.txt" "$tmp/checksums.txt" || stop "could not reach the releases on GitHub"
line="$(grep "_${os}_${arch}\.tar\.gz\$" "$tmp/checksums.txt" | head -n 1)" || true
[ -n "$line" ] || stop "the newest release has no build for $os $arch"
want="${line%% *}"
file="${line##* }"
file="${file#\*}"

echo "Downloading $file"
get "$base/$file" "$tmp/$file" || stop "the download failed"
[ "$(sum "$tmp/$file")" = "$want" ] || stop "the download does not match its published checksum. Do not use it; try again later"

tar -xzf "$tmp/$file" -C "$tmp" touchgrass || stop "the download could not be unpacked"
mkdir -p "$bin"
# Copied beside the old one and then renamed, so that nobody can start half a program.
cp "$tmp/touchgrass" "$bin/.touchgrass-$$"
chmod 755 "$bin/.touchgrass-$$"
mv -f "$bin/.touchgrass-$$" "$bin/touchgrass"
echo "Installed: $bin/touchgrass"
case ":$PATH:" in
  *":$bin:"*) echo "Start it with: touchgrass" ;;
  *) echo "Start it with: $bin/touchgrass"
     echo "To type only \"touchgrass\", add this line to your shell's settings (~/.zshrc or ~/.bashrc):"
     echo "  export PATH=\"$bin:\$PATH\"" ;;
esac
