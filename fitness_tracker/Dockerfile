# Build from the repository root: docker build -f fitness_tracker/Dockerfile .
FROM --platform=$BUILDPLATFORM node:22-alpine AS frontend
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS backend
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
COPY --from=frontend /src/backend/ui/dist ./ui/dist
ARG TARGETARCH
RUN CGO_ENABLED=0 GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /fitness-tracker .

# Home Assistant has its own names for processor types.
FROM scratch AS app-amd64
LABEL io.hass.arch="amd64"

FROM scratch AS app-arm64
LABEL io.hass.arch="aarch64"

FROM app-$TARGETARCH
ARG BUILD_VERSION=dev
LABEL io.hass.version="${BUILD_VERSION}" io.hass.type="app"
COPY --from=backend /fitness-tracker /fitness-tracker
# An empty image trusts no secure server, and the route search asks two of them.
COPY --from=backend /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
ENTRYPOINT ["/fitness-tracker"]
