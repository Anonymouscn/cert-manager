#!/usr/bin/env bash
set -euo pipefail

APP_NAME="cert-manager"
OUTPUT_DIR="bin"

mkdir -p "$OUTPUT_DIR"

platforms=(
  "linux/amd64"
  "linux/arm64"
  "linux/386"
  "windows/amd64"
  "windows/arm64"
  "windows/386"
  "darwin/amd64"
  "darwin/arm64"
)

for platform in "${platforms[@]}"; do
  GOOS="${platform%/*}"
  GOARCH="${platform#*/}"

  ext=""
  if [ "$GOOS" = "windows" ]; then
    ext=".exe"
  fi

  output="${OUTPUT_DIR}/${APP_NAME}-${GOOS}-${GOARCH}${ext}"

  echo "Building $output ..."
  GOOS="$GOOS" GOARCH="$GOARCH" CGO_ENABLED=0 go build -ldflags="-s -w" -o "$output" ./src/cmd
done

echo -e "Done."