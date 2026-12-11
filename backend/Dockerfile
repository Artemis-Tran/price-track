# syntax=docker/dockerfile:1

# Build on the host's native platform and cross-compile for the target, so
# arm64 images build quickly on amd64 machines (no emulation).
FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
ARG TARGETOS
ARG TARGETARCH
# Optional module mirror (empty = Go's default proxy).
ARG GOPROXY
WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w" -o /out/deals ./cmd/deals

# Distroless: CA certificates and tzdata, no shell, runs as uid 65532.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/deals /deals
USER nonroot:nonroot
EXPOSE 8081
ENTRYPOINT ["/deals"]
CMD ["serve"]
