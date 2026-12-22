#!/bin/sh
# Builds an app folder that installs without GitHub: copy the result into the
# local_apps share of Home Assistant.
# Usage: scripts/local-app.sh [output folder]
set -eu
cd "$(dirname "$0")/.."
out="${1:-build}/fitness_tracker"
mkdir -p "$out"

(cd frontend && npm ci && npm run build)
out=$(cd "$out" && pwd)
for arch in amd64 arm64; do
  (cd backend && CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath -ldflags="-s -w" -o "$out/fitness-tracker-$arch" .)
done

# Without "image", Home Assistant builds the folder itself.
grep -v '^image:' fitness_tracker/config.yaml > "$out/config.yaml"
cp fitness_tracker/README.md fitness_tracker/CHANGELOG.md fitness_tracker/icon.png "$out/"
cp -r fitness_tracker/translations "$out/"

# --chmod because a network share drops the executable bit.
cat > "$out/Dockerfile" <<'D'
FROM scratch
ARG TARGETARCH
COPY --chmod=755 fitness-tracker-$TARGETARCH /fitness-tracker
ENTRYPOINT ["/fitness-tracker"]
D
echo "Ready: $out"
