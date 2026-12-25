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
for os in linux windows; do
  if [ -e "$output/WortWiese-$version-$os-amd64.zip" ]; then
    echo "Release-Paket existiert bereits: $output/WortWiese-$version-$os-amd64.zip" >&2
    exit 1
  fi
done

stage=$(mktemp -d)
cleanup() {
  rm -f "$stage/wortwiese" "$stage/wortwiese.exe" "$stage/README.md"
  rm -f "$stage/configs/default.yaml" "$stage/configs/default.json"
  rm -f "$stage/assets/oberflaeche.png" "$stage/assets/fonts/PlaywriteDEGrund-Regular.ttf" \
    "$stage/assets/fonts/OFL-Playwrite.txt" "$stage/assets/fonts/README.md" \
    "$stage/assets/vocabulary/wortliste.csv" "$stage/assets/vocabulary/README.md"
  rm -f "$stage/licenses/go-LICENSE" "$stage/licenses/go-PATENTS" \
    "$stage/licenses/gofpdi-LICENSE" "$stage/licenses/errors-LICENSE" \
    "$stage/licenses/gopdf-LICENSE" "$stage/licenses/image-LICENSE" \
    "$stage/licenses/image-PATENTS" "$stage/licenses/text-LICENSE" \
    "$stage/licenses/text-PATENTS" "$stage/licenses/yaml-LICENSE" "$stage/licenses/yaml-NOTICE"
  for dir in "$stage/assets/fonts" "$stage/assets/vocabulary" "$stage/assets" "$stage/configs" "$stage/licenses" "$stage"; do
    if [ -d "$dir" ]; then rmdir "$dir"; fi
  done
}
trap cleanup EXIT

mkdir -p "$stage/configs" "$stage/assets/fonts" "$stage/assets/vocabulary" "$stage/licenses"
cp README.md "$stage/"
cp configs/default.yaml configs/default.json "$stage/configs/"
cp assets/oberflaeche.png "$stage/assets/"
cp assets/fonts/PlaywriteDEGrund-Regular.ttf assets/fonts/OFL-Playwrite.txt assets/fonts/README.md "$stage/assets/fonts/"
cp assets/vocabulary/wortliste.csv assets/vocabulary/README.md "$stage/assets/vocabulary/"
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o "$stage/wortwiese" ./cmd/wortwiese
cp "$(go env GOROOT)/LICENSE" "$stage/licenses/go-LICENSE"
cp "$(go env GOROOT)/PATENTS" "$stage/licenses/go-PATENTS"

copy_license() {
  module_dir=$(go list -m -f '{{.Dir}}' "$1")
  cp "$module_dir/LICENSE" "$stage/licenses/$2-LICENSE"
}
copy_license github.com/phpdave11/gofpdi gofpdi
copy_license github.com/pkg/errors errors
copy_license github.com/signintech/gopdf gopdf
copy_license golang.org/x/image image
cp "$(go list -m -f '{{.Dir}}' golang.org/x/image)/PATENTS" "$stage/licenses/image-PATENTS"
copy_license golang.org/x/text text
cp "$(go list -m -f '{{.Dir}}' golang.org/x/text)/PATENTS" "$stage/licenses/text-PATENTS"
copy_license gopkg.in/yaml.v3 yaml
cp "$(go list -m -f '{{.Dir}}' gopkg.in/yaml.v3)/NOTICE" "$stage/licenses/yaml-NOTICE"

for os in linux windows; do
  binary=wortwiese
  if [ "$os" = windows ]; then
    binary=wortwiese.exe
    GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o "$stage/$binary" ./cmd/wortwiese
  fi
  (cd "$stage" && zip -qr "$output/WortWiese-$version-$os-amd64.zip" .)
  rm "$stage/$binary"
done
