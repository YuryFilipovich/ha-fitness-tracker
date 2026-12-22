#!/bin/sh
# Copies the store listing of the current version into the public repository.
# Run it after the container has been published.
# Usage: scripts/update-listing.sh <checkout of home-assistant-apps>
set -eu
listing=$(cd "$1" && pwd)
cd "$(dirname "$0")/.."

image=$(sed -n 's/^image: //p' fitness_tracker/config.yaml)
version=$(sed -n 's/^version: "\(.*\)"$/\1/p' fitness_tracker/config.yaml)

# Asks the registry without a login, exactly like Home Assistant.
name=${image#ghcr.io/}
token=$(curl -fsS "https://ghcr.io/token?scope=repository:$name:pull" | sed 's/.*"token":"\([^"]*\)".*/\1/') &&
  curl -fsS -o /dev/null -H "Authorization: Bearer $token" \
    -H 'Accept: application/vnd.oci.image.index.v1+json' \
    -H 'Accept: application/vnd.oci.image.manifest.v1+json' \
    -H 'Accept: application/vnd.docker.distribution.manifest.v2+json' \
    "https://ghcr.io/v2/$name/manifests/$version" || {
  echo "$image:$version cannot be downloaded without a login. Is it published and public?" >&2
  exit 1
}

mkdir -p "$listing/fitness_tracker"
for file in config.yaml README.md CHANGELOG.md icon.png; do
  cp "fitness_tracker/$file" "$listing/fitness_tracker/$file"
done
echo "The listing now offers $version. Commit and push it in $listing."
