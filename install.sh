#!/bin/sh
# Install the latest dartgo release, or the tag in DARTGO_VERSION, into DARTGO_BIN
# (default ~/.local/bin).
#   curl -fsSL https://raw.githubusercontent.com/codenameakshay/dartgo/main/install.sh | sh
set -eu
repo=codenameakshay/dartgo
bin=${DARTGO_BIN:-$HOME/.local/bin}
exe=
case "$(uname -s)" in Linux) os=linux ;; Darwin) os=darwin ;; MINGW* | MSYS*) os=windows exe=.exe ;; *) echo "dartgo supports Linux, macOS and Windows" >&2; exit 1 ;; esac
case "$(uname -m)" in x86_64 | amd64) arch=amd64 ;; arm64 | aarch64) arch=arm64 ;; *) echo "unsupported architecture $(uname -m)" >&2; exit 1 ;; esac
if [ -n "${DARTGO_VERSION:-}" ]; then
  base=https://github.com/$repo/releases/download/$DARTGO_VERSION
else
  base=https://github.com/$repo/releases/latest/download
fi
tmp=$(mktemp -d)
trap 'rm -r "$tmp"' EXIT
name=dartgo-$os-$arch.tar.gz
curl -fsSL -o "$tmp/$name" "$base/$name"
curl -fsSL -o "$tmp/checksums.txt" "$base/checksums.txt"
(cd "$tmp" && grep " $name\$" checksums.txt | shasum -a 256 -c - >/dev/null)
tar -xzf "$tmp/$name" -C "$tmp"
mkdir -p "$bin"
mv "$tmp/dartgo-$os-$arch/dartgo$exe" "$bin/dartgo$exe"
version=$("$bin/dartgo$exe" --version)
echo "installed $version to $bin/dartgo$exe"
case ":$PATH:" in *":$bin:"*) ;; *) echo "add $bin to your PATH" ;; esac
