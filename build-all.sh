#!/bin/bash
set -e
APP=merge-account-number-name
DIST=dist
PLATFORMS=(
  "windows/amd64"
  "windows/arm64"
  "linux/amd64"
  "linux/arm64"
  "darwin/amd64"
  "darwin/arm64"
)
mkdir -p "$DIST"
for PLATFORM in "${PLATFORMS[@]}"; do
  IFS="/" read -r GOOS GOARCH <<< "$PLATFORM"
  EXT=""
  if [ "$GOOS" = "windows" ]; then EXT=".exe"; fi
  OUT="${APP}-${GOOS}-${GOARCH}${EXT}"
  OUTPATH="$DIST/$OUT"
  echo "Building $OUTPATH..."
  GOOS=$GOOS GOARCH=$GOARCH go build -o "$OUTPATH"
  if [ $? -ne 0 ]; then
    echo "Failed to build for $PLATFORM"
    exit 1
  fi
  chmod +x "$OUTPATH" || true
  echo "Built $OUTPATH"
  echo
  sleep 1
  # Optionally, you can zip the binary for easier distribution:
  # zip "$OUTPATH.zip" "$OUTPATH"
done
echo "All binaries built in $DIST/"

# Generate checksums
cd "$DIST"
echo "Generating SHA256 checksums..."
sha256sum * > SHA256SUMS.txt
echo "Generating SHA512 checksums..."
sha512sum * > SHA512SUMS.txt
cd ..
echo "Checksums written to $DIST/SHA256SUMS.txt and $DIST/SHA512SUMS.txt"
