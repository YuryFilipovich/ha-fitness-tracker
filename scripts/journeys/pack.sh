#!/bin/sh
# Compresses the prepared files into the app: pack.sh FROM TO
set -e
for dir in "$1"/*/; do
  route=$(basename "$dir")
  rm -rf "${2:?}/$route"
  mkdir -p "$2/$route"
  cp "$dir/route.json" "$2/$route/"
  for file in "$dir"/way.json "$dir"/*_*.json; do
    gzip -9nc "$file" > "$2/$route/$(basename "$file").gz"
  done
done
