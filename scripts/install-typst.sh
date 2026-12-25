#!/bin/sh
# Installs the pinned Typst, checked against its published digest.
#
# Usage: install-typst.sh <directory>
set -eu

version=0.15.1
directory=$1

case $(uname -m) in
	x86_64)
		platform=x86_64-unknown-linux-musl
		digest=a6d077d0a95eed5a2eba715b2dae06be954f624ccbf85758a03f389ded33118c
		;;
	aarch64)
		platform=aarch64-unknown-linux-musl
		digest=5aa8d74a3d906e60ea12a66ac2f37f8eef1b14cbad7182a745e393a10c23dcee
		;;
	*)
		echo "no pinned Typst for $(uname -m)" >&2
		exit 1
		;;
esac

archive=$(mktemp)
trap 'rm -f "$archive"' EXIT
wget -qO "$archive" "https://github.com/typst/typst/releases/download/v$version/typst-$platform.tar.xz"
echo "$digest  $archive" | sha256sum -c - >/dev/null
mkdir -p "$directory"
tar -xJf "$archive" -C "$directory" --strip-components=1 "typst-$platform/typst"
