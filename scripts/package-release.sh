#!/bin/sh
set -eu

if [ "$#" -ne 2 ]; then
  echo "Aufruf: $0 VERSION AUSGABEORDNER" >&2
  exit 1
fi

version=$1
case "$version" in
  v[0-9]*)
    case "$version" in *[!a-zA-Z0-9.-]*) echo "Ungültige Version: $version" >&2; exit 1;; esac
    ;;
  *) echo "Ungültige Version: $version" >&2; exit 1;;
esac
mkdir -p "$2"
output=$(cd "$2" && pwd)
linux="$output/WortWiese-$version-linux-amd64"
windows="$output/WortWiese-$version-windows-amd64.exe"
for binary in "$linux" "$windows"; do
  if [ -e "$binary" ]; then
    echo "Release-Datei existiert bereits: $binary" >&2
    exit 1
  fi
done

GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o "$linux" ./cmd/wortwiese
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o "$windows" ./cmd/wortwiese
